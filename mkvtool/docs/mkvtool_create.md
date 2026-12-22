## mkvtool create

[English](mkvtool_create.md) | [简体中文](../docs_zh/mkvtool_create.md)

Create MKV (or MKS) files in batch from structured source folders containing videos, subtitles, and optional fonts. ASS subtitles are automatically font-subsetted before muxing.

### Synopsis

```text
mkvtool create <input-dir> [flags]
```

Aliases: `create`, `c`

### Options

```text
  -c, --clean                      Strip original subtitles and font attachments from source videos (default: append).
  -n, --disable-overwrite          Skip files if the output file already exists.
  -m, --enable-mks-output          Output standalone .mks subtitle containers instead of .mkv.
  -f, --font-sub-dir string        Font subfolder name. (default "f")
  -o, --output-sub-dir string      Output subfolder name. (default "o")
  -s, --subtitle-sub-dir string    Subtitle subfolder name. (default "s")
  -v, --video-sub-dir string       Video subfolder name. (default "v")
  -l, --subtitle-language string   Fallback subtitle language when omitted in filename. (default "chi")
  -t, --subtitle-title string      Fallback subtitle track title when omitted in filename.
  -h, --help                       Help for create.
```

*(Also inherits all [global options](mkvtool.md#global-options-inherited-by-all-subcommands).)*

### Directory Layout & Subtitle Naming

```text
work/
├── v/                                   # Source videos (.mkv, .mp4, .avi, ...)
│   ├── EP01.mp4
│   └── EP02.mkv
├── s/                                   # Matched subtitles: [#]<video-stem>_<lang>_<title>.<ext>
│   ├── #EP01_zh-Hans_简体中文.ass         # Default track, BCP 47 zh-Hans, title "简体中文"
│   ├── EP01_zh-Hant_繁體中文.ass          # Non-default, BCP 47 zh-Hant, title "繁體中文"
│   ├── EP01_ja_日本語.sup                 # PGS track, Japanese
│   ├── EP01_en-US_English.srt            # SRT track, US English
│   └── EP02_zh-Hans_简日_双语.ass         # Underscores in track title are preserved
├── f/                                   # Optional extra fonts (searched before global cache)
│   └── SpecialFont.ttf
└── o/                                   # Output directory (created automatically)
```

### Examples

```powershell
# Standard batch creation (appends subtitles/fonts to existing tracks)
mkvtool create ./work

# Strip existing subtitles/fonts from source videos before muxing new ones
mkvtool create ./work -c

# Output standalone .mks subtitle files instead of full video MKVs
mkvtool create ./work -m

# Skip already-generated output files
mkvtool create ./work -c -n
```

### Warnings

- Avoid `/`, `\`, `"`, `'`, `!`, or non-leading `#` in subtitle titles and filenames.
- The `<video-stem>` prefix in `s/` must match the video filename (without extension) in `v/` verbatim.

### SEE ALSO

* [mkvtool](mkvtool.md) - Main CLI reference
* [mkvtool list](mkvtool_list.md) - Pre-check all ASS files in `s/` before running `create`
