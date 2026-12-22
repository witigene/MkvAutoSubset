## mkvtool version

[English](../docs/mkvtool_version.md) | **简体中文**

显示 `mkvtool` 版本号、运行平台/架构、底层 `mkvlib` 版本以及上游基准版本（`MkvAutoSubset v5.6.4`）。

### 用法

```text
mkvtool version [flags]
```

简写别名：`version`、`v`

### 选项

```text
  -h, --help   查看 version 帮助。
```

*（同时继承全部[全局选项](mkvtool.md#全局选项所有子命令通用)。）*

### 示例

```powershell
mkvtool version
# MKV Tool v0.1.1 windows/amd64 (powered by mkvlib 3.1.4+v0.1.1, based on MkvAutoSubset v5.6.4)
```

> 提示：设置环境变量 `MKVTOOL_NO_UPDATE_CHECK=1` 可关闭启动时的后台版本更新检查。

### 相关命令

* [mkvtool](mkvtool.md) - 命令行总览
* [mkvtool doctor](mkvtool_doctor.md) - 完整环境与依赖诊断
