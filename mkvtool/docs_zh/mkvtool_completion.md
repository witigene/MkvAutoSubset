## mkvtool completion

[English](../docs/mkvtool_completion.md) | **简体中文**

为指定 Shell（`bash`、`zsh`、`fish`、`powershell`）生成 `mkvtool` 命令行自动补全脚本。

### 用法

```text
mkvtool completion <bash|fish|powershell|zsh> [flags]
```

### 示例

```powershell
# PowerShell（当前会话生效）
mkvtool completion powershell | Out-String | Invoke-Expression

# Bash
source <(mkvtool completion bash)

# Zsh
mkvtool completion zsh > "${fpath[1]}/_mkvtool"
```

### 相关命令

* [mkvtool](mkvtool.md) - 命令行总览
* 详细 Shell 安装指引可参阅英文补全文档：[bash](../docs/mkvtool_completion_bash.md) · [fish](../docs/mkvtool_completion_fish.md) · [powershell](../docs/mkvtool_completion_powershell.md) · [zsh](../docs/mkvtool_completion_zsh.md)
