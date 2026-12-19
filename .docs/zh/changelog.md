# 更新日志

本页记录 **Craft** 的所有重要变更。Craft 遵循[语义化版本规范](https://semver.org/)。

---

## v1.0.0 — 稳定版发布

Craft 正式从测试版（`v1.0.0-beta` / `v1.0.1-beta`）毕业，迎来首个面向生产环境的稳定版本。此版本消除了任务执行层面的核心架构歧义，全面兼容原生 `go` 标志与命令，并修复了工具链、文件监听器及资源压缩器中的性能、并发与可靠性瓶颈。

### 破坏性变更

* **明确分离 `craft run` 与 `craft task`（`craft t`）**：
  * **`craft run [go-build-flags...] [-- app-args...]`** 现在专门用于编译并运行你的 Go 项目（以及通过 `craft run --script <file.go>` 运行内联脚本）。
  * **`craft task <name> [args...]`**（简写别名 **`craft t`**）现在专门用于执行 `.craft.yaml` 中 `commands:` 下声明的用户自定义任务。不带参数运行 `craft task` / `craft t` 会列出所有可用任务；传入未知任务时会以非零状态码退出，且不会触发构建。
  * 当 `<task>` 匹配 `commands:` 中的某一项（且未放在 `--` 之后转义）时，调用 `craft run <task>` 不再执行该任务——而是向 stderr 输出 `error: 'craft run <name>' has been removed. Use 'craft task <name>' (or 'craft t <name>') instead.` 并以非零状态码退出。如需向 Go 二进制文件直接传递与任务同名的参数，请使用 `craft run -- <arg>`。
  * 移除了已废弃的顶层自定义任务别名（`craft <custom-task>`），以保持 Craft 的 CLI 命名空间整洁且无冲突。

### `craft run` 输出与产物安全

* **极简 Cargo 风格输出**：移除了 `craft run` 中的 Banner、`INFO Orchestrating...` 和 `# Spawning Process:` 等冗余输出。状态行（`Building`、`Finished`、`Running`）会以项目相对路径（`./bin/<app>` 或 `./.craft/bin/<app>`）干净地输出到 `stderr`，并完整支持 `NO_COLOR`/TTY 检测，确保应用程序的 `stdout` 不受干扰。
* **自动产物隔离**：`craft run` 会将其生效的 Go 构建标志与 `craft build` 进行比对。标志完全一致时直接复用 `./bin/<app-name>`；当存在运行期特有的标志差异（例如 `-race` 或 `-gcflags`）时，产物会写入 `./.craft/bin/<app-name>`，从而避免调试版或竞态检测版二进制文件覆盖 `./bin/` 中的生产产物。

### 全局项目任务（`craft global` 与 `craft task -g`）

* **全局项目注册表（`~/.craft/projects.yaml`）**：通过 `craft global add [name] [--force]`、`craft global ls [name]`、`craft global rm [name] [--path <path>]` 和 `craft global prune`，可在任意目录管理已注册的 Craft 项目。注册表采用带版本号的列表 Schema、原子写入和感知符号链接的路径去重，并支持多个项目共享同一名称。
* **在任意目录执行任务**：通过 `craft task -g <name> <task> [args...]`（或 `craft t --project <name> [--path <path>] ...`）运行已注册项目的任务，无需本地存在 `.craft.yaml`。命令执行时会将 `cmd.Dir` 设为目标项目根目录，导出 `CRAFT_CALLER_DIR` / `{CALLER_DIR}`，并使用目标项目锁定的工具链。遇到同名项目时，在 TTY 终端中会打开交互式选择器，在非 TTY/CI 环境中则会输出候选路径与 `--path` 提示后退出。

### 工具链隔离与安全加固

* **严格的子进程隔离**：Craft 派生的每个 `go` 子进程现在均通过统一的环境构建器运行——直接调用锁定的 `<toolchainDir>/bin/go`，强制设置 `GOTOOLCHAIN=local`，覆盖 `GOROOT`，将 `<toolchainDir>/bin` 前置到 `PATH`，并在 `GOPATH == GOROOT` 时发出警告。
* **官方 SHA-256 校验与安全解压**：下载的工具链归档在解压前均会对照 `go.dev` 官方发布清单校验 SHA-256 摘要。`tar.gz` 和 `zip` 解压会自动剥离顶层 `go/` 目录、保留 Unix 可执行权限（`+x`），并拒绝路径穿越（`..`）、绝对路径、Windows 盘符路径、硬链接以及直接或链式符号链接逃逸。
* **跨平台锁与原子安装**：同一版本的并发下载通过按版本隔离的文件锁（Unix 下为 `flock`，Windows 下为 `LockFileEx`）配合双重检查锁定实现串行化；在同文件系统暂存目录解压，于空临时目录中独立验证 `go version`，写入 `.craft-toolchain-ok` 完成标记，最后通过原子操作 `os.Rename` 生效。
* **版本校验与 `go.mod`/`go.work` 检查**：强制要求显式指定补丁版本号（如 `go1.25.0`），检查 `go.work`（除非 `GOWORK=off`）及从 `entry_point` 向上查找的最近 `go.mod`；若两者要求的 Go 版本高于 `.craft.yaml` 锁定的版本，则明确报错失败。
* **增强版 `craft doctor` 诊断矩阵**：展示 `System Go`、`Craft Toolchain`、`go.mod`、`go.work`、生效的 `GOTOOLCHAIN`/`GOROOT`/`GOPATH`、版本不匹配警告以及 `GODEBUG=toolchaintrace=1` 追踪提示。

### 完整原生 Go 兼容性

* **全场景原生 `go build` 标志支持**：`craft build`、`craft dev` 及默认 `craft` 构建现在可直接接受标准 `go build` 标志（包括 `-buildvcs=false`、`-race`、`-msan`、`-asan`、`-gcflags`、`-ldflags`、`-asmflags`、`-buildmode`、`-cover`、`-covermode`、`-coverpkg`、`-mod`、`-modfile`、`-overlay`、`-pgo`、`-pkgdir`、`-tags`、`-toolexec`、`-trimpath`、`-a`、`-x`、`-work`、`-json`、`-linkshared`、`-modcacherw` 和 `-C`）。
* **通过 `--` 透传标志及入口点覆盖**：使用 `craft build -- <go flags...>` 传递任意额外 Go 标志——包括与 Craft 短选项重叠的单字母标志（如 `-v`、`-n`、`-p` 或 `-o`）。也可以直接传入入口点路径（`craft build ./cmd/api`）。
* **智能标志合并**：用户传入的 `-ldflags` 与 `-tags` 会与 Craft 默认配置（如 `-s -w` 和版本注入）干净合并；带模式作用域的 `-ldflags`（如 `all=-N`）会原样保留；`-C` 按 Go 要求置于最前；启用 `-race`/`-msan`/`-asan` 时自动开启 `CGO_ENABLED=1`。
* **`.craft.yaml` 持久化 `build_flags`**：支持在 `.craft.yaml` 中直接声明默认或按 Profile 区分的 `build_flags`（以及按 Profile 区分的 `tags`）。
* **新增 `craft go [args...]` 透传命令**：使用项目锁定的 Craft 工具链直接执行任意原生 `go` 子命令（`env`、`mod`、`work`、`list`、`doc`、`tool`、`fix`、`run` 等）。
* **工具链封装命令的标志转发**：`craft install`、`craft tidy`、`craft add`、`craft test`、`craft fmt`、`craft vet` 和 `craft gen` 现已正确转发原生 Go 标志，不再将其误判为包名或未知的 Cobra 标志。`craft test` 在传入 `-v`、`-json` 或 `-bench` 时还会实时流式输出日志。

### Bug 修复（对比测试版）

* **`craft task` 嵌套任务修复**：修复了嵌套任务组（如 `craft task migrate db --force`）未遍历任务树而是报 `No command defined for OS` 的问题。
* **任务参数与标志处理**：传递给自定义任务的标志（如 `craft task migrate db --force`）不再被 Cobra 的标志解析器拦截拒绝。
* **非零退出码与可见错误**：
  * 修复了 Cobra 或命令出错时退出码为 `1` 却未打印错误信息导致静默失败的问题。
  * 当任意目标编译失败时，`craft build` 现在会返回非零退出码，并跳过 `post_build` 钩子。
  * 准确透传子进程的退出码。
* **使 `auto_install` 真正生效**：打通了 `auto_install` 流程，当构建或 `craft dev` 因缺少模块或 `go.sum` 条目失败时，自动运行一次 `go mod tidy` 并重试。
* **工具链管理器修复**：
  * 修复了多平台并发构建时同时触发 `InstallToolchain` 的竞态条件。
  * 修复了未指定 `--no-cache` 时 `InstallToolchain` 仍删除缓存归档的问题，以及在已停止的 spinner 上执行解压的问题。
  * 通过暂存目录使归档解压具备崩溃安全性，并为 `untar` 补齐了父目录创建、`O_TRUNC` 及安全符号链接处理。
  * 为 `go.dev` API 与归档下载添加了 HTTP 超时，避免连接卡死时无限期挂起。
  * 修复了 Windows 下替换 `PATH`/`GOROOT` 环境变量时未忽略大小写的问题。
* **热重载（`craft dev`）修复**：
  * 按文档约定将 `pre_build` 和 `post_build` 生命周期钩子接入每次重载循环。
  * 新增的子目录现在无需重启 `craft dev` 即可动态纳入监听。
  * 修复了防抖定时器的 goroutine 泄漏、事件文件名竞态条件以及 `0ms` 延迟引发的 panic。
* **压缩器与错误解析器修复**：
  * 将 `minifier.go` 中的整文件 `os.ReadFile` 拷贝替换为流式 `io.Copy`，避免大文件导致内存飙升，并修复了 `minify.dirs` 末尾包含斜杠（如 `public/`）时的无限递归问题。
  * 修复了 `error_parser.go` 的正则表达式，支持含空格的文件路径和 Windows 盘符路径，移除了硬编码的模块路径剥离逻辑，并改为启动时仅编译一次正则。
* **内联脚本与脚手架修复**：
  * 修复了工具链校验失败时 `ExecuteInlineScript` 可能触发空指针 panic 的问题。
  * 修复了 `craft create` 忽略 `Ctrl+C` 取消信号以及从错误工作目录解析 `entry_point` 的问题。
  * 修复了 `craft doctor` 按字典序比较 Go 版本号（`go1.9` 与 `go1.21`）的 bug。
  * 修复了 `craft irun` 误判并拒绝小于 500 KB 的有效小型二进制文件的问题。

### 性能优化

* **消除人为延迟**：移除了 `RunGoCommand`、`craft clean`、`craft gen` 和 `craft create` 中硬编码的 `300ms–500ms` `time.Sleep` 停顿。
* **惰性求值 `{GIT_COMMIT}`**：`task_runner` 仅在任务确实引用了 `{GIT_COMMIT}` 时才调用 `git rev-parse`。
* **缓存系统 Go 版本检测**：消除了每次工具链检查都重复派生 `go version` 子进程的开销。
* **更快的目录遍历**：将监听器和压缩器的目录扫描从 `filepath.Walk` 切换为 `filepath.WalkDir`，并结合预索引查找表提升效率。

---

## v1.0.0-beta / v1.0.1-beta

首个公开测试版本，引入了 Craft 构建引擎、`.craft.yaml` 声明式配置、隔离式 Go 工具链管理、热重载监听器、静态资源压缩器、内联 Go 脚本、交互式项目脚手架以及初始任务运行器支持。
