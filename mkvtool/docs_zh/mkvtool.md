## mkvtool

[English](../docs/mkvtool.md) | **简体中文** | [返回首页 README](../../README.md)

MKV Tool 命令行参考手册 —— ASS 字幕字体子集化、ASS 转 PGS、MKV 批量提取与封装工具（`v0.1.1`，基于上游 `MkvAutoSubset v5.6.4` 改进）。

### 基本用法

```text
mkvtool <子命令> [参数]
```

### 全局选项（所有子命令通用）

```text
      --enable-ass-pgs-coexist   启用 PGS 与 ASS 字幕共存输出模式。
      --enable-pgs-output        启用 ASS 转 PGS 图形字幕输出模式。
      --font-cache-dir string    指定字体缓存目录（优先级高于 MKVTOOL_CACHE_DIR 与 config.json；默认同级 "<exe_dir>/caches"，只读目录回退 "~/.mkvtool/caches"）。
      --framerate string         设置 PGS 或测试空白视频帧率（如 23.976、24、25、30、59.94、60 或分数 15/1）。(默认 "23.976")
  -h, --help                     查看当前命令帮助。
      --log string               将终端日志同时输出到指定日志文件（留空仅输出到终端）。
      --no-font-check            关闭字体缺字检查模式。
      --no-font-check-strict     关闭严格检查模式（遇到缺字或混用字体名时仅警告而不中止）。
      --no-font-rename           关闭子集化后的 8 位随机字体改名。
      --resolution string        设置 PGS 或测试空白视频分辨率（如 720p、1080p、2k、4k 或 720*480）。(默认 "1920*1080")
```

### 环境变量与共享配置

- `MKVTOOL_CACHE_DIR`：指定全局字体缓存目录（优先级仅次于 `--font-cache-dir`，高于 `config.json` 与默认同级 `caches`）。
- `MKVTOOL_NO_UPDATE_CHECK=1`：关闭启动时的后台 GitHub 版本检查。
- `config.json`（与可执行文件同级，与 Windows GUI 共享）：保存 `cacheDir` 与 `cacheWorkers`。

### 字幕文件名规范（`#a_b_c.d`）

适用于 `dump`、`make`、`create`：
- `#`（可选开头）：代表该字幕轨为**默认轨道**。
- `a`：`dump`/`make` 中为轨道编号；`create` 中**必须与视频文件主名完全一致**（不含后缀）。
- `b`：字幕语言代码，同时支持旧 ISO 639-2（`chi`、`jpn`、`eng`）与现代 **BCP 47 / IETF** 标签（推荐 `zh-Hans`、`zh-Hant`、`zh-CN`、`en-US`、`ja`）。
- `c`（可选）：字幕轨道标题（允许含下划线 `_`）。
- `d`：字幕后缀（`.ass`、`.srt`、`.sup`、`.sub` 等）。

> **警告**：请勿在轨道标题、字幕文件名或字体文件名中使用 `/`、`\`、`"`、`'`、`!` 或非开头的 `#` 等特殊字符，以免引起路径分割异常或 `mkvmerge` 解析错误。

### 子命令列表

* [mkvtool cache](mkvtool_cache.md) - 创建或增量更新字体缓存
* [mkvtool create](mkvtool_create.md) - 按目录结构（`v/s/f/o`）一站式批量封装 MKV
* [mkvtool doctor](mkvtool_doctor.md) - 检查外部依赖、缓存路径及 Windows 一键配置 `PATH`
* [mkvtool dump](mkvtool_dump.md) - 从 MKV 提取字幕与字体（原样保留 BCP 47 语言或手动指定）
* [mkvtool info](mkvtool_info.md) - 查看字体内部名称、字重及版本号
* [mkvtool list](mkvtool_list.md) - 批量检查所需/缺失字体并精确定位问题 `.ass` 文件
* [mkvtool make](mkvtool_make.md) - 将提取/子集化后的字幕与字体回封进 MKV
* [mkvtool query](mkvtool_query.md) - 检测 MKV 文件或目录是否已做过字体子集化
* [mkvtool subset](mkvtool_subset.md) - 对 ASS 字幕做字体子集化并可选生成测试视频
* [mkvtool version](mkvtool_version.md) - 查看程序与底层 `mkvlib` 版本
* [mkvtool completion](mkvtool_completion.md) - 生成终端自动补全脚本
