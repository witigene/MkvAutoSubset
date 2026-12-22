## mkvtool cache

[English](../docs/mkvtool_cache.md) | **简体中文**

为指定字体目录创建或增量更新字体缓存（自动递归扫描全部子目录中的 `.ttf`、`.otf`、`.ttc` 字体）。

### 用法

```text
mkvtool cache <字体目录> [flags]
```

### 选项

```text
  -c, --clean-old-cache   重建前清空缓存目录下的全部旧缓存文件。
  -w, --workers int       扫描字体时的并发工作线程数（1–64）。(默认 12)
  -h, --help              查看 cache 帮助。
```

*（同时继承全部[全局选项](mkvtool.md#全局选项所有子命令通用)。）*

### 机制说明

- **单目录增量缓存**：每个字体条目记录文件大小 `size`、修改时间 `mtime` 及 SFNT 内部版本号 `NameIDVersion`。再次对同一目录（如 NAS 挂载盘 `M:\fonts`）执行 `cache`（不加 `-c`）时，未变动字体直接复用旧缓存不读盘，只解析新增/改动文件并自动移除已删字体。
- **多目录共存与路径规范化**：每个目录生成独立的 `<MD5(规范化路径)>.cache` 索引文件；`M:\fonts` 与 `M:\fonts\` 会被规范化为同一键，避免重复缓存。
- **版本号优先匹配（策略 1）**：匹配同名字体时，先按 **`.ttf`/`.ttc` 优先于 `.otf`** 分组（兼顾子集化稳定性与播放器兼容性），同组内按 **版本号降序 → 修改时间降序** 选用最新版；严格模式下旧 `.ttf` 若缺字，会自动回退至不缺字的后续候选（含新版 `.otf`）。
- **GUI 与 CLI 共享**：两者默认共用 `<exe_dir>/caches`（或 `MKVTOOL_CACHE_DIR` / `config.json`）。

### 示例

```powershell
# 首次扫描 NAS 字体库（递归包含全部子目录）
mkvtool cache "M:\fonts"

# 增量更新缓存并指定 16 并发
mkvtool cache "M:\fonts" -w 16

# 追加缓存第二个字体目录（不加 -c 会与已有缓存共存）
mkvtool cache "D:\ExtraFonts"

# 清空全部旧缓存并重新全量扫描
mkvtool cache "M:\fonts" -c

# 临时指定其他缓存目录
mkvtool cache "M:\fonts" --font-cache-dir "D:\mkvtool-caches"
```

### 相关命令

* [mkvtool](mkvtool.md) - 命令行总览
* [mkvtool doctor](mkvtool_doctor.md) - 查看当前生效的缓存目录与配置来源
