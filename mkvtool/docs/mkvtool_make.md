## mkvtool make

[English](mkvtool_make.md) | [简体中文](../docs_zh/mkvtool_make.md)

Remux extracted/subsetted subtitles and fonts from a `data` directory back into the source videos (replacing original subtitles and font attachments).

### Synopsis

```text
mkvtool make <video-dir> [data-dir] [output-dir] [flags]
```

Aliases: `make`, `m`

Defaults: `[data-dir]` = `data`, `[output-dir]` = `dist`.

### Options

```text
  -n, --disable-overwrite          Skip files if the output file already exists.
  -m, --enable-mks-output          Output standalone .mks subtitle containers instead of .mkv.
  -l, --subtitle-language string   Fallback subtitle language when omitted in filename. (default "chi")
  -t, --subtitle-title string      Fallback subtitle track title when omitted in filename.
  -h, --help                       Help for make.
```

*(Also inherits all [global options](mkvtool.md#global-options-inherited-by-all-subcommands).)*

### Expected Directory Structure

`data-dir` mirrors the relative directory structure of `video-dir` (this layout is generated automatically by `mkvtool dump`):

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

> **Pro Tip**: Pointing `[data-dir]` at an **empty directory** strips all subtitles and font attachments from every MKV in `<video-dir>`, producing clean video+audio MKV files.

### Examples

```powershell
# Standard dump + make workflow
mkvtool dump ./bangumi ./data
mkvtool make ./bangumi ./data ./dist

# Output standalone .mks subtitle packages
mkvtool make ./bangumi ./data ./dist -m

# Strip all subtitles and fonts using an empty data folder
mkdir empty_data
mkvtool make ./bangumi ./empty_data ./clean_out
```

### SEE ALSO

* [mkvtool](mkvtool.md) - Main CLI reference
* [mkvtool dump](mkvtool_dump.md) - Extract subtitles and fonts from MKV files
