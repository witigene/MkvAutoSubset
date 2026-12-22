## mkvtool dump

[English](../docs/mkvtool_dump.md) | **简体中文**

从单个 MKV 文件或整个目录的 MKV 文件中提取字幕和字体附件，支持自动子集化，并原样保留 BCP 47 轨道语言或按需指定导出语言。

### 用法

```text
mkvtool dump <MKV文件|MKV目录> [输出目录] [flags]
```

简写别名：`dump`、`d`

`[输出目录]` 默认为 `data`。

### 选项

```text
  -l, --subtitle-language string   指定导出字幕语言（留空 = 原样保留原 MKV 的 language_ietf/language；支持单一值如 "zh-Hans" 或按轨指定如 "1:zh-Hans,2:zh-Hant"）。
  -n, --no-subset                  仅提取字幕与字体，不做字体子集化。
  -h, --help                       查看 dump 帮助。
```

*（同时继承全部[全局选项](mkvtool.md#全局选项所有子命令通用)。）*

### 轨道语言保留与覆盖规则

- **默认（不填 `-l`）**：优先读取 `mkvmerge -J` 的 `language_ietf`（原样保留 `zh-Hans`、`zh-Hant`、`zh-CN`、`en-US`、`ja` 等）；仅当原 MKV 没有 `language_ietf` 字段时回退旧字段 `language`（如 `chi`、`eng`）。
- **统一覆盖**（如 `-l zh-Hans`）：所有提取出的字幕文件统一使用 `zh-Hans`。
- **按轨号指定**（如 `-l "1:zh-Hans,2:zh-Hant"`）：仅覆盖指定轨道 ID 的语言，未列出的字幕轨道保持原始语言不变。

### 输出结构说明

提取出的字幕按 `[#]<轨道ID>_<语言>_<轨道标题>.<后缀>` 命名：
- 开头带 `#` 表示原轨道带有 `default_track` 默认标记。
- `SubStationAlpha` 字幕保存为 `.ass`，其他格式保存为 `.sub`。
- 字体附件提取至 `<输出目录>/fonts/`；开启子集化时结果写入 `<输出目录>/subsetted/`。

### 示例

```powershell
# 提取单个 MKV 并子集化（原样保留 zh-Hans / zh-Hant 等语言标签）
mkvtool dump episode01.mkv ./out

# 批量提取目录，仅提取不做子集化
mkvtool dump ./bangumi ./data -n

# 强制将所有提取出的字幕语言设为 zh-Hans
mkvtool dump episode01.mkv ./out -n -l zh-Hans

# 分别指定 1 轨和 2 轨语言，其余轨道保持原样
mkvtool dump episode01.mkv ./out -l "1:zh-Hans,2:zh-Hant"
```

### 相关命令

* [mkvtool](mkvtool.md) - 命令行总览
* [mkvtool make](mkvtool_make.md) - 将提取处理好的数据回封进 MKV
