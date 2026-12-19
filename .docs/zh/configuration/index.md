# 配置指南（`.craft.yaml`）

`.craft.yaml` 是 Craft 项目的唯一配置文件。每个字段都配有合理的默认值，你只需声明与项目默认需求不同的配置项。

---

## 完整 Schema 示例

```yaml
# Metadata & Layout
name: "my-api"
toolchain: "go1.25.0"
version: "file:.version"
version_pkg: "main.Version"
entry_point: "./cmd/api"
output_dir: "bin"

# Target Platforms
build_all: false
exact_name: true
platforms:
  - "current"

# Build Flags & Optimization
auto_install: true
strip_debug: true
trimpath: true
cgo_enabled: false
race: false
tags: ["prod"]
build_flags:
  - "-buildvcs=false"

# Build Profiles (craft build -P <name>)
profiles:
  release:
    output_dir: "dist/release"
    build_all: true
    exact_name: false
    tags: ["release"]
    build_flags:
      - "-buildvcs=false"

# Hot-Reload Watcher (craft dev)
dev:
  watch:
    delay_ms: 500
    include_exts: ["go", "html", "tpl", "env", "yaml"]
    exclude_dirs: ["bin", "tmp", "vendor", "node_modules", ".git", "testdata"]
    exclude_files: [".craft.yaml", ".version"]

# Asset Minification
minify:
  enabled: false
  extensions: [".html", ".css", ".js", ".json", ".svg"]
  dirs: ["public"]

# Lifecycle Hooks
scripts:
  pre_build:
    - "craft gen"
  post_build:
    - "echo 'Build complete for {APP_NAME}'"
  pre_run:
    - "echo 'Starting {APP_NAME}...'"

# Task Runner (craft task <name> / craft t <name>)
commands:
  envs:
    DB_HOST: "localhost:5432"
  lint: "golangci-lint run ./..."
  migrate:
    db: "{APP_BIN_PATH:NOBUILD} migrate --host {DB_HOST} {ARGS}"
  ci:
    - "$lint"
    - "craft check"
```

---

## 字段参考

### 1. 元数据、工具链与路径

| 字段 | 类型 | 默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `name` | `string` | `"craft-app"` | 输出二进制文件的基础名称。构建时必需。 |
| `toolchain` | `string` | `""` | 带显式补丁号的锁定 Go 版本（例如 `go1.25.0` 或 `1.25.0`）。留空则使用系统 Go。 |
| `entry_point` | `string` | `"."` | Main 包路径（`"."` 或 `"./cmd/api"`）。不带 `./` 前缀的相对目录会自动规范化。 |
| `output_dir` | `string` | `"bin"` | 编译产物的目标输出目录。 |
| `auto_install` | `bool` | `true` | 构建因缺少模块或 `go.sum` 条目失败时，自动执行一次 `go mod tidy` 并重试。 |

---

### 2. 版本管理与 LDFLAGS 注入

| 字段 | 类型 | 默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `version` | `string` | `"1.0.0"` | 静态字符串、`file:<path>`、`file:<path>\|<key.path>` 或 `in_go:<pkg>.<Var>`。 |
| `version_pkg` | `string` | `""` | 用于 `-ldflags -X` 注入的 Go 符号路径（如 `main.Version`）。同时会自动注入 `<version_pkg>_Date`。 |

**支持的 `version` 提取器：**
- **静态字符串**：`"1.0.0"`
- **纯文本文件**：`"file:.version"`（读取文件内容并去除首尾空白）
- **JSON / YAML 键值**：`"file:package.json|version"` 或 `"file:meta.yaml|app.release.version"`
- **Go AST 解析**：`"in_go:./pkg/version.AppVersion"`（无需编译，直接解析读取 `const` 或 `var` 字符串字面量）

---

### 3. 目标平台

| 字段 | 类型 | 默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `build_all` | `bool` | `false` | 并发交叉编译 `linux/amd64`、`linux/arm64`、`windows/amd64`、`darwin/amd64` 和 `darwin/arm64`。 |
| `platforms` | `[]string` | `["current"]` | 显式指定的 `os/arch` 目标列表（`"current"` 解析为宿主机 `GOOS/GOARCH`）。当 `build_all: true` 时被忽略。 |
| `exact_name` | `bool` | `false` | 即使在多目标构建中也省略 `-<os>-<arch>` 后缀（Windows 平台仍会追加 `.exe`）。 |

---

### 4. 编译器标志与优化

| 字段 | 类型 | 默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `strip_debug` | `bool` | `true` | 向 `-ldflags` 追加 `-s -w`，剥离符号表和 DWARF 调试信息。 |
| `trimpath` | `bool` | `true` | 传递 `-trimpath`，从二进制文件中移除宿主机文件系统路径。 |
| `cgo_enabled` | `bool` | `false` | 为 `true` 时设置 `CGO_ENABLED=1`，为 `false` 时设为 `0`。启用 `-race`、`-msan` 或 `-asan` 时会自动强制为 `1`。 |
| `race` | `bool` | `false` | 传递 `-race`（自动启用 CGO）。 |
| `tags` | `[]string` | `[]` | 合并至 `-tags` 的 Go 构建标签。 |
| `build_flags` | `[]string` | `[]` | 额外的原生 `go build` 标志（例如 `["-buildvcs=false", "-gcflags=-N -l"]`），与 Craft 默认选项干净合并。 |

---

### 5. 构建 Profile（`profiles`）

通过 `craft build -P <name>` 或 `craft run -P <name>` 选中时，Profile 会覆盖基础配置字段。

| Profile 字段 | 类型 | 行为 |
| :--- | :--- | :--- |
| `name` | `string` | 非空时覆盖二进制名称。 |
| `output_dir` | `string` | 非空时覆盖输出目录。 |
| `build_all` | `bool` | 为 `true` 时启用全平台矩阵构建。 |
| `platforms` | `[]string` | 非空时覆盖 `platforms`。 |
| `exact_name` | `bool` | 为 `true` 时启用 `exact_name`。 |
| `tags` | `[]string` | 将 Profile 的标签追加到基础 `tags`。 |
| `build_flags` | `[]string` | 将 Profile 的标志追加到基础 `build_flags`。 |

---

### 6. 开发监听器（`dev.watch`）

| 字段 | 类型 | 默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `delay_ms` | `int` | `500` | 文件变更后触发重建前的防抖等待窗口（毫秒）。 |
| `include_exts` | `[]string` | `["go","html","tpl","env","yaml"]` | 触发重建的文件扩展名（前导点号可选）。 |
| `exclude_dirs` | `[]string` | `["bin","tmp","vendor","node_modules",".git","assets","testdata"]` | 监听器跳过的目录名或相对路径。 |
| `exclude_files` | `[]string` | `[".craft.yaml"]` | 监听器忽略的文件名或文件名后缀。 |

---

### 7. 静态资源压缩器（`minify`）

| 字段 | 类型 | 默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `enabled` | `bool` | `false` | 在编译前启用静态资源压缩。 |
| `dirs` | `[]string` | `[]` | 需要镜像压缩到 `<dir>_min` 的源目录列表。 |
| `extensions` | `[]string` | `[".html",".css",".js",".json",".svg"]` | 需要压缩的文件类型；`dirs` 中的其余文件通过 `io.Copy` 原样流式复制。 |

---

### 8. 生命周期钩子（`scripts`）与自定义任务（`commands`）

- **`scripts`**：支持 `pre_build`、`post_build`、`pre_run` 和 `post_run`。每个钩子均接受任意合法任务格式（字符串、步骤数组、OS 映射、`$` 引用）。
- **`commands`**：通过 `craft task <name>` / `craft t <name>` 执行的用户自定义任务（支持通过 `craft task -g <project> <name>` 全局调用）。完整语法、宏和全局任务说明请参阅[任务运行器指南](#core-features/task-runner)。

---

## 相关指南

- [CLI 参考](#cli-reference) — 标志覆盖与命令用法。
- [任务运行器指南](#core-features/task-runner) — 任务、宏、钩子与 `craft global`。
- [工具链隔离](#core-features/toolchain) — 锁定与校验 Go 版本。
