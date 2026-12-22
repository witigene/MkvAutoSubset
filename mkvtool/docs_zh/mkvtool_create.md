## mkvtool create

[English](../docs/mkvtool_create.md) | **简体中文**

按规定目录结构读取视频、字幕与额外字体，自动对 ASS 字幕做字体子集化并批量封装为 MKV（或 MKS）。

### 用法

```text
mkvtool create <工作目录> [flags]
```

简写别名：`create`、`c`

### 选项

```text
  -c, --clean                      清空原视频中原有的字幕轨与字体附件（默认：追加）。
  -n, --disable-overwrite          目标输出文件已存在时跳过，不覆盖。
  -m, --enable-mks-output          仅输出独立的 .mks 字幕容器文件，不封装视频。
  -f, --font-sub-dir string        字体子目录名。(默认 "f")
  -o, --output-sub-dir string      输出子目录名。(默认 "o")
  -s, --subtitle-sub-dir string    字幕子目录名。(默认 "s")
  -v, --video-sub-dir string       视频子目录名。(默认 "v")
  -l, --subtitle-language string   字幕文件名未指定语言时的默认语言。(默认 "chi")
  -t, --subtitle-title string      字幕文件名未指定标题时的默认轨道标题。
  -h, --help                       查看 create 帮助。
```

*（同时继承全部[全局选项](mkvtool.md#全局选项所有子命令通用)。）*

### 目录结构与字幕命名示例

```text
work/
├── v/                                   # 原视频（支持 .mkv / .mp4 / .avi 等）
│   ├── EP01.mp4
│   └── EP02.mkv
├── s/                                   # 字幕文件：[#]<视频主名>_<语言>_<标题>.<后缀>
│   ├── #EP01_zh-Hans_简体中文.ass         # 默认轨，BCP 47 zh-Hans，标题 "简体中文"
│   ├── EP01_zh-Hant_繁體中文.ass          # 非默认轨，BCP 47 zh-Hant，标题 "繁體中文"
│   ├── EP01_ja_日本語.sup                 # PGS 字幕，日语
│   ├── EP01_en-US_English.srt            # SRT 字幕，美式英语
│   └── EP02_zh-Hans_简日_双语.ass         # 标题中允许包含下划线 _
├── f/                                   # 额外字体目录（优先于全局缓存，可留空）
│   └── SpecialFont.ttf
└── o/                                   # 成品输出目录（自动创建）
```

### 示例

```powershell
# 批量封装（默认保留原视频自带字幕与字体，追加新轨）
mkvtool create ./work

# 清空原视频旧字幕与字体后再封装
mkvtool create ./work -c

# 仅输出独立的 .mks 外挂字幕封装包
mkvtool create ./work -m

# 清空旧轨并跳过已存在的成品文件
mkvtool create ./work -c -n
```

### 注意事项

- 请避免在轨道标题、字幕文件名中使用 `/`、`\`、`"`、`'`、`!` 或非开头的 `#`。
- `s/` 下字幕的 `<视频主名>` 必须与 `v/` 中视频文件去掉扩展名后的名称完全一致。

### 相关命令

* [mkvtool](mkvtool.md) - 命令行总览
* [mkvtool list](mkvtool_list.md) - 封装前一键检查 `s/` 目录所有 ASS 字幕字体是否齐备
