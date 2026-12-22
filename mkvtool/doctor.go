package main

import (
	"bufio"
	"fmt"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func doctorCmd() *cobra.Command {
	fix := false
	nonInteractive := false
	var scanDirs []string

	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Check dependencies, cache path, and configure environment PATH",
		Long:  `Inspect MKVToolNix (mkvmerge/mkvextract), FFmpeg, font cache directory, and PATH configuration. On Windows, --fix can interactively scan chosen directories and add them to user PATH.`,
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			runDoctor(fix, nonInteractive, scanDirs)
		},
	}

	cmd.Flags().BoolVar(&fix, "fix", false, "Auto-configure Windows User PATH (add mkvtool and detected MKVToolNix/FFmpeg directories).")
	cmd.Flags().StringArrayVarP(&scanDirs, "scan-dir", "s", nil, "Additional directory to scan for MKVToolNix/FFmpeg (can be specified multiple times).")
	cmd.Flags().BoolVarP(&nonInteractive, "yes", "y", false, "Skip interactive directory prompt when running --fix.")

	return cmd
}

func commonToolSearchDirs() (mkvDirs []string, ffmpegDirs []string) {
	exeDir := getExeDir()
	switch runtime.GOOS {
	case "windows":
		progFiles := os.Getenv("ProgramFiles")
		progFilesX86 := os.Getenv("ProgramFiles(x86)")
		localAppData := os.Getenv("LOCALAPPDATA")
		userProfile := os.Getenv("USERPROFILE")
		progData := os.Getenv("ProgramData")

		mkvDirs = nonEmptyPaths(
			exeDir,
			filepath.Join(progFiles, "MKVToolNix"),
			filepath.Join(progFilesX86, "MKVToolNix"),
			filepath.Join(localAppData, "Programs", "MKVToolNix"),
			filepath.Join(userProfile, "scoop", "shims"),
			filepath.Join(progData, "chocolatey", "bin"),
			`C:\MKVToolNix`,
		)
		ffmpegDirs = nonEmptyPaths(
			exeDir,
			filepath.Join(progFiles, "ffmpeg", "bin"),
			filepath.Join(progFiles, "FFmpeg", "bin"),
			filepath.Join(localAppData, "Microsoft", "WinGet", "Links"),
			filepath.Join(userProfile, "scoop", "shims"),
			filepath.Join(progData, "chocolatey", "bin"),
			`C:\ffmpeg\bin`,
		)
	case "darwin":
		mkvDirs = nonEmptyPaths(
			exeDir,
			"/opt/homebrew/bin",
			"/usr/local/bin",
			"/opt/local/bin",
		)
		if apps, err := filepath.Glob("/Applications/MKVToolNix*.app/Contents/MacOS"); err == nil {
			mkvDirs = append(mkvDirs, apps...)
		}
		ffmpegDirs = nonEmptyPaths(
			exeDir,
			"/opt/homebrew/bin",
			"/usr/local/bin",
			"/opt/local/bin",
		)
	default: // linux and other unix
		home := os.Getenv("HOME")
		mkvDirs = nonEmptyPaths(
			exeDir,
			"/usr/bin",
			"/usr/local/bin",
			"/snap/bin",
			"/opt/mkvtoolnix/bin",
			filepath.Join(home, ".local", "bin"),
		)
		ffmpegDirs = nonEmptyPaths(
			exeDir,
			"/usr/bin",
			"/usr/local/bin",
			"/snap/bin",
			filepath.Join(home, ".local", "bin"),
		)
	}
	return dedupePaths(mkvDirs), dedupePaths(ffmpegDirs)
}

func nonEmptyPaths(items ...string) []string {
	res := make([]string, 0, len(items))
	for _, p := range items {
		p = strings.TrimSpace(p)
		if p != "" && p != string(filepath.Separator) {
			res = append(res, filepath.Clean(p))
		}
	}
	return res
}

func dedupePaths(items []string) []string {
	seen := make(map[string]bool)
	out := make([]string, 0, len(items))
	for _, p := range items {
		k := p
		if runtime.GOOS == "windows" {
			k = strings.ToLower(p)
		}
		if !seen[k] {
			seen[k] = true
			out = append(out, p)
		}
	}
	return out
}

func exeName(base string) string {
	if runtime.GOOS == "windows" {
		return base + ".exe"
	}
	return base
}

func findExecutableInDirs(binNames []string, roots []string, maxDepth int) string {
	for _, root := range roots {
		if root == "" {
			continue
		}
		if info, err := os.Stat(root); err != nil || !info.IsDir() {
			continue
		}
		if hasAllBins(root, binNames) {
			return root
		}
		if maxDepth <= 0 {
			continue
		}
		found := ""
		baseDepth := pathDepth(root)
		_ = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
			if err != nil || info == nil || !info.IsDir() {
				return nil
			}
			if found != "" {
				return filepath.SkipDir
			}
			depth := pathDepth(p) - baseDepth
			if depth > maxDepth {
				return filepath.SkipDir
			}
			if hasAllBins(p, binNames) {
				found = p
				return filepath.SkipDir
			}
			return nil
		})
		if found != "" {
			return found
		}
	}
	return ""
}

func pathDepth(p string) int {
	cleaned := filepath.Clean(p)
	return strings.Count(cleaned, string(filepath.Separator))
}

func hasAllBins(dir string, binNames []string) bool {
	for _, b := range binNames {
		full := filepath.Join(dir, exeName(b))
		if info, err := os.Stat(full); err != nil || info.IsDir() {
			return false
		}
	}
	return true
}

func runDoctor(fix bool, nonInteractive bool, extraScanDirs []string) {
	color.Cyan("=== MKV Tool Environment Doctor (%s %s/%s) ===\n", appVer, runtime.GOOS, runtime.GOARCH)

	exeDir := getExeDir()
	fmt.Printf("Executable dir   : %s\n", exeDir)
	fmt.Printf("Font cache dir   : %s\n", cache)
	if envCache := strings.TrimSpace(os.Getenv("MKVTOOL_CACHE_DIR")); envCache != "" {
		fmt.Printf("  (source: MKVTOOL_CACHE_DIR environment variable)\n")
	} else {
		cfg := loadSharedConfig()
		if strings.TrimSpace(cfg.CacheDir) != "" {
			fmt.Printf("  (source: config.json)\n")
		} else {
			fmt.Printf("  (source: default portable caches directory)\n")
		}
	}
	fmt.Println()

	// Check dependencies in current PATH
	mkvmergePath, errM := exec.LookPath("mkvmerge")
	mkvextractPath, errE := exec.LookPath("mkvextract")
	ffmpegPath, errF := exec.LookPath("ffmpeg")

	mkvOk := errM == nil && errE == nil
	ffmpegOk := errF == nil

	if mkvOk {
		color.Green("[OK]      MKVToolNix : %s\n", filepath.Dir(mkvmergePath))
		fmt.Printf("          - mkvmerge   : %s\n", mkvmergePath)
		fmt.Printf("          - mkvextract : %s\n", mkvextractPath)
	} else {
		color.Red("[MISSING] MKVToolNix (requires both mkvmerge and mkvextract in PATH)\n")
	}

	if ffmpegOk {
		color.Green("[OK]      FFmpeg     : %s\n", ffmpegPath)
	} else {
		color.Yellow("[MISSING] FFmpeg     (optional; required only for generating test videos)\n")
	}

	inPath := isDirInCurrentPath(exeDir)
	if inPath {
		color.Green("[OK]      mkvtool    : executable directory is in PATH\n")
	} else {
		color.Yellow("[NOTICE]  mkvtool    : \"%s\" is not yet in PATH\n", exeDir)
	}

	mkvCommon, ffCommon := commonToolSearchDirs()
	if !mkvOk || !ffmpegOk {
		fmt.Println()
		color.Cyan("--- Common installation locations on %s ---\n", runtime.GOOS)
		if !mkvOk {
			fmt.Println("MKVToolNix possible locations:")
			for _, d := range mkvCommon {
				fmt.Printf("  - %s\n", d)
			}
		}
		if !ffmpegOk {
			fmt.Println("FFmpeg possible locations:")
			for _, d := range ffCommon {
				fmt.Printf("  - %s\n", d)
			}
		}
		fmt.Println()
		printInstallGuides(!mkvOk, !ffmpegOk)
	}

	if !fix {
		if !mkvOk || !ffmpegOk || !inPath {
			fmt.Println()
			if runtime.GOOS == "windows" {
				color.Cyan("Tip: Run \"mkvtool doctor --fix\" to scan directories of your choice and automatically add them to Windows User PATH.\n")
			} else {
				color.Cyan("Tip: Add the tool directory to your shell profile (~/.bashrc, ~/.zshrc, or ~/.config/fish/config.fish), e.g.:\n")
				fmt.Printf("  export PATH=\"%s:$PATH\"\n", exeDir)
			}
		} else {
			fmt.Println()
			color.Green("All dependencies and PATH look healthy!\n")
		}
		return
	}

	// --fix mode
	fmt.Println()
	if runtime.GOOS != "windows" {
		color.Yellow("--fix automatically updates the Windows User PATH registry and is only supported on Windows.\n")
		color.Cyan("On %s, add the following line to your shell profile (~/.bashrc or ~/.zshrc):\n", runtime.GOOS)
		fmt.Printf("  export PATH=\"%s:$PATH\"\n", exeDir)
		return
	}

	userScanDirs := make([]string, 0)
	for _, d := range extraScanDirs {
		if strings.TrimSpace(d) != "" {
			userScanDirs = append(userScanDirs, filepath.Clean(strings.TrimSpace(d)))
		}
	}

	if !nonInteractive && (!mkvOk || !ffmpegOk) {
		color.Cyan("--- Interactive Directory Scan (--fix) ---\n")
		fmt.Println("Enter custom directory path(s) to scan for MKVToolNix / FFmpeg")
		fmt.Println("(separate multiple paths with ';', or press Enter to scan common default locations only):")
		fmt.Print("> ")
		reader := bufio.NewReader(os.Stdin)
		if line, err := reader.ReadString('\n'); err == nil {
			for _, part := range strings.Split(strings.TrimSpace(line), ";") {
				p := strings.Trim(strings.TrimSpace(part), `"'`)
				if p != "" {
					userScanDirs = append(userScanDirs, filepath.Clean(p))
				}
			}
		}
	}

	dirsToAdd := make([]string, 0, 3)
	if exeDir != "" {
		dirsToAdd = append(dirsToAdd, exeDir)
	}

	if !mkvOk {
		searchRoots := dedupePaths(append(append([]string{}, userScanDirs...), mkvCommon...))
		foundMkv := findExecutableInDirs([]string{"mkvmerge", "mkvextract"}, searchRoots, 3)
		if foundMkv != "" {
			color.Green("Found MKVToolNix at: %s\n", foundMkv)
			dirsToAdd = append(dirsToAdd, foundMkv)
		} else {
			color.Red("Could not locate MKVToolNix (mkvmerge.exe & mkvextract.exe) in the scanned paths.\n")
		}
	}

	if !ffmpegOk {
		searchRoots := dedupePaths(append(append([]string{}, userScanDirs...), ffCommon...))
		foundFF := findExecutableInDirs([]string{"ffmpeg"}, searchRoots, 3)
		if foundFF != "" {
			color.Green("Found FFmpeg at: %s\n", foundFF)
			dirsToAdd = append(dirsToAdd, foundFF)
		} else {
			color.Yellow("Could not locate FFmpeg (ffmpeg.exe) in the scanned paths (optional).\n")
		}
	}

	added, err := addDirsToUserPathWindows(dirsToAdd)
	if err != nil {
		color.Red("Failed to update Windows User PATH: %v\n", err)
		ec++
		return
	}
	if len(added) == 0 {
		color.Green("Windows User PATH already contains all detected directories.\n")
	} else {
		color.Green("Successfully added to Windows User PATH:\n")
		for _, d := range added {
			fmt.Printf("  + %s\n", d)
		}
		color.Cyan("Please open a new terminal window for the updated PATH to take effect.\n")
	}
}

func isDirInCurrentPath(dir string) bool {
	if dir == "" {
		return false
	}
	target := filepath.Clean(dir)
	for _, entry := range filepath.SplitList(os.Getenv("PATH")) {
		e := filepath.Clean(strings.TrimSpace(entry))
		if runtime.GOOS == "windows" {
			if strings.EqualFold(e, target) {
				return true
			}
		} else if e == target {
			return true
		}
	}
	return false
}

func printInstallGuides(needMkv, needFF bool) {
	color.Cyan("--- Installation & Configuration Guide (%s) ---\n", runtime.GOOS)
	switch runtime.GOOS {
	case "windows":
		if needMkv {
			fmt.Println("Install MKVToolNix:")
			fmt.Println("  winget install MoritzBunkus.MKVToolNix")
			fmt.Println("  Official download: https://mkvtoolnix.download/downloads.html#windows")
		}
		if needFF {
			fmt.Println("Install FFmpeg (optional):")
			fmt.Println("  winget install Gyan.FFmpeg")
			fmt.Println("  Official download: https://ffmpeg.org/download.html#build-windows")
		}
	case "darwin":
		if needMkv {
			fmt.Println("Install MKVToolNix:")
			fmt.Println("  brew install mkvtoolnix")
		}
		if needFF {
			fmt.Println("Install FFmpeg (optional):")
			fmt.Println("  brew install ffmpeg")
		}
	default:
		if needMkv {
			fmt.Println("Install MKVToolNix:")
			fmt.Println("  Debian/Ubuntu : sudo apt update && sudo apt install -y mkvtoolnix")
			fmt.Println("  Alpine        : apk add mkvtoolnix")
			fmt.Println("  Arch Linux    : sudo pacman -S mkvtoolnix-cli")
		}
		if needFF {
			fmt.Println("Install FFmpeg (optional):")
			fmt.Println("  Debian/Ubuntu : sudo apt update && sudo apt install -y ffmpeg")
			fmt.Println("  Alpine        : apk add ffmpeg")
			fmt.Println("  Arch Linux    : sudo pacman -S ffmpeg")
		}
	}
}
