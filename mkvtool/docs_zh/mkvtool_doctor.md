## mkvtool doctor

[English](../docs/mkvtool_doctor.md) | **简体中文**

检查外部依赖（`MKVToolNix`、`FFmpeg`）、当前生效的字体缓存目录及其来源，以及 `PATH` 环境变量状态。在 Windows 上支持通过 `--fix` 交互式选择扫描目录，一键自动配置用户环境变量 `PATH`。

### 用法

```text
mkvtool doctor [flags]
```

### 选项

```text
      --fix               Windows 专属：自动将 mkvtool 及探测到的 MKVToolNix/FFmpeg 目录写入 Windows 用户 PATH。
  -s, --scan-dir string   额外指定要扫描 MKVToolNix/FFmpeg 的目录（可多次传入）。
  -y, --yes               配合 --fix 使用，跳过交互式目录输入提示。
  -h, --help              查看 doctor 帮助。
```

### 检测内容

1. **程序目录与缓存路径**：显示 `mkvtool` 所在目录、当前生效的字体缓存目录，以及来源（`MKVTOOL_CACHE_DIR` / `config.json` / 默认同级 `caches`）。
2. **MKVToolNix（`mkvmerge` & `mkvextract`）**：执行 `dump`、`make`、`create`、`query` 必需。
3. **FFmpeg（`ffmpeg`）**：可选，仅 `subset -v` 生成测试视频时需要。
4. **跨平台常见路径与安装指引**：按当前操作系统（Windows / Linux / macOS）列出配套软件常见安装位置以及对应的安装命令（`winget`、`apt`、`apk`、`pacman`、`brew`）。

### 示例

```powershell
# 只读诊断（Windows / Linux / macOS 通用）
mkvtool doctor

# Windows：交互式输入要扫描的自定义目录（或直接回车扫默认常见路径），自动写入用户 PATH
mkvtool doctor --fix

# Windows：非交互式直接扫描指定目录 + 常见默认位置并写入用户 PATH
mkvtool doctor --fix -y -s "D:\Tools" -s "C:\PortableApps"
```

> 说明：在 Linux 和 macOS 上运行 `--fix` 不会自动修改 Shell 配置文件，而是输出可直接粘贴到 `~/.bashrc` 或 `~/.zshrc` 的 `export PATH="..."` 命令。

### 相关命令

* [mkvtool](mkvtool.md) - 命令行总览
* [mkvtool cache](mkvtool_cache.md) - 建立或更新字体缓存
