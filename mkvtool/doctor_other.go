//go:build !windows

package main

import "errors"

func addDirsToUserPathWindows(dirs []string) ([]string, error) {
	return nil, errors.New("automatic user PATH update is only supported on Windows")
}
