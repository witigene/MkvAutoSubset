## mkvtool subset

[English](../docs/mkvtool_subset.md) | **简体中文**

对一个或多个 `.ass` 字幕文件（或整个字幕目录）执行字体子集化、自动改写字幕中的字体引用，并可选生成内封或烧录字幕的测试视频。

### 用法

```text
mkvtool subset <ASS文件...|ASS目录> [flags]
```

简写别名：`subset`、`s`

### 选项

```text
  -f, --font-dir string        指定额外字体目录（优先于全局缓存搜索；默认检查字幕同级 "fonts/" 目录）。
  -o, --output-dir string      指定输出目录（默认输出到字幕所在目录）。
  -n, --no-create-sub-dir      直接输出到目标目录，不自动创建 "subsetted" 子目录。
  -v, --test-video string      用于生成测试视频的源视频路径（填入 "-" 表示生成纯黑空白视频；需 FFmpeg）。
  -b, --video-burn-subtitle    将字幕硬压（烧录）进测试视频（需 FFmpeg）。
  -e, --video-encoder string   生成测试视频时使用的 FFmpeg 视频编码器。(默认 "libx264")
  -h, --help                   查看 subset 帮助。
```

*（同时继承全部[全局选项](mkvtool.md#全局选项所有子命令通用)，如 `--enable-pgs-output`、`--enable-ass-pgs-coexist`、`--resolution`、`--framerate`、`--no-font-rename`、`--no-font-check`、`--no-font-check-strict`。）*

### 示例

```powershell
# 对单个 ASS 字幕子集化（输出到 ./subsetted/）
mkvtool subset test.ass

# 对多个 ASS 字幕联合子集化（共享子集化字体名，避免冲突）
mkvtool subset ep01_sc.ass ep01_tc.ass -f ./fonts

# 对整个字幕目录子集化并直接输出到 ./out（不创建 subsetted 子目录）
mkvtool subset ./subs -f ./fonts -o ./out -n

# 将 ASS 转换为 1080p 23.976fps 的 PGS 图形字幕
mkvtool subset test.ass --enable-pgs-output --resolution 1080p --framerate 23.976

# 生成纯黑底烧录测试视频，快速预览子集化渲染效果
mkvtool subset test.ass -v "-" -b
```

### 相关命令

* [mkvtool](mkvtool.md) - 命令行总览
* [mkvtool list](mkvtool_list.md) - 子集化前先批量检查字体是否齐全
