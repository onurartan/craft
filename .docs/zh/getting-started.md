# 快速开始

Craft 是一款面向 Go 项目的声明式构建工具与任务运行器。它围绕单一的 `.craft.yaml` 文件对标准 Go 工具链进行封装，使团队能够在 Linux、macOS 和 Windows 上一致地锁定 Go 版本、执行交叉编译、启用热重载以及运行项目任务。

---

## 前置要求

- 本地已安装 Go（用于安装 Craft 本身）
- `GOBIN` 已加入你的 `PATH`（默认路径：Linux/macOS 为 `~/go/bin`，Windows 为 `%USERPROFILE%\go\bin`）

---

## 安装

使用 `go install` 安装最新版本：

```bash
go install github.com/onurartan/craft@latest
```

验证安装并检查当前环境：

```bash
craft --version
craft doctor
```

---

## 方式一：创建新项目

使用交互式脚手架命令创建新的 Go 代码仓库：

```bash
craft create
```

Craft 会提示你选择模板（Fiber REST API、Gin REST API 或 Cobra CLI）、模块名称和输出目录，随后自动初始化 `go.mod`、拉取依赖并生成初始的 `.craft.yaml`。

---

## 方式二：在现有项目中接入 Craft

在现有 Go 项目的根目录下运行：

```bash
craft init
```

Craft 会读取 `go.mod`，检测 `main` 包入口点（`.` 或 `./cmd/<name>`），识别本地 Go 版本，并生成 `.craft.yaml` 和 `.version`。

---

## 核心日常工作流

### 1. 构建与运行

```bash
# Compile configured targets (accepts native 'go build' flags)
craft build
craft build -buildvcs=false -gcflags="-N -l"

# Build and run the project binary for the current host
craft run
craft run -- --port 8080

# Run with different build flags without overwriting ./bin/<app>
# (automatically writes to ./.craft/bin/<app>)
craft run -race -- --port 8080

# Execute an already-built binary without recompiling
craft irun --port 8080
```

> [!NOTE]
> `craft run` 会将其简洁的状态行（`Building`、`Finished`、`Running`）输出到 `stderr`，从而保持应用程序的 `stdout` 干净，便于管道处理和重定向。

### 2. 热重载开发

```bash
craft dev
craft dev -race -- --port 8080
```

`craft dev` 会监听配置的文件扩展名（包括新建的子目录），运行 `pre_build` / `post_build` 钩子，将程序编译为临时二进制文件，并在文件变更时自动重启进程。

### 3. 运行自定义任务（本地与全局）

在 `.craft.yaml` 的 `commands:` 下定义可复用命令，并通过 `craft task`（或其别名 `craft t`）执行：

```bash
# List tasks defined in the current project
craft task

# Run a task and forward flags verbatim
craft t migrate db --force

# Register a project globally and run its tasks from any directory
craft global add
craft t -g my-app migrate db --force
```

### 4. 校验、同步与清理

```bash
# Run go fmt, go vet, and go test sequentially
craft check

# Add, remove, or sync dependencies with registry aliases (gh:, gl:, x:, in:)
craft add gh:gofiber/fiber/v2
craft sync

# Run any native Go command with your project's pinned toolchain
craft go env GOVERSION

# Remove build outputs and temporary dev binaries
craft clean
```

---

## 下一步

- [配置指南](#configuration) — 完整的 `.craft.yaml` Schema、构建 Profile 与版本注入。
- [CLI 参考](#cli-reference) — 所有命令、标志与退出行为说明。
- [工具链隔离](#core-features/toolchain) — 项目级 Go 版本锁定、SHA-256 校验以及 `go.mod`/`go.work` 检查。
- [任务运行器](#core-features/task-runner) — 宏变量、`$` 组合、生命周期钩子与全局任务。
- [更新日志](#changelog) — `v1.0.0` 版本变更内容。
