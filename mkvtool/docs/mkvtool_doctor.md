## mkvtool doctor

[English](mkvtool_doctor.md) | [简体中文](../docs_zh/mkvtool_doctor.md)

Inspect external dependencies (`MKVToolNix`, `FFmpeg`), active font cache directory (and its config source), and `PATH` setup. On Windows, `--fix` can interactively scan directories of your choice and automatically add them to the Windows User `PATH`.

### Synopsis

```text
mkvtool doctor [flags]
```

### Options

```text
      --fix               Windows only: auto-configure Windows User PATH (adds mkvtool and detected MKVToolNix/FFmpeg directories).
  -s, --scan-dir string   Additional directory to scan for MKVToolNix/FFmpeg (can be specified multiple times).
  -y, --yes               Skip the interactive directory prompt when running --fix.
  -h, --help              Help for doctor.
```

### What `doctor` Checks

1. **Executable & Cache Path**: Prints the active executable directory, resolved font cache directory, and where the cache path came from (`MKVTOOL_CACHE_DIR`, `config.json`, or default portable `caches`).
2. **MKVToolNix (`mkvmerge` & `mkvextract`)**: Required for `dump`, `make`, `create`, and `query`.
3. **FFmpeg (`ffmpeg`)**: Optional; required only for `subset -v` test videos.
4. **PATH Status & OS-Aware Guidance**: Lists common installation paths for the current OS (Windows, Linux, or macOS) along with exact install commands (`winget`, `apt`, `apk`, `pacman`, `brew`).

### Examples

```powershell
# Run read-only environment diagnostics (Windows / Linux / macOS)
mkvtool doctor

# Windows: interactively choose custom directories to scan and update User PATH
mkvtool doctor --fix

# Windows: non-interactive scan of specific directories + common defaults
mkvtool doctor --fix -y -s "D:\Tools" -s "C:\PortableApps"
```

> Note: On Linux and macOS, `--fix` does not edit shell dotfiles automatically; instead it prints the exact `export PATH="..."` line to paste into `~/.bashrc` or `~/.zshrc`.

### SEE ALSO

* [mkvtool](mkvtool.md) - Main CLI reference
* [mkvtool cache](mkvtool_cache.md) - Build or update font caches
