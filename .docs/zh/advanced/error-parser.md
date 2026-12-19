# 编译器错误解析器

在 `craft build`、`craft run` 或 `craft dev` 执行期间，如果 `go build` 失败，Craft 会将编译器的诊断输出解析为结构化的文件/行号条目，并附带针对性的修复提示。

---

## 格式化输出

原始编译器错误行（支持 Unix 路径、含空格路径以及 Windows 盘符路径，例如 `C:\project\main.go:12:4: ...`）会被格式化为：

```text
✖ Build Failed [linux/amd64]
  ↳ cmd/server/main.go:42
    undefined: fiber.New
    Hint: Check for typos or a missing import.
```

### 内置修复提示

| 编译器诊断模式 | 显示的提示 |
| :--- | :--- |
| `missing go.sum entry` / `no required module` | `Run 'craft tidy' or 'craft sync' to resolve missing modules.` |
| `undefined:` | `Check for typos or a missing import.` |
| `syntax error:` | `Check for missing commas, brackets, or typos around line <N>.` |

如果编译器输出不匹配文件/行号模式（例如链接器错误或包循环依赖错误），Craft 会将每条非注释错误行原样输出。

---

## 原始编译器输出（`--verbose`）

向任意命令传入 `--verbose` 即可绕过错误解析器，直接打印原始的 Go 编译器输出：

```bash
craft build --verbose
craft dev --verbose
```
