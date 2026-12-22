## mkvtool dump

[English](mkvtool_dump.md) | [简体中文](../docs_zh/mkvtool_dump.md)

Extract subtitles and font attachments from a single MKV file or recursively from a folder of MKV files, with optional ASS font subsetting and BCP 47 language preservation.

### Synopsis

```text
mkvtool dump <mkv-file|mkv-dir> [output-dir] [flags]
```

Aliases: `dump`, `d`

Default `[output-dir]` is `data`.

### Options

```text
  -l, --subtitle-language string   Override dumped subtitle language (blank = preserve original language_ietf/language; e.g. "zh-Hans" or "1:zh-Hans,2:zh-Hant").
  -n, --no-subset                  Extract subtitles and fonts only, without running font subsetting.
  -h, --help                       Help for dump.
```

*(Also inherits all [global options](mkvtool.md#global-options-inherited-by-all-subcommands).)*

### Language Preservation & Override Rules

- **Default (blank `-l`)**: Reads `language_ietf` from `mkvmerge -J` first (preserving exact BCP 47 tags such as `zh-Hans`, `zh-Hant`, `zh-CN`, `en-US`, `ja`), falling back to legacy `language` (`chi`, `eng`, `jpn`) only if `language_ietf` is absent.
- **Uniform Override** (e.g., `-l zh-Hans`): Writes `zh-Hans` into every extracted subtitle filename.
- **Per-Track Override** (e.g., `-l "1:zh-Hans,2:zh-Hant"`): Sets the language for the specified track IDs while keeping all other subtitle tracks' original languages intact.

### Output Filename Format

Extracted subtitles follow `[#]<track-id>_<lang>_<track-name>.<ext>`:
- Leading `#` indicates the track had the `default_track` flag set.
- `SubStationAlpha` tracks use `.ass`; other subtitle codecs use `.sub`.
- Font attachments are extracted into `<output>/fonts/`; subsetted `.ass` and fonts are written to `<output>/subsetted/`.

### Examples

```powershell
# Dump a single MKV with subsetting (preserves original zh-Hans / zh-Hant tags)
mkvtool dump episode01.mkv ./out

# Dump an entire folder without subsetting
mkvtool dump ./bangumi ./data -n

# Override all dumped subtitle tracks to zh-Hans
mkvtool dump episode01.mkv ./out -n -l zh-Hans

# Override track 1 and track 2 individually, leaving other tracks unchanged
mkvtool dump episode01.mkv ./out -l "1:zh-Hans,2:zh-Hant"
```

### SEE ALSO

* [mkvtool](mkvtool.md) - Main CLI reference
* [mkvtool make](mkvtool_make.md) - Remux dumped data back into MKV files
