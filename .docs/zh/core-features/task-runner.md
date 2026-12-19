# 任务运行器与全局任务

Craft 内置了通过 `.craft.yaml` 中 `commands:` 配置的跨平台任务运行器。它以一致的语法替代零散的 Makefile 和 Shell 脚本，无缝覆盖 Linux、macOS 和 Windows，并支持本地调用或通过 `craft global` 在任意目录下执行。

---

## 1. 定义任务

在 `.craft.yaml` 的 `commands:` 下声明任务。Craft 支持四种任务形态：

```yaml
commands:
  # 1. Single shell command
  seed: "go run ./cmd/seed"

  # 2. Sequential steps (aborts immediately on first non-zero exit)
  ci:
    - "go fmt ./..."
    - "go vet ./..."
    - "go test -race ./..."

  # 3. OS-specific command map (keys: windows, linux, darwin/macos, default)
  purge:
    windows: "del /Q /S bin\\*"
    darwin: "rm -rf bin/*"
    linux: "rm -rf bin/*"
    default: "rm -rf bin/*"

  # 4. Nested task groups
  migrate:
    db: "goose -dir ./migrations up {ARGS}"
    status: "goose -dir ./migrations status"
```

---

## 2. 运行任务（`craft task` / `craft t`）

使用 `craft task` 或其简写别名 `craft t`：

```bash
# List all tasks defined in .craft.yaml
craft task

# Run a top-level task
craft task seed
craft t seed

# Run a nested task and forward flags verbatim
craft task migrate db --force
craft t migrate db --force
```

### 与 `craft run` 及内置命令的边界
- `craft task` **仅**执行 `commands:` 下声明的任务。未知任务名会立即以非零退出码失败，绝不会触发 Go 构建。
- `craft run` 用于编译并运行你的 Go 二进制文件。若误执行 `craft run <task-name>` 且 `<task-name>` 匹配 `commands:` 中的条目，Craft 会拒绝执行并提示改用 `craft task <name>`（`craft t <name>`）。如需向 Go 二进制文件传递同名参数，请使用 `--` 转义（`craft run -- migrate`）。
- 任务名之后的所有标志（如 `--force`、`--port 8080`、`-v`）都会原样转发给任务。

---

## 3. 任务组合（`$`）

在步骤前加上 `$` 前缀即可复用其他任务（包括带空格的嵌套任务）。循环引用或嵌套过深的调用链会在深度为 4 时被拦截拒绝。

```yaml
commands:
  lint: "golangci-lint run ./..."
  test: "craft test -race ./..."
  migrate:
    db: "goose up"

  verify:
    - "$lint"
    - "$test"
    - "$migrate db"
```

---

## 4. 环境变量（`commands.envs`）

在 `commands.envs` 下声明任务共享的环境变量。它们既会注入每个任务的操作系统环境，也会以 `{VAR_NAME}` 宏的形式暴露：

```yaml
commands:
  envs:
    DB_USER: "admin"
    MIGRATE_DIR: "./db/migrations"

  migrate: "goose -dir {MIGRATE_DIR} up --user $DB_USER"
```

---

## 5. 宏变量

Craft 会在将命令字符串交给宿主机 Shell（Unix 下为 `sh -c`，Windows 下为 `cmd /C`）之前展开 `{MACRO}` 占位符。`commands.envs` 中的用户变量优先级高于内置宏。

| 宏 | 值 |
| :--- | :--- |
| `{OS}` | 宿主机 `runtime.GOOS`（`linux`、`darwin`、`windows`） |
| `{ARCH}` | 宿主机 `runtime.GOARCH`（`amd64`、`arm64` 等） |
| `{SRC_DIR}` | 项目 `entry_point` |
| `{OUT_DIR}` | 项目 `output_dir` |
| `{APP_NAME}` | 项目 `name` |
| `{WORKSPACE_ROOT}` | 目标项目根目录（使用正斜杠） |
| `{CALLER_DIR}` | 用户调用 `craft task` 时所在的目录（同时导出为 `CRAFT_CALLER_DIR`） |
| `{TIMESTAMP}` | 当前时间戳（`YYYYMMDD_HHMM`） |
| `{GIT_COMMIT}` | 目标项目根目录下的短 `HEAD` 提交哈希（仅在被引用时惰性求值） |
| `{ARGS}` | 任务名之后传入的参数/标志（原样透传） |

> [!NOTE]
> - 对于单字符串任务，如果省略 `{ARGS}`，CLI 参数会自动追加到命令末尾。
> - 对于组合步骤数组，CLI 参数仅传递给显式包含 `{ARGS}` 的步骤。
> - `{ARGS}` 的值**绝不会**被自动改写为绝对路径，从而确保标志和 URL 保持原样。

### `{APP_BIN_PATH}` 宏
跨平台解析项目二进制文件路径：
- `{APP_BIN_PATH}` — 先编译当前目标，再替换为生成的二进制路径。
- `{APP_BIN_PATH:NOBUILD}` — 直接替换为二进制路径，不触发编译。
- `{APP_BIN_PATH:linux/amd64}` 或 `{APP_BIN_PATH:NOBUILD:windows/amd64}` — 解析指定目标平台的二进制路径。

---

## 6. 全局任务（`craft global` 与 `craft task -g`）

只需注册一次 Craft 项目，即可在**任意目录**运行该项目的任务——即使当前目录不存在 `.craft.yaml`。目标项目自身的 `.craft.yaml` 始终是唯一事实来源，Craft 不会缓存或复制任务定义。

### 注册与管理项目

```bash
# Run from inside a Craft project directory (must contain .craft.yaml)
craft global add                  # Uses .craft.yaml 'name:' or folder basename
craft global add my-tools         # Register under an explicit alias
craft global add my-tools --force # Rename an already registered directory

# List all registered projects with ok/missing status
craft global ls

# Inspect tasks for all registered projects matching a name
craft global ls my-tools

# Unregister without touching files on disk
craft global rm my-tools
craft global rm --path /path/to/project

# Remove all missing/deleted entries at once
craft global prune
```

注册表元数据存储在 `~/.craft/projects.yaml`（采用带版本号的列表 Schema，原子写入）。

### 执行全局任务

在任务名**之前**传入 `-g` / `--project`（以及可选的 `--path`）：

```bash
# List tasks of a registered global project
craft t -g my-tools

# Run a task from any directory and forward arguments/flags verbatim
craft task --project my-tools mdview README.md
craft t -g my-tools mdview --md-view README.md --port 8080

# Disambiguate when two registered projects share the same name
craft t -g craft --path /home/user/work/craft docs
```

### 执行上下文保障
运行 `craft task -g <project> <task>` 时：
1. **工作目录（`cmd.Dir`）** 始终设为**目标项目根目录**，确保相对路径脚本、虚拟环境（`uv`）及 `.env` 文件可靠解析。
2. **`CRAFT_CALLER_DIR`**（以及 `{CALLER_DIR}`）设为调用 Craft 时所在的目录，方便脚本按需显式引用调用方目录的相对文件。
3. **工具链与环境变量**严格来自**目标项目**的 `.craft.yaml`，而非调用方目录。
4. **同名项目消歧**：
   - 在交互式终端（TTY）中，Craft 会打开键盘选择器（`↑`/`↓` 或 `j`/`k` 移动，`Enter` 确认，`Esc`/`Ctrl+C` 取消），展示每个项目的路径与 `ok`/`missing` 状态。
   - 在非 TTY 环境（管道、CI、`< /dev/null`）中，Craft 绝不会阻塞等待输入，而是打印所有候选路径并附带 `--path` 提示后以非零状态码退出。

---

## 7. 构建与运行生命周期钩子（`scripts`）

通过 `scripts:` 块将任务挂载到 `craft build`、`craft run`、`craft irun` 和 `craft dev` 生命周期中：

```yaml
scripts:
  pre_build:
    - "craft gen"
  post_build:
    - "echo 'Artifacts ready in {OUT_DIR}'"
  pre_run:
    - "echo 'Starting {APP_NAME}'"
  post_run:
    - "echo 'Stopped {APP_NAME}'"
```

**`craft build` 的执行顺序：**
1. `pre_build`
2. 静态资源压缩（若启用 `minify.enabled: true`）
3. 编译（若启用 `auto_install`，在缺少模块时自动重试）
4. `post_build`（仅在所有目标编译成功后执行）

在 `craft dev` 中，`pre_build` 和 `post_build` 也会在每次重载循环中自动执行。
