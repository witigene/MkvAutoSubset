## mkvtool completion

[English](mkvtool_completion.md) | [简体中文](../docs_zh/mkvtool_completion.md)

Generate the autocompletion script for `mkvtool` for the specified shell (`bash`, `zsh`, `fish`, `powershell`).

### Synopsis

```text
mkvtool completion <bash|fish|powershell|zsh> [flags]
```

### Examples

```powershell
# PowerShell (current session)
mkvtool completion powershell | Out-String | Invoke-Expression

# Bash
source <(mkvtool completion bash)

# Zsh
mkvtool completion zsh > "${fpath[1]}/_mkvtool"
```

### SEE ALSO

* [mkvtool](mkvtool.md) - Main CLI reference
* [mkvtool completion bash](mkvtool_completion_bash.md)
* [mkvtool completion fish](mkvtool_completion_fish.md)
* [mkvtool completion powershell](mkvtool_completion_powershell.md)
* [mkvtool completion zsh](mkvtool_completion_zsh.md)
