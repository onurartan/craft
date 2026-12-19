# 静态资源压缩

Craft 内置了 `tdewolff/minify/v2`，可在 `craft build` 和 `craft run` 期间自动压缩 Web 静态资源，无需安装 Node.js 或外部打包工具。

---

## 配置

在 `.craft.yaml` 中启用压缩：

```yaml
minify:
  enabled: true
  dirs: ["public", "web/templates"]
  extensions: [".html", ".css", ".js", ".json", ".svg"]
```

按扩展名支持的 MIME 类型：
- `.css`（`text/css`）
- `.html`、`.htm`、`.tpl`（`text/html`）
- `.js`（`application/javascript`）
- `.json`（`application/json`）
- `.svg`（`image/svg+xml`）

---

## 工作原理

在正式编译开始前，针对每个配置的目录（例如 `public`）：
1. Craft 规范化路径并创建同级镜像目录 `<dir>_min`（例如 `public_min`）。
2. 使用 `filepath.WalkDir` 递归遍历 `dir`。
3. 压缩扩展名匹配 `minify.extensions` 的文件，并统计已压缩文件总数与节省的字节数。
4. 对于不匹配扩展名的静态资源（图片、字体、二进制文件），使用流式 `io.Copy` 原样复制，避免大文件导致内存占用飙升。如果单个文件压缩失败，Craft 会记录错误日志并回退为复制原始文件。

---

## 在 Go 中嵌入压缩后的资源

将 `//go:embed` 指向生成的 `_min` 目录即可：

```go
//go:embed public_min/*
var assets embed.FS
```

> [!TIP]
> 如果你在每次本地构建和 CI 发布时都重新生成压缩资源，建议将 `*_min/` 添加到 `.gitignore`。
