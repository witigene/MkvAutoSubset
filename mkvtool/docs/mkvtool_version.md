## mkvtool version

[English](mkvtool_version.md) | [简体中文](../docs_zh/mkvtool_version.md)

Display the `mkvtool` version, platform/architecture, underlying `mkvlib` version, and upstream base version (`MkvAutoSubset v5.6.4`).

### Synopsis

```text
mkvtool version [flags]
```

Aliases: `version`, `v`

### Options

```text
  -h, --help   Help for version.
```

*(Also inherits all [global options](mkvtool.md#global-options-inherited-by-all-subcommands).)*

### Example

```powershell
mkvtool version
# MKV Tool v0.1.1 windows/amd64 (powered by mkvlib 3.1.4+v0.1.1, based on MkvAutoSubset v5.6.4)
```

> Tip: Set `MKVTOOL_NO_UPDATE_CHECK=1` to disable the background GitHub latest-release check.

### SEE ALSO

* [mkvtool](mkvtool.md) - Main CLI reference
* [mkvtool doctor](mkvtool_doctor.md) - Full environment and dependency diagnostics
