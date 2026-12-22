## mkvtool cache

[English](mkvtool_cache.md) | [简体中文](../docs_zh/mkvtool_cache.md)

Create or incrementally update font caches for a directory (recursively scans all subdirectories for `.ttf`, `.otf`, and `.ttc` files).

### Synopsis

```text
mkvtool cache <font-dir> [flags]
```

### Options

```text
  -c, --clean-old-cache   Clean all existing cache files before rebuilding from scratch.
  -w, --workers int       Number of concurrent workers for scanning fonts (1-64). (default 12)
  -h, --help              Help for cache.
```

*(Also inherits all [global options](mkvtool.md#global-options-inherited-by-all-subcommands).)*

### Behavior & Notes

- **Incremental Updates**: Each cache file stores per-font `size`, `mtime`, and SFNT `NameIDVersion`. Re-running `mkvtool cache <font-dir>` without `-c` skips unchanged fonts (no network re-read on NAS/SMB mounts), parses only new/modified fonts, and automatically removes entries for deleted files.
- **Multi-Directory Support**: Each directory maps to `<MD5(normalized_path)>.cache`. Caching multiple directories without `-c` keeps all caches active together, and canonical path normalization ensures `M:\fonts` and `M:\fonts\` never create duplicates.
- **Version-Aware Matching (Strategy 1)**: When matching fonts from cache, `.ttf`/`.ttc` are prioritized over `.otf` for subsetting and player compatibility; within the same format group, candidates are sorted by **version descending → `mtime` descending**. Under strict glyph checking, an older `.ttf` missing required characters will automatically fall through to a complete candidate (including a newer `.otf`).
- **Shared with Windows GUI**: Both CLI and GUI share `<exe_dir>/caches` (or `MKVTOOL_CACHE_DIR` / `config.json`).

### Examples

```powershell
# Initial scan of a NAS font library (all subdirectories included)
mkvtool cache "M:\fonts"

# Incremental update with 16 concurrent workers
mkvtool cache "M:\fonts" -w 16

# Add a second font directory without clearing the first
mkvtool cache "D:\ExtraFonts"

# Force clean rebuild of all caches
mkvtool cache "M:\fonts" -c

# Store cache in a custom directory
mkvtool cache "M:\fonts" --font-cache-dir "D:\mkvtool-caches"
```

### SEE ALSO

* [mkvtool](mkvtool.md) - Main CLI reference
* [mkvtool doctor](mkvtool_doctor.md) - Check active cache directory and its config source
