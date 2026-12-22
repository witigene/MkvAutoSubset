## mkvtool query

[English](mkvtool_query.md) | [简体中文](../docs_zh/mkvtool_query.md)

Check whether a single MKV file or all MKV files inside a folder already contain subsetted fonts.

### Synopsis

```text
mkvtool query <mkv-file|mkv-dir> [output-file] [flags]
```

Aliases: `query`, `q`

- For a **single MKV file**: prints `Need font subset: true/false`.
- For a **directory**: recursively scans all `.mkv` files and writes the paths of files that still need subsetting into `[output-file]` (default `result.txt`).

### Options

```text
  -h, --help   Help for query.
```

*(Also inherits all [global options](mkvtool.md#global-options-inherited-by-all-subcommands).)*

### Examples

```powershell
# Check a single MKV file
mkvtool query episode01.mkv

# Scan an entire library and write un-subsetted MKV paths to todo.txt
mkvtool query ./bangumi todo.txt
```

### SEE ALSO

* [mkvtool](mkvtool.md) - Main CLI reference
* [mkvtool dump](mkvtool_dump.md) - Dump and subset MKV files
