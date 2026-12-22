## mkvtool info

[English](../docs/mkvtool_info.md) | **简体中文**

读取 `.ttf`、`.otf` 或 `.ttc` 字体文件，显示其中每个字体面（face）的索引编号、族名/全名/PostScript 名、字重样式（`Subfamily`）以及内部 SFNT 版本号（`NameIDVersion`，ID=5）。

### 用法

```text
mkvtool info <字体文件> [flags]
```

简写别名：`info`、`i`

### 选项

```text
  -h, --help   查看 info 帮助。
```

*（同时继承全部[全局选项](mkvtool.md#全局选项所有子命令通用)。）*

### 示例

```powershell
mkvtool info "M:\fonts\SourceHanSansSC-Regular.ttf"
mkvtool i "C:\Windows\Fonts\msyh.ttc"
```

### 相关命令

* [mkvtool](mkvtool.md) - 命令行总览
* [mkvtool cache](mkvtool_cache.md) - 缓存字体元数据与版本号
