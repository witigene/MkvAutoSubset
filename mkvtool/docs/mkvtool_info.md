## mkvtool info

[English](mkvtool_info.md) | [简体中文](../docs_zh/mkvtool_info.md)

Inspect a `.ttf`, `.otf`, or `.ttc` font file and display each face's internal index, family/full/PostScript names, styles (`Subfamily`), and SFNT `Version` string (`NameIDVersion`, ID=5).

### Synopsis

```text
mkvtool info <font-file> [flags]
```

Aliases: `info`, `i`

### Options

```text
  -h, --help   Help for info.
```

*(Also inherits all [global options](mkvtool.md#global-options-inherited-by-all-subcommands).)*

### Examples

```powershell
mkvtool info "M:\fonts\SourceHanSansSC-Regular.ttf"
mkvtool i "C:\Windows\Fonts\msyh.ttc"
```

### SEE ALSO

* [mkvtool](mkvtool.md) - Main CLI reference
* [mkvtool cache](mkvtool_cache.md) - Cache font metadata & versions
