## mkvtool make

[English](../docs/mkvtool_make.md) | **简体中文**

将 `dump` 提取并子集化好的字幕与字体重新回封进原视频目录，替换原 MKV 内的字幕与字体附件。

### 用法

```text
mkvtool make <视频目录> [数据目录] [输出目录] [flags]
```

简写别名：`make`、`m`

默认值：`[数据目录]` = `data`，`[输出目录]` = `dist`。

### 选项

```text
  -n, --disable-overwrite          目标输出文件已存在时跳过，不覆盖。
  -m, --enable-mks-output          仅输出独立的 .mks 字幕容器文件。
  -l, --subtitle-language string   字幕文件名未指定语言时的默认语言。(默认 "chi")
  -t, --subtitle-title string      字幕文件名未指定标题时的默认轨道标题。
  -h, --help                       查看 make 帮助。
```

*（同时继承全部[全局选项](mkvtool.md#全局选项所有子命令通用)。）*

### 目录对应结构

`data` 目录与 `video-dir` 的相对层级一一对应（直接由 `mkvtool dump` 自动生成）：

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

> **实用技巧**：将 `[数据目录]` 指向一个**空文件夹**，即可批量清除 `<视频目录>` 中所有 MKV 原带的字幕和字体附件，输出干净的视频+音频 MKV。

### 示例

```powershell
# 标准 dump + make 工作流
mkvtool dump ./bangumi ./data
mkvtool make ./bangumi ./data ./dist

# 输出独立的 .mks 外挂字幕封装包
mkvtool make ./bangumi ./data ./dist -m

# 使用空目录批量清理原 MKV 的字幕和字体
mkdir empty_data
mkvtool make ./bangumi ./empty_data ./clean_out
```

### 相关命令

* [mkvtool](mkvtool.md) - 命令行总览
* [mkvtool dump](mkvtool_dump.md) - 从 MKV 提取字幕与字体
