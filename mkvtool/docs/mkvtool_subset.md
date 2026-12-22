## mkvtool subset

[English](mkvtool_subset.md) | [简体中文](../docs_zh/mkvtool_subset.md)

Subset the fonts referenced by one or more `.ass` subtitle files (or a folder of `.ass` files), rewrite font references in the `.ass` files, and optionally generate soft-subbed or burned-in test videos.

### Synopsis

```text
mkvtool subset <ass-file...|ass-dir> [flags]
```

Aliases: `subset`, `s`

### Options

```text
  -f, --font-dir string        Specify an extra fonts folder (searched before global cache; defaults to sibling "fonts/" folder).
  -o, --output-dir string      Specify the output folder (defaults to the subtitle folder).
  -n, --no-create-sub-dir      Write outputs directly to output folder instead of creating a "subsetted" subfolder.
  -v, --test-video string      Source video path for creating a test video (use "-" for a generated blank black video; requires FFmpeg).
  -b, --video-burn-subtitle    Hardsub (burn) subtitles into the test video (requires FFmpeg).
  -e, --video-encoder string   FFmpeg video encoder for test video generation. (default "libx264")
  -h, --help                   Help for subset.
```

*(Also inherits all [global options](mkvtool.md#global-options-inherited-by-all-subcommands), including `--enable-pgs-output`, `--enable-ass-pgs-coexist`, `--resolution`, `--framerate`, `--no-font-rename`, `--no-font-check`, `--no-font-check-strict`.)*

### Examples

```powershell
# Subset a single ASS file (outputs to ./subsetted/)
mkvtool subset test.ass

# Subset multiple ASS files together (shares subsetted font names cleanly)
mkvtool subset ep01_sc.ass ep01_tc.ass -f ./fonts

# Subset an entire folder of ASS files into a custom output directory without "subsetted/" subfolder
mkvtool subset ./subs -f ./fonts -o ./out -n

# Convert ASS to PGS bitmap subtitles at 1080p 23.976fps
mkvtool subset test.ass --enable-pgs-output --resolution 1080p --framerate 23.976

# Generate a blank black test video with burned-in subtitles for quick visual verification
mkvtool subset test.ass -v "-" -b
```

### SEE ALSO

* [mkvtool](mkvtool.md) - Main CLI reference
* [mkvtool list](mkvtool_list.md) - Check required and missing fonts before subsetting
