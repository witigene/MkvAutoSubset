## mkvtool list

[English](../docs/mkvtool_list.md) | **简体中文**

扫描单个 `.ass` 字幕或整个目录的所有 `.ass` 字幕，列出所需字体、检测缺失字体与缺字（精确输出对应的 `.ass` 文件名），并可选把匹配到的字体从缓存复制到指定目录。

### 用法

```text
mkvtool list <ASS文件|ASS目录> [复制字体输出目录] [flags]
```

简写别名：`list`、`l`

### 选项

```text
  -f, --font-dir string   指定额外字体目录（优先于全局字体缓存搜索）。
  -h, --help              查看 list 帮助。
```

*（同时继承全部[全局选项](mkvtool.md#全局选项所有子命令通用)。）*

### 精确到具体 `.ass` 文件的问题输出

对整个字幕目录一次运行 `mkvtool l -f ./f ./s` 时，正常的字幕保持静默，仅对出问题的字幕精确定位：

```text
{C01}Font [思源黑体] -> "M:\fonts\SHSans-Regular.ttf"[0] missing char(s): "䶮"
  -> Subtitle "EP03_zh-Hans.ass" missing char(s): "䶮"
Missing the font: "某缺失字体^Regular" (used by: "EP05_zh-Hans.ass", "EP08_zh-Hans.ass").
```

### 示例

```powershell
# 一次性排查 ./s 下所有 .ass 字幕（结合 ./f 目录与全局缓存）
mkvtool list -f ./f ./s

# 非严格模式检查（遇到缺字时仅警告并继续汇总）
mkvtool l -f ./f ./s --no-font-check-strict

# 检查并把匹配到的字体复制到 ./collected_fonts
mkvtool list ./s ./collected_fonts
```

### 相关命令

* [mkvtool](mkvtool.md) - 命令行总览
* [mkvtool subset](mkvtool_subset.md) - 执行 ASS 字体子集化
* [mkvtool cache](mkvtool_cache.md) - 建立或更新字体缓存
