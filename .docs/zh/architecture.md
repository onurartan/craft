# 架构概览

Craft 是一个单二进制 Go CLI 工具，它在原生 `go` 工具链之上进行封装，而非替代原生工具链。所有项目行为均源自 `.craft.yaml`，与可选的构建 Profile 和 CLI 标志合并后，最终交由隔离的 Go 子进程执行。

---

## 顶层执行流程

```mermaid
graph TD
    A["CLI 调用"] --> B["Cobra 路由与原生 Go 标志提取器"]
    B --> C["加载 .craft.yaml + Profile + CLI 覆盖项"]
    C --> D["工具链解析器"]
    D --> D1["校验 go.work / go.mod"]
    D --> D2["构建隔离环境 (GOTOOLCHAIN=local, GOROOT, PATH)"]
    D2 --> E{"命令引擎"}

    E -->|craft build| F["并发多目标构建器"]
    E -->|craft run| G["运行引擎 + 产物隔离"]
    E -->|craft dev| H["fsnotify 监听器 + 防抖器"]
    E -->|craft task / global| I["任务运行器 + 全局注册表"]
    E -->|craft go / test / install| J["Go 工具链封装命令"]
```

---

## 配置优先级

执行构建命令时，各项设置按严格顺序合并，使 CI 流水线无需修改 `.craft.yaml` 即可覆盖本地默认配置：

1. **CLI 标志**（最高优先级，例如 `--out dist`、`-buildvcs=false`、`-- -v`）
2. **构建 Profile**（`craft build -P release`）
3. **项目 `.craft.yaml`**
4. **内置默认值**（最低优先级）

---

## 核心子系统

### 1. 工具链解析与隔离（`toolchain.go`）
Craft 派生的每个 `go` 子进程都会经过统一的解析器（`ResolveToolchain`）：
- 规范化锁定版本（要求显式补丁号，如 `go1.25.0`）。
- 检查 `go.work`（除非 `GOWORK=off`）及从 `entry_point` 向上查找的最近 `go.mod`；若两者要求的 Go 版本高于 `.craft.yaml` 锁定的版本，则快速失败。
- 在按版本隔离的跨平台文件锁（Unix 为 `flock`，Windows 为 `LockFileEx`）保护下下载缺失工具链，校验官方 `go.dev` SHA-256 摘要，在同一文件系统内安全解压，在空临时目录中以 `GOTOOLCHAIN=local` 验证 `go version`，写入完成标记，并原子移动至 `~/.craft/toolchains/<version>`。
- 直接调用 `<toolchainDir>/bin/go`，设置 `GOTOOLCHAIN=local`、`GOROOT`，并将 `<toolchainDir>/bin` 前置到 `PATH`。

### 2. 构建引擎（`builder.go`）
- 解析 `platforms` 或 `build_all` 目标列表，并按确定性顺序并发编译。
- 将 Craft 默认选项（`-trimpath`、`-s -w`、`-X` 版本注入、`tags`）与 `build_flags` 及 CLI 原生 `go build` 标志合并（保留 `all=-N` 等带模式作用域的 `-ldflags`，将 `-C` 置于首位，并在启用 `-race`/`-msan`/`-asan` 时自动开启 `CGO_ENABLED=1`）。
- 对于 `craft run`，会将其生效的 Go 构建标志与 `craft build` 比对：标志相同时复用 `./bin/<app>`；标志不同（如 `-race`）时将二进制文件隔离输出到 `./.craft/bin/<app>`，避免覆盖生产构建产物。
- 当 `auto_install: true` 且因缺少模块或 `go.sum` 条目导致编译失败时，自动运行一次 `go mod tidy` 并重试。

### 3. 任务运行器与全局注册表（`task_runner.go`、`global.go`）
- 通过 `craft task`（别名 `craft t`）执行 `commands:` 下声明的任务，支持单条字符串、顺序数组、嵌套任务组、按操作系统映射、`$` 任务引用（深度限制为 4）、宏替换（`{OS}`、`{ARCH}`、`{WORKSPACE_ROOT}`、`{CALLER_DIR}`、`{APP_BIN_PATH}`、`{ARGS}`）以及 `commands.envs`。
- `craft global` 维护 `~/.craft/projects.yaml`（采用带版本号的列表 Schema，通过临时文件 + `os.Rename` 原子写入），使 `craft task -g <project>` 可在任意目录执行任务。目标项目自身的 `.craft.yaml` 始终是唯一事实来源；任务执行时 `cmd.Dir` 指向目标项目根目录，同时 `CRAFT_CALLER_DIR` 指向调用方当前工作目录。

### 4. 热重载监听器（`watcher.go`）
- 基于 `fsnotify` 配合递归目录扫描（`filepath.WalkDir`），并自动动态监听新建子目录。
- 对 IDE 短时间连续保存事件进行防抖（`delay_ms`，默认 500 ms），触发 `pre_build` / `post_build` 钩子，将产物编译到操作系统临时文件，并在重新构建或收到 `SIGINT`/`SIGTERM` 时清理运行中的子进程与临时二进制文件。

### 5. 静态资源压缩与内联脚本（`minifier.go`、`tools.go`）
- **资源压缩器**：使用 `tdewolff/minify/v2` 将配置的 Web 资源压缩到 `<dir>_min`，对无需压缩的文件则通过流式 `io.Copy` 复制以保持内存占用平稳。
- **内联脚本**：`craft run --script <file.go>` 根据规范化路径与文件内容 SHA-256 哈希在 `~/.craft/script-cache/` 下缓存独立模块，仅在内容变更时执行 `go mod tidy`，并被动清理超过 24 小时未使用的缓存。

---

## 输出流约定

Craft 将诊断信息与程序输出严格分离，确保命令可在管道和脚本中安全组合：
- **Craft 状态信息、警告、错误以及 `craft run` / `craft global` / `craft doctor` 的消息** 均输出至 `stderr`（并遵循 TTY 检测与 `NO_COLOR`）。
- **应用程序和任务自身的输出** 直接原样流向 `stdout` / `stderr`。
