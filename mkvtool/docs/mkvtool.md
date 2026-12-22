## mkvtool

[English](mkvtool.md) | [简体中文](../docs_zh/mkvtool.md) | [Back to README](../../README_EN.md)

MKV Tool - A versatile CLI for ASS subtitle font subsetting, ASS-to-PGS conversion, and batch MKV extraction/muxing (`v0.1.1`, based on upstream `MkvAutoSubset v5.6.4`).

### Synopsis

```text
mkvtool <subcommand> [flags]
```

### Global Options (Inherited by All Subcommands)

```text
      --enable-ass-pgs-coexist   Enable PGS and ASS coexistence mode.
      --enable-pgs-output        Enable PGS output mode.
      --font-cache-dir string    Specify the font cache directory path (overrides MKVTOOL_CACHE_DIR and config.json; default "<exe_dir>/caches", or "~/.mkvtool/caches" if read-only).
      --framerate string         Set PGS or blank video frame rate (e.g., 23.976, 24, 25, 30, 29.97, 50, 59.94, 60, or custom like 15/1). (default "23.976")
  -h, --help                     Show help for command.
      --log string               Specify a log file path to mirror console output (empty = console only).
      --no-font-check            Disable font glyph check mode.
      --no-font-check-strict     Disable strict font check mode (continue even if missing glyphs or mixed font names are found).
      --no-font-rename           Disable random 8-char font renaming during subsetting.
      --resolution string        Set PGS or blank video resolution (e.g., 720p, 1080p, 2k, 4k, or custom like 720*480). (default "1920*1080")
```

### Environment Variables & Shared Config

- `MKVTOOL_CACHE_DIR`: Overrides the font cache directory (lower priority than `--font-cache-dir`, higher than `config.json` and default `<exe_dir>/caches`).
- `MKVTOOL_NO_UPDATE_CHECK=1`: Disables the background GitHub release check on startup.
- `config.json` (next to the executable, shared with Windows GUI): Stores persistent `cacheDir` and `cacheWorkers`.

### Subtitle Filename Convention (`#a_b_c.d`)

Used across `dump`, `make`, and `create`:
- `#` (optional leading prefix): Marks the subtitle track as the **default track**.
- `a`: Track ID in `dump`/`make`, or **exact video stem (without extension)** in `create`.
- `b`: Language code — supports both legacy ISO 639-2 (`chi`, `jpn`, `eng`) and **BCP 47 / IETF** tags (recommended: `zh-Hans`, `zh-Hant`, `zh-CN`, `en-US`, `ja`).
- `c` (optional): Track title (underscores `_` allowed).
- `d`: Subtitle extension (`.ass`, `.srt`, `.sup`, `.sub`, etc.).

> **Warning**: Avoid special characters (`/`, `\`, `"`, `'`, `!`, or stray `#`) in track names, subtitle filenames, and font filenames to prevent path-splitting or `mkvmerge` argument issues.

### Subcommands

* [mkvtool cache](mkvtool_cache.md) - Create or incrementally update font caches
* [mkvtool create](mkvtool_create.md) - Create MKV files from source folders (`v/s/f/o`)
* [mkvtool doctor](mkvtool_doctor.md) - Check dependencies, cache path, and auto-configure Windows PATH
* [mkvtool dump](mkvtool_dump.md) - Extract subtitles & fonts from MKV file(s) with BCP 47 language preservation
* [mkvtool info](mkvtool_info.md) - Display font family names, styles, and internal version
* [mkvtool list](mkvtool_list.md) - Check required/missing fonts and pinpoint broken `.ass` files
* [mkvtool make](mkvtool_make.md) - Combine dumped/subsetted subtitles and fonts back into MKV files
* [mkvtool query](mkvtool_query.md) - Check whether MKV file(s) need font subsetting
* [mkvtool subset](mkvtool_subset.md) - Subset fonts used by ASS file(s) and optionally generate test videos
* [mkvtool version](mkvtool_version.md) - Display application and `mkvlib` version
* [mkvtool completion](mkvtool_completion.md) - Generate shell autocompletion scripts
