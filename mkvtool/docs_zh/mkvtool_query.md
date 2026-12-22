## mkvtool query

[English](../docs/mkvtool_query.md) | **简体中文**

检测单个 MKV 文件或整个目录下的所有 MKV 文件，判断是否已经做过字体子集化。

### 用法

```text
mkvtool query <MKV文件|MKV目录> [输出列表文件] [flags]
```

简写别名：`query`、`q`

- 传入**单个 MKV 文件**：直接输出 `Need font subset: true/false`。
- 传入**目录**：递归检查所有 `.mkv` 文件，将尚未子集化的文件路径列表写入 `[输出列表文件]`（默认 `result.txt`）。

### 选项

```text
  -h, --help   查看 query 帮助。
```

*（同时继承全部[全局选项](mkvtool.md#全局选项所有子命令通用)。）*

### 示例

```powershell
# 检查单个 MKV
mkvtool query episode01.mkv

# 检查整个番剧库并输出待处理列表到 todo.txt
mkvtool query ./bangumi todo.txt
```

### 相关命令

* [mkvtool](mkvtool.md) - 命令行总览
* [mkvtool dump](mkvtool_dump.md) - 提取并子集化 MKV 文件
