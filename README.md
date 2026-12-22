# Mkv Auto Subset (Enhanced Fork)

**简体中文** | [English](README_EN.md)

![GitHub release](https://img.shields.io/github/v/release/witigene/MkvAutoSubset?include_prereleases)
![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)

ASS 字幕字体子集化 · ASS 转 PGS · MKV 批量提取与封装工具

> 本仓库是 [MkvAutoSubset/MkvAutoSubset](https://github.com/MkvAutoSubset/MkvAutoSubset)（基于上游 **`v5.6.4`**）的增强改进分支，完全遵循原项目 **GNU GPL v3.0** 开源协议并保留原作者全部署名与版权。
>
> **完整命令参考手册**：[中文命令手册](mkvtool/docs_zh/mkvtool.md) · [English Command Reference](mkvtool/docs/mkvtool.md)

---

## 目录

- [相对上游 v5.6.4 的改进（v0.1.1）](#相对上游-v564-的改进v011)
- [什么是字幕字体子集化](#什么是字幕字体子集化)
- [下载与依赖安装（含环境变量自动配置）](#下载与依赖安装含环境变量自动配置)
- [Windows GUI 使用指南](#windows-gui-使用指南)
- [CLI 常用工作流与示例](#cli-常用工作流与示例)
- [字幕文件名规范与 BCP 47 语言标签](#字幕文件名规范与-bcp-47-语言标签)
- [字体缓存机制与版本优先匹配](#字体缓存机制与版本优先匹配)
- [注意事项与常见问题排查](#注意事项与常见问题排查)
- [源码编译与自动发版](#源码编译与自动发版)

---

## 相对上游 v5.6.4 的改进（v0.1.1）

1. **`dump` 原样保留 BCP 47 轨道语言 + 支持指定语言**：
   - 解析 `mkvmerge -J` 的 `language_ietf` 字段（无该字段时回退 `language`），抽取 `zh-Hans`、`zh-Hant`、`zh-CN`、`en-US` 等轨道时不再退化成 `chi`/`eng`。
   - CLI `dump` 新增 `-l` / `--subtitle-language`，GUI `Dump` 面板新增 `Subtitle language` 输入框，支持留空原样保留、统一指定（`zh-Hans`）或按轨指定（`1:zh-Hans,2:zh-Hant`）。
   - 修复原版 `DumpMKV` 对多条 ASS 轨道重复执行子集化的问题；`Standard workflow` 全流程同步保留原始语言标签。
2. **精确到具体 `.ass` 文件的字体问题诊断**：
   - 运行 `list`、`subset`、`create`、`make` 时，遇到缺字体、字体缺字、同一字体文件混用多字体名，直接输出对应的具体 `.ass` 文件名与缺失字符，无需手动写循环脚本逐个文件排查。
3. **字体缓存全面升级（针对 NAS 与多目录字体库）**：
   - **默认便携缓存目录（GUI 与 CLI 共享）**：默认保存在与可执行文件同级的 `caches` 目录（只读安装目录自动回退 `~/.mkvtool/caches`）。优先级：`CLI --font-cache-dir` > `环境变量 MKVTOOL_CACHE_DIR` > 同级 `config.json` > 默认同级 `caches`。
   - **单目录增量缓存**：记录每个字体的 `size` 与 `mtime`，重复扫描同一目录（如 NAS 挂载盘）时直接复用未变动字体，只解析新增/改动文件并自动移除已删字体。
   - **版本号优先匹配**：解析并缓存 SFNT `NameIDVersion`（ID=5）与 `mtime`，同名同样式按「`.ttf`/`.ttc` 优先于 `.otf` → 版本号降序 → 修改时间降序」自动选用最新版本。
   - **路径规范化与高并发扫描**：规范化路径防重复缓存；修复原版扫描加锁串行化的 Bug，默认 12 并发，支持 1–64 可调。
4. **环境诊断与 Windows 一键配置 `PATH`**：
   - CLI 新增跨平台 `mkvtool doctor`（检查依赖、展示各系统常见安装路径与安装命令）及 Windows 专属 `mkvtool doctor --fix`（支持用户指定扫描目录一键写入用户 `PATH`）。
   - Windows GUI `Cache / Settings` 新增 `Environment / Dependencies` 面板，支持一键检测、自动添加 `PATH`、手动定位 `MKVToolNix` / `FFmpeg` 目录并实时生效。
5. **Windows GUI 完善与全平台自动 Release**：
   - 内置应用图标（Windows GUI 文件图标、任务栏、窗口标题栏 + Windows CLI 文件图标）。
   - Windows `mkvlib.so` 通过 Zig 静态链接构建，彻底解决裸机运行 GUI 报 `Missing mkvlib.` 缺 MinGW 运行库的问题。
   - GUI 所有设置与缓存目录自动持久化至 `config.json`，并修复原版选择缓存字体目录误清空 `Standard workflow` 路径的 Bug。
   - 改造 GitHub Actions，推送 `v*` Tag 自动发布 6 平台 CLI（Windows/Linux/macOS × amd64/arm64 + `mkvtool-next.zip`）与 Windows GUI（`mkvtool-win64.zip`）。

---

## 什么是字幕字体子集化

- ASS/SSA 特效字幕常引用大量外部字体。为保证在不同播放器与设备上呈现一致效果，通常需要将字幕和字体一同内封进 MKV 容器。
- 完整中文字体动辄几十 MB，一部番剧若引用多个字体，仅字体就会额外增加上百 MB 体积，严重浪费存储并拖慢局域网/公网串流缓冲。
- **字体子集化（Font Subsetting）**会精确分析字幕实际用到的字符，仅提取这些字形重新打包成极小的子集字体并重命名防冲突，大幅缩小体积同时保持显示效果一致。
- 本分支基于 `next` 架构（底层 C + Go 原生实现），**不再依赖 Python / FontTools / ass2bdnxml**。

---

## 下载与依赖安装（含环境变量自动配置）

### 1. 下载程序

前往 [Releases 页面](https://github.com/witigene/MkvAutoSubset/releases/latest) 下载：
- **Windows 图形界面版**：`mkvtool-win64.zip`（解压后包含 `mkvtool.exe`、`mkvlib.so`、`libSkiaSharp.dll`、`libHarfBuzzSharp.dll`，必须保持在同一目录）。
- **多平台命令行版**：按系统下载对应可执行文件（`mkvtool-windows-amd64.exe`、`mkvtool-linux-amd64`、`mkvtool-osx-arm64` 等），或下载全平台合集 `mkvtool-next.zip`。

### 2. 安装外部依赖（按需）

| 依赖 | 是否必需 | 用途 |
| :--- | :--- | :--- |
| **MKVToolNix** (`mkvmerge` & `mkvextract`) | 涉及 MKV 提取/混流时必需 | `dump`、`make`、`create`、`query` |
| **FFmpeg** (`ffmpeg`) | 可选 | 仅 `subset -v` 生成测试视频/烧录字幕时需要 |

#### Windows 安装方式
推荐通过 `winget` 安装，或从官网下载安装/便携包：
```powershell
# 安装 MKVToolNix
winget install MoritzBunkus.MKVToolNix
# 官网下载：https://mkvtoolnix.download/downloads.html#windows

# 安装 FFmpeg（可选）
winget install Gyan.FFmpeg
# 官网下载：https://ffmpeg.org/download.html#build-windows
```
*Windows 常见安装位置*：`C:\Program Files\MKVToolNix`、`C:\Program Files (x86)\MKVToolNix`、`%LOCALAPPDATA%\Programs\MKVToolNix`、`%LOCALAPPDATA%\Microsoft\WinGet\Links`、`%USERPROFILE%\scoop\shims`、`C:\ProgramData\chocolatey\bin`。

#### Linux 安装方式
```bash
# Debian / Ubuntu / PVE LXC
sudo apt update && sudo apt install -y mkvtoolnix ffmpeg

# Alpine Linux
apk add mkvtoolnix ffmpeg

# Arch Linux
sudo pacman -S mkvtoolnix-cli ffmpeg
```
*Linux 常见位置*：`/usr/bin`、`/usr/local/bin`、`/snap/bin`、`~/.local/bin`。

#### macOS 安装方式
```bash
brew install mkvtoolnix ffmpeg
```
*macOS 常见位置*：`/opt/homebrew/bin`（Apple Silicon）、`/usr/local/bin`（Intel）、`/Applications/MKVToolNix-*.app/Contents/MacOS`。

#### Docker 镜像方式（`linux/amd64` + `linux/arm64`，已内置 `mkvtoolnix` & `ffmpeg`）
```bash
# 从 GitHub Container Registry 拉取（推荐，无匿名限速）
docker pull ghcr.io/witigene/mkvtool:latest

# 或从 Docker Hub 拉取
docker pull witigene/mkvtool:latest

# 运行容器（挂载本地字体目录、缓存目录与工作目录）
docker run --rm -it \
  -v /path/to/fonts:/fonts \
  -v /path/to/caches:/root/.mkvtool/caches \
  -v /path/to/work:/work \
  ghcr.io/witigene/mkvtool:latest
```

### 3. 自动配置环境变量（推荐）

#### 方式 A：CLI 一键检测与配置
```powershell
# 查看依赖、缓存路径及缺失组件安装指引（全平台通用）
mkvtool doctor

# Windows 自动配置用户 PATH（会提示输入自定义扫描目录，也可直接回车扫描常见默认目录）
mkvtool doctor --fix

# 也可以通过 -s 直接指定要扫描的目录（支持多次指定）
mkvtool doctor --fix -s "D:\Tools" -s "C:\Software"
```
> 在 Linux / macOS 上运行 `mkvtool doctor` 会给出可直接写入 `~/.bashrc` 或 `~/.zshrc` 的 `export PATH=...` 命令。

#### 方式 B：Windows GUI 一键配置
打开 `mkvtool.exe` → 切换到 **`Cache / Settings`** 标签页 → 在 **`Environment / Dependencies`** 面板：
1. 点击 **`Check Env`** 查看当前检测状态与安装指引；
2. 点击 **`Add to PATH`** 自动把 `mkvtool.exe` 所在目录和常见默认位置探测到的 `MKVToolNix`/`FFmpeg` 加入 Windows 用户环境变量 `Path` 并立即生效；
3. 如果你把软件装在了自定义目录（如 `D:\MyApps\MKVToolNix`），点击 **`Locate MKVToolNix...`** 或 **`Locate FFmpeg...`** 选中该文件夹即可自动校验并加入用户 `Path`。

#### 方式 C：Windows 手动配置环境变量
1. 打开 **系统属性 → 高级 → 环境变量 → 用户变量 → `Path` → 编辑**；
2. 新建并填入：`mkvtool` 所在目录、`MKVToolNix` 目录（含 `mkvmerge.exe` 和 `mkvextract.exe`）、以及可选的 `FFmpeg\bin` 目录；
3. 重新打开终端，执行 `mkvtool doctor` 或 `mkvtool version` 验证无缺失警告即可。

---

## Windows GUI 使用指南

双击 `mkvtool.exe` 启动后，界面左侧包含 4 个功能页，右侧为实时 `Log` 日志窗口：

1. **Subset**
   - **Check subsetted**：检测单个 MKV 文件或整个文件夹下哪些 MKV 尚未做过字体子集化。
   - **Do subset**：选择 `.ass` 字幕、额外字体目录（可选，留空自动查字幕同级 `fonts` 及全局缓存）、输出目录，一键子集化。
   - **Standard workflow**：输入原视频目录、临时数据目录、成品输出目录，自动执行「批量提取 + 子集化 + 保留原始 BCP 47 轨道语言 + 回封 MKV」。
2. **Dump / Make**
   - **Dump**：从单个 MKV 或文件夹提取字幕与字体。新增 **`Subtitle language`** 输入框：留空即原样保留原始 `language_ietf`/`language`，也可填单一语言（如 `zh-Hans`）或按轨指定（如 `1:zh-Hans,2:zh-Hant`）。
   - **Make**：将 `Dump` 提取并处理好的数据目录与原视频重新合流成 MKV。
3. **Create**
   - 分别选择视频目录、字幕目录、额外字体目录、输出目录，按[字幕文件名规范](#字幕文件名规范与-bcp-47-语言标签)自动匹配、子集化并批量封装 MKV。
4. **Cache / Settings**
   - **Create cache**：显示当前生效的缓存目录（支持 `Select...` 自定义目录与 `Default` 恢复默认同级 `caches`），选择字体目录后点击 `Go` 即可增量建立/更新缓存（勾选 `Clean old caches` 则清空后全量重建）。
   - **Environment / Dependencies**：检测并一键配置 `PATH`、手动定位 `MKVToolNix` / `FFmpeg`。
   - **Settings**：配置 ASS 转 PGS、缺字检查/严格模式、禁止字体改名、禁止覆盖、PGS 分辨率/帧率以及 **Cache workers** 扫描并发数；点击 **`Save`** 后自动持久化到同级 `config.json`，重启后自动恢复并与 CLI 共享缓存设置。

---

## CLI 常用工作流与示例

完整参数与每个子命令详细说明请参阅 **[中文命令参考手册](mkvtool/docs_zh/mkvtool.md)**。

### 1. 建立与增量更新字体缓存
```powershell
# 首次扫描（自动递归扫描所有子目录中的 .ttf / .otf / .ttc）
mkvtool cache "M:\fonts"

# 以后目录新增/修改/删除了字体，直接再跑一次即可自动增量更新
mkvtool cache "M:\fonts" -w 16

# 强制清空旧缓存并全量重建
mkvtool cache "M:\fonts" -c
```

### 2. 一键排查目录下所有 ASS 字幕的字体问题
```powershell
# 一次性检查整个 ./s 目录，仅对出问题的 .ass 文件精确报出文件名和缺失字符
mkvtool list -f ./f ./s

# 若需要即使遇到缺字也继续列出结果（非严格模式）
mkvtool list -f ./f ./s --no-font-check-strict
```

### 3. 单独对 ASS 字幕做字体子集化
```powershell
mkvtool subset test.ass                 # 单个字幕
mkvtool subset 01.ass 02.ass            # 多个字幕
mkvtool subset ./subs -f ./fonts        # 整个目录 + 指定额外字体目录
mkvtool subset test.ass -v "-" -b       # 顺便生成空白黑底烧录测试视频（需 FFmpeg）
```

### 4. 标准工作流：抽取已有 MKV 并子集化回封（`dump` + `make`）
```powershell
# 抽取并子集化，默认原样保留原 MKV 的 zh-Hans / zh-Hant / en-US 等轨道语言
mkvtool dump ./bangumi ./data

# 仅抽取不做子集化，并手动覆盖轨道语言
mkvtool dump ./bangumi ./data -n -l "1:zh-Hans,2:zh-Hant"

# 将处理完的 data 目录与原视频重新封装到 ./dist
mkvtool make ./bangumi ./data ./dist
```

`make` 对应的 `data` 目录结构如下（由 `dump` 自动生成）：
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
> **实用技巧**：运行 `mkvtool make ./bangumi ./empty_data ./dist`（指定一个空的 `data` 目录），可以批量剥离原 MKV 内所有字幕与字体，输出干净的视频轨+音频轨 MKV。

### 5. 一站式批量封装（`create`）
```powershell
mkvtool create ./work        # 默认追加字幕和字体
mkvtool create ./work -c     # -c 清空原视频内已有的字幕和字体
```
`./work` 默认目录结构：
```text
work/
├── v/                          # 视频文件（支持 mkv / mp4 / avi 等）
│   └── EP01.mp4
├── s/                          # 字幕文件（按下方命名规范自动匹配视频）
│   ├── #EP01_zh-Hans_简体中文.ass
│   ├── EP01_zh-Hant_繁體中文.ass
│   ├── EP01_ja_日本語.sup
│   └── EP01_en-US_English.srt
├── f/                          # 额外字体目录（优先于全局缓存，可留空）
│   └── CustomFont.ttf
└── o/                          # 输出成品目录（自动创建）
```

### 6. 其他常用命令
```powershell
mkvtool query ./bangumi         # 检查文件夹内哪些 MKV 尚未子集化（结果写入 result.txt）
mkvtool info font.ttf           # 查看字体内部名称、字重及 Version 版本号
mkvtool doctor                  # 检查依赖、缓存目录及环境变量配置
mkvtool version                 # 查看版本号与底层 mkvlib 信息
```

---

## 字幕文件名规范与 BCP 47 语言标签

`dump` 抽出的字幕与 `create` / `make` 读取的字幕统一遵循以下命名规则：

```text
[#]<a>_<b>_<c>.<d>
```

| 片段 | 含义 | 说明 |
| :--- | :--- | :--- |
| `#` | 默认轨道标记（可选） | 文件名以 `#` 开头表示该字幕轨设为**默认轨道** |
| `a` | 轨道编号 / 视频名 | `dump`/`make` 中为轨道 ID（如 `1`）；`create` 中**必须与视频文件主名完全一致**（不含扩展名） |
| `b` | 字幕语言代码 | 支持传统 ISO 639-2（`chi`、`jpn`、`eng`）及现代 **BCP 47 / IETF** 标签（推荐 `zh-Hans`、`zh-Hant`、`en-US`、`ja`） |
| `c` | 字幕轨道标题（可选） | 允许包含下划线 `_`，如 `简日_双语` |
| `d` | 字幕文件后缀 | 如 `.ass`、`.srt`、`.sup`、`.sub` |

### 常用 BCP 47 语言代码速查（推荐配合 MKVToolNix 使用）

| 语言 | 推荐 BCP 47 标签 | 旧版 ISO 639-2 |
| :--- | :--- | :--- |
| 简体中文 | `zh-Hans`（或 `zh-CN`） | `chi` |
| 繁体中文 | `zh-Hant`（或 `zh-TW` / `zh-HK`） | `chi` |
| 日语 | `ja` | `jpn` |
| 英语 | `en` / `en-US` / `en-GB` | `eng` |
| 未指定 | `und` | `und` |

> 使用 `zh-Hans` / `zh-Hant` 封装时，`mkvmerge` 会同时写入现代 `language_ietf` 字段与兼容的旧 `language: chi` 字段，在 mpv、PotPlayer、Infuse、Jellyfin、Emby、Plex、Kodi 等播放器上都能精准区分简繁中文。完整标准可查阅 [IANA Language Subtag Registry](https://www.iana.org/assignments/language-subtag-registry/language-subtag-registry)。

---

## 字体缓存机制与版本优先匹配

### 1. 缓存目录位置与共享规则
GUI 与 CLI **完全共享**同一缓存目录和同一份 `config.json`，解析优先级从高到低为：
1. CLI 命令行参数 `--font-cache-dir <路径>`
2. 环境变量 `MKVTOOL_CACHE_DIR`
3. 配置文件 `config.json`（位于可执行文件同级目录；若安装目录只读则回退 `~/.mkvtool/config.json`）中的 `cacheDir`
4. 默认位置：可执行文件同级 **`caches`** 目录（若安装目录只读则自动回退 `~/.mkvtool/caches`）

### 2. 多目录共存与单目录增量缓存
- 每个被缓存的字体目录会按规范化路径哈希生成一个独立的 `<MD5>.cache` JSON 索引文件（仅存路径与元数据，不复制字体本体），不会因为 `M:\fonts` 和 `M:\fonts\` 末尾斜杠差异生成重复缓存。
- 对不同目录分别执行 `cache`（不加 `-c`）可多目录共存，运行时加载全部 `*.cache`。
- 对同一目录（尤其是 NAS 网络挂载盘如 `M:\fonts`）重复执行 `cache` 时，自动对比每个字体的 `size` 和 `mtime`：未变动字体直接复用旧缓存不读盘，仅解析新增/改动文件并自动清理已删字体。

### 3. 字体匹配与版本优先策略（策略 1）
当同一字体名在多个位置或目录中存在多个版本时，按以下顺序选择：
1. **搜索源优先级**：本次任务指定的 `-f` / `Extra fonts folder`（或字幕同级 `fonts/`）> 全局字体缓存。
2. **格式与版本排序**：
   - 先按格式分组：**`.ttf` / `.ttc` 优先于 `.otf`**（TrueType 轮廓在子集化稳定性以及老播放器/电视端/VSFilter 渲染兼容性上显著优于 CFF `.otf`）；
   - 同格式组内按 **SFNT 内部版本号（`NameIDVersion`）降序** → **文件修改时间（`mtime`）降序** 选用最新字体。
3. **缺字兜底**：默认开启缺字严格检查时，如果排在前面的旧版 `.ttf` 缺少字幕用到的某个生僻字，会自动跳过并继续尝试后面的候选字体（包括不缺字的高版本 `.otf`）。

---

## 注意事项与常见问题排查

> **⚠️ 特殊字符警告**
> 尽量避免在轨道标题、字幕文件名或字体文件名中使用 `/`、`\`、`"`、`'`、`!`、`#`（除轨道默认标记开头外）等特殊字符，以免引起路径分割异常或传递给 `mkvmerge` 时解析失败。

* **环境变量 `MKVTOOL_NO_UPDATE_CHECK=1`**：设置后 CLI 启动时不再联网检查最新版本。
* **NAS 挂载盘字体找不到**：缓存文件中记录的是字体绝对路径（如 `M:\fonts\xxx.ttf`），执行子集化时请确保网络磁盘已连接挂载；若文件不可达会自动跳过并继续匹配其他候选字体。
* **如何快速定位是哪个 `.ass` 文件缺字/缺字体？**
  直接对字幕目录运行 `mkvtool list -f ./f ./s`，输出中会直接标出 `Subtitle "xxx.ass" missing char(s): "..."` 或 `Missing the font: "..." (used by: "xxx.ass")`。

---

## 源码编译与自动发版

### GitHub Actions 全平台自动发版（推荐）
推送 `v*` 标签（如 `git tag v0.1.1 && git push origin v0.1.1`），或手动触发 `Release` 工作流，即可自动编译并发布：
- **6 平台 CLI**：`windows/linux/osx` × `amd64/arm64` 及合集 `mkvtool-next.zip`（Windows CLI 自动嵌入图标与版本信息）
- **Windows GUI 完整包**：`mkvtool-win64.zip`（含带图标的 `mkvtool.exe` + Zig 静态链接自包含 `mkvlib.so` + Avalonia 依赖库）

### 使用 Docker 本地交叉编译核心（CLI + Windows `mkvlib.so`）
```bash
mkdir -p dist
docker run --rm \
  -v "$(pwd):/src" \
  -v "$(pwd)/dist:/dist" \
  --entrypoint /src/builder-docker/script/build.sh \
  ac79b0c6/mkvtool-builder:next
```

### Windows 本地编译 GUI（需 .NET 8 SDK）
将 `mkvlib.so` 放入 `mkvtool-gui/` 后执行：
```powershell
dotnet publish mkvtool-gui/mkvtool.csproj -c Release -r win-x64 --self-contained true /p:PublishSingleFile=true /p:AssemblyName=mkvtool /p:DebugType=none -o build
```

---

## 开源协议与致谢

- 原始项目：[MkvAutoSubset/MkvAutoSubset](https://github.com/MkvAutoSubset/MkvAutoSubset)（上游问题讨论：[ACGRip 论坛](https://bbs.acgrip.com/thread-9070-1-1.html)）
- 本项目基于原项目 **GNU GPL v3.0** 协议继续开源，详见 [LICENSE](LICENSE)。
