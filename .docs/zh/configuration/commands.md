---
deprecated: true
---

> [!WARNING]
> **已弃用文档**
> 本文档的内容已大幅扩充并迁移至统一指南。
> 请参阅[任务运行器指南](#core-features/task-runner)以获取最新、最完整的信息。

# 命令与任务运行器配置

`.craft.yaml` 中的 `commands` 配置块是 Craft 最强大的功能之一。它本质上是一个内置的跨平台任务运行器（类似于 `Make`、`npm scripts` 或 `Just`），并与构建生命周期深度集成。

它支持顺序数组、按操作系统区分的目标命令，以及动态命令引用。

---

## 1. 多命令顺序执行

你可以在 `commands` 块中通过提供命令列表（数组）来定义任意序列的 Shell 脚本，它们将按顺序依次执行。

```yaml
commands:
  lint:
    - "echo 'Running golangci-lint...'"
    - "golangci-lint run ./..."
```

**用法：**

```bash
$ craft task lint
```

> [!TIP]
> 如果序列中任意一步执行失败（返回非零退出码），任务运行器会立即中止后续步骤。

---

## 2. 按操作系统区分命令

在 Windows 和类 UNIX 系统上，常用命令往往有所差异。Craft 原生支持在任务中使用按操作系统区分的映射对象。

当 Craft 遇到对象而非数组时，会根据当前操作系统（`windows`、`linux`、`macos` 或 `default`）自动解析对应的命令。

```yaml
commands:
  open-api:
    windows: "swag.exe init --parseDependency --parseInternal"
    macos: "swag init --parseDependency --parseInternal"
    linux: "swag init --parseDependency --parseInternal"
    default: "swag init"

  clean:
    windows: "del /Q /S bin\\*"
    default: "rm -rf bin/*"
```

---

## 3. 命令引用与组合

通过将细粒度命令组合成更大的任务，你可以大幅减少 `.craft.yaml` 中的重复配置。只要在命令字符串前加上 `$` 前缀，Craft 就会动态解析并调用被引用的命令块。

```yaml
commands:
  # Atomic commands
  lint: "golangci-lint run ./..."
  test: "go test -v ./..."
  build-ui: "npm run build"

  # Composite command using the '$' operator
  ci-pipeline:
    - "$lint"
    - "$test"
    - "$build-ui"
    - "echo 'CI pipeline completed successfully!'"
```

这与依次调用 `craft task lint`、`craft task test` 等效果一致，同时保持配置文件遵循 DRY（Don't Repeat Yourself）原则。

---

## 4. 构建生命周期钩子（Pre 与 Post Build）

Craft 允许通过 `.craft.yaml` 中专用的 `scripts` 块直接挂钩到构建流水线。支持的生命周期钩子包括 `pre_build`、`post_build`、`pre_run` 和 `post_run`。这些钩子原生支持 `commands` 块所具备的全部宏变量与跨操作系统特性。

```yaml
scripts:
  pre_build:
    - "$open-api"
    - "echo 'Code generation completed.'"
  post_build:
    - "echo 'Build completed successfully!'"
  pre_run:
    - "echo 'Starting dev server...'"
```

### 执行流程：

1. **依赖解析**：Craft 安装 `toolchain` 并运行 `go mod tidy`。
2. **`pre_build` 钩子**：执行构建前脚本（例如代码生成、proto 编译）。
3. **编译**：Go 编译器编译二进制文件。
4. **压缩**：Craft 压缩 HTML/JS/CSS 静态资源。
5. **`post_build` 钩子**：执行构建后脚本（例如打包压缩、上传产物）。

---

## 5. 宏与变量插值

`.craft.yaml` 中定义的命令可直接访问内置宏引擎。Craft 无需依赖不可靠的 Bash 环境变量，而是会在执行前使用 `{MACRO}` 语法将变量直接注入命令字符串。

### 内置宏

- `{OS}` - 目标操作系统（例如 `linux`、`windows`）。
- `{ARCH}` - 目标架构（例如 `amd64`、`arm64`）。
- `{SRC_DIR}` - 配置中定义的入口点目录。
- `{OUT_DIR}` - 配置中定义的目标输出目录。
- `{APP_NAME}` - 应用程序基础名称。
- `{WORKSPACE_ROOT}` - 项目根目录。
- `{TIMESTAMP}` - 格式为 `YYYYMMDD_HHMM` 的当前时间戳。
- `{GIT_COMMIT}` - 当前 Git 提交哈希。
- `{ARGS}` - 通过 CLI 传递的额外参数。

### 动态二进制路径（`{APP_BIN_PATH}`）

Craft 准确掌握编译产物的输出位置。使用 `{APP_BIN_PATH}` 宏即可引用生成的可执行文件，避免硬编码路径。

修饰符：

- `{APP_BIN_PATH:NOBUILD}`：返回产物路径，并告知 Craft 在运行任务前**不要**触发自动编译。
- `{APP_BIN_PATH:linux/amd64}`：获取特定目标平台的二进制文件路径。

### 自定义变量（`envs`）

你可以在 `commands.envs` 下定义自定义变量。Craft 会通过两种方式提供这些变量：

1. **作为宏**：可直接在命令字符串中通过 `{KEY}` 引用。
2. **作为 Shell 环境变量**：Craft 会将其原生注入派生的操作系统进程中，使 Shell 脚本或 Node/Go 应用能够通过 `$KEY`（Linux/Mac）或 `%KEY%`（Windows）读取。

```yaml
commands:
  envs:
    DB_USER: "admin"
    DB_HOST: "localhost:5432"

  migrate:
    db: "echo Migrating DB on {OS} for {DB_USER} at {DB_HOST}"
```

## 6. 监听模式下的钩子任务

在使用 `craft dev` 时，任务运行器会在每次热重载循环中自动触发对应钩子：

1. 文件发生变更时，运行 `pre_build`。
2. 重新编译二进制文件。
3. 运行 `post_build`。
4. 重启服务进程。

这非常适合在开发期间联动 TailwindCSS 编译：

```yaml
scripts:
  pre_build:
    - "npx tailwindcss -i ./src/input.css -o ./assets/output.css"
```

---

## 7. 运行任务

通过 `craft task`（或其简写别名 `craft t`）执行自定义任务：

```bash
$ craft task lint
$ craft t migrate db --force
```

若需要通过 `craft run` 向 Go 二进制文件直接传递与某个任务同名的参数，请使用 `--`：

```bash
# Executes the custom YAML task
$ craft task setup

# Compiles the project and passes "setup" to the Go binary
$ craft run -- setup
```

### 跨平台 Shell 执行

在底层，Craft 会将命令路由至宿主机操作系统的原生 Shell（Windows 为 `cmd.exe /C`，Unix/macOS 为 `/bin/sh -c`）。因此 `&&`、`||` 以及标准输出重定向 `>` 等原生操作符均可在 `.craft.yaml` 命令字符串中开箱即用。
