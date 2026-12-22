# Mkv Auto Subset (Enhanced Fork)

[简体中文](README.md) | **English**

![GitHub release](https://img.shields.io/github/v/release/witigene/MkvAutoSubset?include_prereleases)
![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)

ASS Subtitle Font Subsetting · ASS to PGS Conversion · Batch MKV Extraction & Muxing

> This repository is an enhanced fork of [MkvAutoSubset/MkvAutoSubset](https://github.com/MkvAutoSubset/MkvAutoSubset) (based on upstream **`v5.6.4`**), distributed under the original **GNU GPL v3.0** license with full attribution preserved.
>
> **Full CLI Command Reference**: [English Command Reference](mkvtool/docs/mkvtool.md) · [中文命令手册](mkvtool/docs_zh/mkvtool.md)

---

## Table of Contents

- [Enhancements Over Upstream v5.6.4 (v0.1.1)](#enhancements-over-upstream-v564-v011)
- [What Is Subtitle Font Subsetting?](#what-is-subtitle-font-subsetting)
- [Download & Dependencies (With Auto PATH Setup)](#download--dependencies-with-auto-path-setup)
- [Windows GUI Guide](#windows-gui-guide)
- [CLI Common Workflows & Examples](#cli-common-workflows--examples)
- [Subtitle Filename Convention & BCP 47 Language Tags](#subtitle-filename-convention--bcp-47-language-tags)
- [Font Cache Architecture & Version-Aware Matching](#font-cache-architecture--version-aware-matching)
- [Warnings & Troubleshooting](#warnings--troubleshooting)
- [Building from Source & Automated Releases](#building-from-source--automated-releases)

---

## Enhancements Over Upstream v5.6.4 (v0.1.1)

1. **BCP 47 Language Preservation & Override in `dump`**:
   - Reads `language_ietf` from `mkvmerge -J` (falling back to legacy `language` when absent), so dumping MKV tracks preserves tags like `zh-Hans`, `zh-Hant`, `zh-CN`, and `en-US` instead of downgrading them to `chi`/`eng`.
   - Adds `-l` / `--subtitle-language` to CLI `dump` and a `Subtitle language` box in GUI `Dump`: leave blank to keep original, specify a single tag (e.g. `zh-Hans`) to override all subtitle tracks, or specify per-track mappings (e.g. `1:zh-Hans,2:zh-Hant`).
   - Fixes a bug where `DumpMKV` repeatedly ran subsetting once per subtitle track; GUI `Standard workflow` now preserves original BCP 47 tags end-to-end.
2. **Per-Subtitle `.ass` Error Diagnostics**:
   - During `list`, `subset`, `create`, and `make`, missing fonts, missing characters, and mixed font-name collisions now pinpoint the exact `.ass` filename(s) and missing character(s), eliminating the need for manual shell loops.
3. **Upgraded Font Cache (Built for NAS & Multi-Directory Font Libraries)**:
   - **Portable default cache shared between GUI & CLI**: Defaults to `<exe_dir>/caches` (automatically falling back to `~/.mkvtool/caches` if installed in a read-only system directory). Priority: `CLI --font-cache-dir` > `MKVTOOL_CACHE_DIR` env var > `config.json` > `<exe_dir>/caches`.
   - **Single-directory incremental caching**: Records `size` and `mtime` per font; re-running `cache` on the same directory (e.g., an SMB/NAS mount) reuses unchanged entries without re-reading font files, parses only new/modified fonts, and prunes deleted fonts automatically.
   - **Version-aware font selection**: Extracts SFNT `NameIDVersion` (ID=5) and `mtime`; matching candidates are ranked by **`.ttf`/`.ttc` preferred over `.otf` → font version descending → `mtime` descending**.
   - **Canonical path hashing & true parallel scanning**: Normalizes paths before MD5 hashing to prevent duplicate cache files; fixes upstream's serialized mutex lock during caching and defaults to 12 concurrent workers (configurable 1–64).
4. **Cross-Platform Environment Doctor & Windows PATH Auto-Setup**:
   - New `mkvtool doctor` command checks `MKVToolNix`, `FFmpeg`, cache directory source, and `PATH`, displaying common install paths and OS-specific install commands.
   - On Windows, `mkvtool doctor --fix` lets you specify custom directories to scan (or scan standard default locations) and automatically adds `mkvtool`, `MKVToolNix`, and `FFmpeg` to the Windows User `PATH`.
   - Windows GUI adds an `Environment / Dependencies` panel in `Cache / Settings` with one-click `Check Env`, `Add to PATH`, `Locate MKVToolNix...`, and `Locate FFmpeg...`.
5. **Windows GUI Polish & Multi-OS Automated Releases**:
   - Embedded icon for Windows GUI (Explorer, taskbar, and window titlebar) and Windows CLI (`amd64`/`arm64`).
   - Windows `mkvlib.so` is statically linked via Zig in CI, eliminating `Missing mkvlib.` errors caused by missing MinGW runtime DLLs.
   - Persistent GUI settings in `config.json` and fix for upstream's `CacheSelectBtns_OnClick` bug (which accidentally cleared `WorkflowArg.Dir`).
   - Reworked GitHub Actions workflow builds all 6 CLI binaries (`windows/linux/osx` × `amd64/arm64` + `mkvtool-next.zip`) and `mkvtool-win64.zip` automatically on tag push `v*`.

---

## What Is Subtitle Font Subsetting?

- Styled ASS/SSA subtitles frequently reference external fonts. To guarantee identical rendering on every player, those fonts are typically embedded inside MKV containers.
- Full CJK font files can be tens of megabytes each; attaching several complete fonts can easily add 100+ MB per episode, wasting storage and hurting streaming buffer times.
- **Font subsetting** scans the exact glyphs used by your subtitles, packs only those glyphs into tiny subsetted font files, and renames them to avoid conflicts with system fonts.
- Built on the `next` C + Go architecture, this tool **no longer requires Python, FontTools, or `ass2bdnxml`**.

---

## Download & Dependencies (With Auto PATH Setup)

### 1. Download

Download from the [Releases page](https://github.com/witigene/MkvAutoSubset/releases/latest):
- **Windows GUI**: `mkvtool-win64.zip` (extract all files together: `mkvtool.exe`, `mkvlib.so`, `libSkiaSharp.dll`, `libHarfBuzzSharp.dll`).
- **Multi-OS CLI**: Download the binary matching your OS/arch (e.g., `mkvtool-windows-amd64.exe`, `mkvtool-linux-amd64`, `mkvtool-osx-arm64`) or the all-in-one archive `mkvtool-next.zip`.

### 2. External Dependencies (On-Demand)

| Dependency | Required? | Used By |
| :--- | :--- | :--- |
| **MKVToolNix** (`mkvmerge` & `mkvextract`) | Required for MKV extraction/muxing | `dump`, `make`, `create`, `query` |
| **FFmpeg** (`ffmpeg`) | Optional | Only `subset -v` (test video / subtitle burn-in) |

#### Windows
```powershell
# Install MKVToolNix
winget install MoritzBunkus.MKVToolNix
# Official download: https://mkvtoolnix.download/downloads.html#windows

# Install FFmpeg (optional)
winget install Gyan.FFmpeg
# Official download: https://ffmpeg.org/download.html#build-windows
```
*Common Windows locations*: `C:\Program Files\MKVToolNix`, `C:\Program Files (x86)\MKVToolNix`, `%LOCALAPPDATA%\Programs\MKVToolNix`, `%LOCALAPPDATA%\Microsoft\WinGet\Links`, `%USERPROFILE%\scoop\shims`, `C:\ProgramData\chocolatey\bin`.

#### Linux
```bash
# Debian / Ubuntu / Proxmox LXC
sudo apt update && sudo apt install -y mkvtoolnix ffmpeg

# Alpine Linux
apk add mkvtoolnix ffmpeg

# Arch Linux
sudo pacman -S mkvtoolnix-cli ffmpeg
```
*Common Linux locations*: `/usr/bin`, `/usr/local/bin`, `/snap/bin`, `~/.local/bin`.

#### macOS
```bash
brew install mkvtoolnix ffmpeg
```
*Common macOS locations*: `/opt/homebrew/bin` (Apple Silicon), `/usr/local/bin` (Intel), `/Applications/MKVToolNix-*.app/Contents/MacOS`.

#### Docker (`linux/amd64` + `linux/arm64`, includes `mkvtoolnix` & `ffmpeg`)
```bash
# Pull from GitHub Container Registry (recommended)
docker pull ghcr.io/witigene/mkvtool:latest

# Or pull from Docker Hub
docker pull witigene/mkvtool:latest

# Run container with font, cache, and working directories mounted
docker run --rm -it \
  -v /path/to/fonts:/fonts \
  -v /path/to/caches:/root/.mkvtool/caches \
  -v /path/to/work:/work \
  ghcr.io/witigene/mkvtool:latest
```

### 3. Configure `PATH` Automatically (Recommended)

#### Option A: CLI `doctor`
```powershell
# Inspect dependencies, active cache directory, and OS-specific setup instructions
mkvtool doctor

# Windows: interactively choose directories to scan (or press Enter for common defaults) and add them to User PATH
mkvtool doctor --fix

# Or pass custom scan directories non-interactively
mkvtool doctor --fix -s "D:\Tools" -s "C:\Software"
```
> On Linux / macOS, `mkvtool doctor` prints the ready-to-paste `export PATH="..."` snippet for `~/.bashrc` or `~/.zshrc`.

#### Option B: Windows GUI
Open `mkvtool.exe` → **`Cache / Settings`** → **`Environment / Dependencies`**:
1. Click **`Check Env`** to inspect status and view download/install commands in the Log pane.
2. Click **`Add to PATH`** to automatically add the `mkvtool.exe` folder and any detected standard `MKVToolNix`/`FFmpeg` folders to Windows User `Path` (and re-initialize immediately).
3. If installed in a custom directory, click **`Locate MKVToolNix...`** or **`Locate FFmpeg...`** to select that folder directly.

#### Option C: Manual Windows `PATH` Setup
Open **System Properties → Environment Variables → User variables → `Path` → Edit**, add the directories containing `mkvtool`, `mkvmerge.exe`/`mkvextract.exe`, and optionally `ffmpeg.exe`, then open a new terminal and verify with `mkvtool doctor`.

---

## Windows GUI Guide

Launch `mkvtool.exe` to access four tabs on the left and the live `Log` console on the right:

1. **Subset**
   - **Check subsetted**: Check whether a single MKV file or all MKVs in a folder are already subsetted.
   - **Do subset**: Select `.ass` file(s), optional extra fonts folder, and output folder to subset fonts.
   - **Standard workflow**: Provide video, data, and dist folders to automatically dump, subset, preserve original BCP 47 track languages, and remux MKVs.
2. **Dump / Make**
   - **Dump**: Extract subtitles and fonts from an MKV file or folder. Use **`Subtitle language`** (blank = preserve original `language_ietf`/`language`, single code like `zh-Hans`, or per-track `1:zh-Hans,2:zh-Hant`).
   - **Make**: Remux dumped/subsetted data back into MKV files.
3. **Create**
   - Select video, subtitle, optional extra font, and output directories to match subtitles by filename, subset ASS fonts, and mux MKVs in batch.
4. **Cache / Settings**
   - **Create cache**: View or change the active cache directory (`Select...` / `Default`), pick a fonts folder, and click `Go` for incremental caching (enable `Clean old caches` for a full rebuild).
   - **Environment / Dependencies**: Check dependencies, auto-configure Windows User `PATH`, or manually locate `MKVToolNix` / `FFmpeg`.
   - **Settings**: Configure ASS-to-PGS, font check & strict mode, rename/overwrite behavior, PGS resolution/fps, and **Cache workers** (1–64). Click **`Save`** to persist to `config.json` (shared with CLI).

---

## CLI Common Workflows & Examples

See the complete per-command reference in **[English Command Reference](mkvtool/docs/mkvtool.md)**.

### 1. Create & Incrementally Update Font Cache
```powershell
# Initial scan (recursively scans all subdirectories for .ttf / .otf / .ttc)
mkvtool cache "M:\fonts"

# Re-run later for fast incremental update (reuses unchanged fonts by size + mtime)
mkvtool cache "M:\fonts" -w 16

# Force clean rebuild
mkvtool cache "M:\fonts" -c
```

### 2. Diagnose Font Issues Across an Entire Subtitle Folder
```powershell
# Pinpoints the exact .ass file(s) with missing fonts or missing glyphs
mkvtool list -f ./f ./s

# Non-strict mode (reports missing glyphs without stopping on first failure)
mkvtool list -f ./f ./s --no-font-check-strict
```

### 3. Subset ASS Subtitles Directly
```powershell
mkvtool subset test.ass
mkvtool subset 01.ass 02.ass
mkvtool subset ./subs -f ./fonts
mkvtool subset test.ass -v "-" -b    # Generate blank test video with burned-in subtitles (requires FFmpeg)
```

### 4. Standard Workflow: Dump & Remux (`dump` + `make`)
```powershell
# Dump & subset while preserving original BCP 47 language tags (zh-Hans, zh-Hant, en-US, etc.)
mkvtool dump ./bangumi ./data

# Dump without subsetting and override track languages
mkvtool dump ./bangumi ./data -n -l "1:zh-Hans,2:zh-Hant"

# Remux back into MKV files
mkvtool make ./bangumi ./data ./dist
```

Expected `data` layout for `make` (automatically produced by `dump`):
```text
bangumi/                        data/
├── S01/                        ├── S01/
│   ├── Show S01E01.mkv         │   ├── Show S01E01/
│   └── Show S01E02.mkv         │   │   ├── #1_zh-Hans_简体中文.ass
└── SP.mkv                      │   │   ├── 2_zh-Hant_繁體中文.ass
                                │   │   ├── fonts/
                                │   │   └── subsetted/
                                │   │       ├── #1_zh-Hans_简体中文.ass
                                │   │       └── ...
                                └── SP/
```
> **Pro Tip**: Running `mkvtool make ./bangumi ./empty_data ./dist` with an empty `data` directory strips all existing subtitles and font attachments to produce clean MKV files.

### 5. One-Step Batch Creation (`create`)
```powershell
mkvtool create ./work        # Append new subtitles/fonts to existing tracks
mkvtool create ./work -c     # -c strips original subtitles and font attachments first
```
Default `./work` layout:
```text
work/
├── v/                          # Source videos (mkv / mp4 / avi, etc.)
│   └── EP01.mp4
├── s/                          # Subtitles matched by filename convention
│   ├── #EP01_zh-Hans_简体中文.ass
│   ├── EP01_zh-Hant_繁體中文.ass
│   ├── EP01_ja_日本語.sup
│   └── EP01_en-US_English.srt
├── f/                          # Optional extra fonts (searched before global cache)
│   └── CustomFont.ttf
└── o/                          # Output MKV directory (auto-created)
```

### 6. Other Useful Commands
```powershell
mkvtool query ./bangumi         # List MKVs in a folder that are not yet subsetted (writes result.txt)
mkvtool info font.ttf           # Inspect font family names, styles, and internal Version string
mkvtool doctor                  # Check dependencies, cache directory, and PATH setup
mkvtool version                 # Show version and underlying mkvlib info
```

---

## Subtitle Filename Convention & BCP 47 Language Tags

Subtitles extracted by `dump` and consumed by `create` / `make` follow:

```text
[#]<a>_<b>_<c>.<d>
```

| Part | Meaning | Details |
| :--- | :--- | :--- |
| `#` | Default track flag (optional) | Leading `#` marks this subtitle track as the **default track** |
| `a` | Track ID / video stem | Track ID in `dump`/`make` (e.g. `1`); **must exactly match the video filename without extension** in `create` |
| `b` | Subtitle language code | Supports both legacy ISO 639-2 (`chi`, `jpn`, `eng`) and modern **BCP 47 / IETF** tags (recommended: `zh-Hans`, `zh-Hant`, `en-US`, `ja`) |
| `c` | Subtitle track title (optional) | May contain underscores `_`, e.g. `SC_JP` |
| `d` | File extension | `.ass`, `.srt`, `.sup`, `.sub`, etc. |

### Common BCP 47 Tags

| Language | Recommended BCP 47 Tag | Legacy ISO 639-2 |
| :--- | :--- | :--- |
| Simplified Chinese | `zh-Hans` (or `zh-CN`) | `chi` |
| Traditional Chinese | `zh-Hant` (or `zh-TW` / `zh-HK`) | `chi` |
| Japanese | `ja` | `jpn` |
| English | `en` / `en-US` / `en-GB` | `eng` |
| Undetermined | `und` | `und` |

> When muxing with `zh-Hans` or `zh-Hant`, modern `mkvmerge` writes both `language_ietf` and the legacy `language: chi` fallback, ensuring accurate Simplified/Traditional display across mpv, PotPlayer, Infuse, Jellyfin, Emby, Plex, and Kodi. Full tag list: [IANA Language Subtag Registry](https://www.iana.org/assignments/language-subtag-registry/language-subtag-registry).

---

## Font Cache Architecture & Version-Aware Matching

### 1. Cache Directory Resolution (Shared Between GUI & CLI)
Priority from highest to lowest:
1. CLI flag `--font-cache-dir <path>`
2. Environment variable `MKVTOOL_CACHE_DIR`
3. `cacheDir` inside `config.json` (next to the executable, or `~/.mkvtool/config.json` if the install dir is read-only)
4. Default portable **`caches`** folder next to the executable (falling back to `~/.mkvtool/caches` if the install dir is read-only)

### 2. Multi-Directory & Incremental Caching
- Each cached directory generates one `<MD5>.cache` JSON index using a canonicalized path (so `M:\fonts` and `M:\fonts\` never create duplicate caches). Only metadata and file paths are stored; font binaries are not copied.
- Caching multiple directories without `-c` keeps all `.cache` files active simultaneously.
- Re-running `cache` on an existing directory (such as a NAS mount) compares `size` and `mtime` per font, reusing unchanged entries without re-reading them over the network and automatically removing entries for deleted files.

### 3. Font Matching & Version Priority (Strategy 1)
When multiple versions of the same font exist across folders or caches:
1. **Source priority**: Explicit `-f` / `Extra fonts folder` (or subtitle-adjacent `fonts/`) > global cache.
2. **Format & version ranking**:
   - **`.ttf` / `.ttc` before `.otf`** (TrueType outlines provide significantly higher subsetting reliability and cross-player compatibility—especially with legacy GDI/VSFilter renderers and TV boxes—compared to CFF `.otf`).
   - Within the same format group: **SFNT `NameIDVersion` descending** → **file `mtime` descending**.
3. **Missing-glyph fallback**: In strict font check mode (default), if an older `.ttf` is missing a glyph required by the subtitle, it is skipped and the matcher automatically proceeds to the next candidate (including a newer `.otf` that contains the glyph).

---

## Warnings & Troubleshooting

> **⚠️ Special Characters Warning**
> Avoid special characters such as `/`, `\`, `"`, `'`, `!`, or stray `#` (outside the leading default-track prefix) in track titles, subtitle filenames, and font filenames to prevent path-splitting or `mkvmerge` argument parsing issues.

* **Disable CLI update check**: Set environment variable `MKVTOOL_NO_UPDATE_CHECK=1`.
* **NAS / network drive fonts**: Caches store absolute paths (e.g., `M:\fonts\xxx.ttf`). Make sure the network drive is mounted during subsetting; unreachable entries are skipped safely.
* **Pinpointing broken `.ass` files**: Run `mkvtool list -f ./f ./s` on the entire subtitle directory; only files with missing fonts or missing characters are flagged with their exact filename and missing glyphs.

---

## Building from Source & Automated Releases

### Automated Multi-OS Releases via GitHub Actions
Push a `v*` tag (e.g. `git tag v0.1.1 && git push origin v0.1.1`) or manually run the `Release` workflow to build and publish:
- **6 CLI binaries**: `windows/linux/osx` × `amd64/arm64` plus `mkvtool-next.zip` (Windows CLI binaries include embedded icon and version metadata)
- **Windows GUI bundle**: `mkvtool-win64.zip` (`mkvtool.exe` with icon + Zig-linked self-contained `mkvlib.so` + Avalonia native DLLs)

### Local Cross-Compilation via Docker (CLI + Windows `mkvlib.so`)
```bash
mkdir -p dist
docker run --rm \
  -v "$(pwd):/src" \
  -v "$(pwd)/dist:/dist" \
  --entrypoint /src/builder-docker/script/build.sh \
  ac79b0c6/mkvtool-builder:next
```

### Local Windows GUI Build (Requires .NET 8 SDK)
Stage `mkvlib.so` inside `mkvtool-gui/` and run:
```powershell
dotnet publish mkvtool-gui/mkvtool.csproj -c Release -r win-x64 --self-contained true /p:PublishSingleFile=true /p:AssemblyName=mkvtool /p:DebugType=none -o build
```

---

## License & Credits

- Upstream project: [MkvAutoSubset/MkvAutoSubset](https://github.com/MkvAutoSubset/MkvAutoSubset)
- Licensed under **GNU GPL v3.0** — see [LICENSE](LICENSE).
