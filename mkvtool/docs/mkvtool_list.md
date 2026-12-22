## mkvtool list

[English](mkvtool_list.md) | [简体中文](../docs_zh/mkvtool_list.md)

Analyze one `.ass` file or an entire folder of `.ass` files to list required fonts, detect missing fonts or missing glyphs (pinpointing exact `.ass` filenames), and optionally copy matched fonts from cache to an output directory.

### Synopsis

```text
mkvtool list <ass-file|ass-dir> [output-dir] [flags]
```

Aliases: `list`, `l`

### Options

```text
  -f, --font-dir string   Specify an extra fonts folder (searched before global cache).
  -h, --help              Help for list.
```

*(Also inherits all [global options](mkvtool.md#global-options-inherited-by-all-subcommands).)*

### Per-Subtitle Diagnostics

When checking an entire folder (e.g. `mkvtool l -f ./f ./s`), healthy files remain quiet while issues pinpoint the exact `.ass` file(s):

```text
{C01}Font [Source Han Sans SC] -> "M:\fonts\SHSans-Regular.ttf"[0] missing char(s): "䶮"
  -> Subtitle "EP03_zh-Hans.ass" missing char(s): "䶮"
Missing the font: "MissingFont^Regular" (used by: "EP05_zh-Hans.ass", "EP08_zh-Hans.ass").
```

### Examples

```powershell
# Check all .ass files in ./s using ./f plus global font cache
mkvtool list -f ./f ./s

# Non-strict check (show warnings without failing on partial missing glyphs)
mkvtool l -f ./f ./s --no-font-check-strict

# List fonts and copy all matched fonts from cache into ./collected_fonts
mkvtool list ./s ./collected_fonts
```

### SEE ALSO

* [mkvtool](mkvtool.md) - Main CLI reference
* [mkvtool subset](mkvtool_subset.md) - Perform ASS font subsetting
* [mkvtool cache](mkvtool_cache.md) - Build or update font caches
