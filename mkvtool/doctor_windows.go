//go:build windows

package main

import (
	"golang.org/x/sys/windows/registry"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

func addDirsToUserPathWindows(dirs []string) ([]string, error) {
	if len(dirs) == 0 {
		return nil, nil
	}
	key, err := registry.OpenKey(registry.CURRENT_USER, `Environment`, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return nil, err
	}
	defer key.Close()

	current, valType, err := key.GetStringValue("Path")
	if err != nil && err != registry.ErrNotExist {
		return nil, err
	}
	if valType != registry.EXPAND_SZ && valType != registry.SZ {
		valType = registry.EXPAND_SZ
	}

	existingParts := make([]string, 0)
	existingSet := make(map[string]bool)
	for _, raw := range strings.Split(current, ";") {
		p := strings.TrimSpace(raw)
		if p == "" {
			continue
		}
		existingParts = append(existingParts, p)
		existingSet[strings.ToLower(filepath.Clean(p))] = true
	}

	added := make([]string, 0)
	for _, d := range dirs {
		cleaned := filepath.Clean(strings.TrimSpace(d))
		if cleaned == "" {
			continue
		}
		k := strings.ToLower(cleaned)
		if !existingSet[k] {
			existingParts = append(existingParts, cleaned)
			existingSet[k] = true
			added = append(added, cleaned)
		}
	}

	if len(added) == 0 {
		return nil, nil
	}

	newPath := strings.Join(existingParts, ";")
	if valType == registry.EXPAND_SZ {
		err = key.SetExpandStringValue("Path", newPath)
	} else {
		err = key.SetStringValue("Path", newPath)
	}
	if err != nil {
		return nil, err
	}

	broadcastEnvChangeWindows()
	return added, nil
}

func broadcastEnvChangeWindows() {
	user32 := syscall.NewLazyDLL("user32.dll")
	proc := user32.NewProc("SendMessageTimeoutW")
	envPtr, err := syscall.UTF16PtrFromString("Environment")
	if err != nil {
		return
	}
	const (
		hwndBroadcast  = 0xffff
		wmSettingChange = 0x001A
		smtoAbortIfHung = 0x0002
	)
	var result uintptr
	_, _, _ = proc.Call(
		uintptr(hwndBroadcast),
		uintptr(wmSettingChange),
		0,
		uintptr(unsafe.Pointer(envPtr)),
		uintptr(smtoAbortIfHung),
		5000,
		uintptr(unsafe.Pointer(&result)),
	)
}
