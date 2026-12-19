# CLI 参考

Craft 的所有命令均遵循项目 `.craft.yaml` 中锁定的工具链，尊重 `NO_COLOR` 环境变量，并在执行失败时以非零状态码退出。

---

## 命令总览

| 命令 | 别名 | 用途 |
| :--- | :--- | :--- |
| `craft build` | — | 编译配置的目标平台（支持原生 `go build` 标志） |
| `craft run` | — | 构建并运行项目二进制文件（或运行 `--script <file.go>`） |
| `craft task` | `craft t` | 运行 `.craft.yaml` 中的自定义任务（本地或通过 `-g` 指定全局项目） |
| `craft global` | — | 管理全局注册的项目（`add`、`ls`、`rm`、`prune`） |
| `craft dev` | — | 监听文件变更并自动热重载 |
| `craft irun` | — | 立即执行先前已编译好的当前宿主机二进制文件 |
| `craft install` | `craft i` | 安装本地二进制文件（应用 `.craft.yaml` 标志）或远程 Go 工具 |
| `craft add` / `remove` / `sync` | — | 使用仓库别名管理 Go 模块依赖 |
| `craft go` | — | 使用锁定工具链透传执行任意原生 `go` 命令 |
| `craft tidy` / `fmt` / `vet` / `test` / `gen` | — | 使用锁定工具链转发至标准 Go 子命令 |
| `craft toolchain` | — | 安装、列出、切换、移除和清理隔离的 Go 版本 |
| `craft check` | — | 按顺序执行 `fmt`、`vet` 和 `test` |
| `craft clean` | — | 清理构建产物、临时开发二进制文件和缓存 |
| `craft doctor` | — | 检查 Go 工具链、`go.mod`/`go.work` 及环境健康状态 |
| `craft init` / `create` | — | 接入现有 Go 项目或通过脚手架创建新项目 |
| `craft version` | `-v`, `--version` | 打印 Craft 版本号 |

---

## 核心构建与执行命令

### `craft build [entry] [flags...] [-- go-build-flags...]`
结合 `.craft.yaml`、可选构建 Profile 与 CLI 覆盖项编译项目。

可直接接受所有原生 `go build` 标志（`-buildvcs=false`、`-race`、`-msan`、`-asan`、`-gcflags`、`-ldflags`、`-asmflags`、`-buildmode`、`-cover`、`-covermode`、`-coverpkg`、`-mod`、`-modfile`、`-overlay`、`-pgo`、`-pkgdir`、`-tags`、`-toolexec`、`-trimpath`、`-a`、`-x`、`-work`、`-json`、`-linkshared`、`-modcacherw`、`-C`）。

与 Craft 短选项重叠的单字母 Go 标志（`-v`、`-n`、`-p`、`-o`）可放在 `--` 之后传递：

```bash
craft build -buildvcs=false -gcflags="-N -l"
craft build ./cmd/api -- -v -p 4
craft build -P release
```

**Craft 标志：**
- `-n, --name <string>`：覆盖输出二进制名称。
- `-v, --version <string>`：覆盖注入的版本号字符串。
- `-e, --entry <string>`：覆盖 main 包路径（默认 `.`）。
- `-o, --out <string>`：覆盖输出目录（默认 `bin`）。
- `--ver-pkg <string>`：用于 `-ldflags -X` 版本注入的变量路径（例如 `main.AppVersion`）。
- `--all`：并发交叉编译 Linux、Windows 和 macOS（AMD64/ARM64）目标。
- `-p, --platform <strings>`：指定特定的 `os/arch` 目标列表（例如 `linux/arm64,windows/amd64`）。
- `--strip`：剥离调试符号（`-s -w`，默认 `true`）。
- `--exact-name`：在输出文件名中省略 OS/Arch 后缀。
- `-P, --profile <string>`：应用 `.craft.yaml` 中定义的构建 Profile。
- `--no-auto-install`：禁用缺少模块时自动执行 `go mod tidy` 重试的机制。
- `--verbose`：输出原始 Go 编译器日志，而非格式化诊断信息。

---

### `craft run [go-build-flags...] [-- app-args...]`
针对当前宿主机编译项目并立即执行。状态信息（`Building`、`Finished`、`Running`）输出到 `stderr`，不污染 `stdout`。

- **产物隔离**：当生效的 Go 构建标志与 `craft build` 一致时，直接复用 `./bin/<name>`；当存在运行期特有的标志差异（如 `-race` 或 `-gcflags`）时，写入 `./.craft/bin/<name>`，避免覆盖 `./bin/` 下的生产构建产物。
- **透传参数**：使用 `--` 将参数原样传递给你的二进制程序（例如 `craft run -- --port 8080`、`craft run -race -- migrate`）。
- **已移除的任务调用语法**：若第一个参数（未置于 `--` 之后）匹配 `commands:` 下的某个任务，Craft 会以非零状态码退出并提示改用 `craft task <name>`（`craft t <name>`）。
- **内联脚本**：传入 `--script <file.go> [args...]` 可在隔离的缓存模块中运行单个独立 Go 文件。

```bash
craft run
craft run -race -- --port 8080
craft run --script example/script.go --count=5
```

---

### `craft task [-g|--project <name>] [--path <path>] [name] [args...]`（别名：`craft t`）
执行 `.craft.yaml` 中 `commands:` 下声明的自定义任务。

- `craft task` / `craft t`：列出可用任务。
- `craft task <name> [args...]`：运行匹配的任务（支持嵌套任务组，如 `craft t migrate db --force`），并将后续所有参数和标志原样转发至 `{ARGS}`。绝不会回退触发项目构建。
- `-g, --project <name>`：运行已全局注册项目的任务（可在任意目录执行，即使当前目录没有 `.craft.yaml`）。任务在目标项目根目录执行，并将 `CRAFT_CALLER_DIR` / `{CALLER_DIR}` 设为当前目录。
- `--path <path>`：当多个全局项目共享同一名称时指定具体注册目录（在非 TTY / CI 环境中必需）。

```bash
craft task
craft t migrate db --force
craft t -g craft mdview README.md
craft t -g craft --path /home/user/work/craft mdview README.md
```

---

### `craft global <add|ls|rm|prune>`
管理存储在 `~/.craft/projects.yaml` 中的全局注册 Craft 项目。

- `craft global add [name] [--force]`：注册当前目录（必须包含 `.craft.yaml`）。默认使用 `.craft.yaml` 中的 `name:` 字段或目录名。相同路径 + 相同名称是幂等的；相同路径 + 不同名称需要 `--force`；允许不同路径使用重复名称。
- `craft global ls [name]`：列出所有已注册项目及其 `ok`/`missing` 状态，或按路径分组列出匹配 `<name>` 的所有项目任务。
- `craft global rm [name] [--path <path>]`：从注册表中移除条目，不触碰磁盘上的项目文件。若有多个项目同名且处于 TTY 环境，会打开交互式选择器。
- `craft global prune`：清理所有目录或 `.craft.yaml` 已不存在的失效条目。

---

### `craft irun [args...]`
跳过编译步骤，直接运行 `output_dir` 中先前编译好的宿主机二进制文件，并将所有参数和标志原样转发。

```bash
craft irun --port 8080
```

---

### `craft dev [go-build-flags...] [-- app-args...]`
启动热重载监听器。监控配置的扩展名及新建子目录，执行 `pre_build`/`post_build` 钩子，编译至临时二进制文件，并在文件保存时自动重启进程。

```bash
craft dev
craft dev -race -- --port 8080
```

---

## 项目与依赖管理

### `craft create`
交互式脚手架向导，用于创建 Fiber API、Gin API 或 Cobra CLI 新项目。

### `craft init [name|fix]`
- `craft init [name]`：分析 `go.mod` 与项目结构，生成 `.craft.yaml` 和 `.version`。
- `craft init fix`：向缺失 `commands:` 区块的现有 `.craft.yaml` 追加该段落。

### `craft add [flags...] <packages...>`
封装 `go get` + `go mod tidy`，支持仓库别名（`gh:`、`gl:`、`bb:`、`x:`、`in:`），同时转发原生 Go 标志（`-u`、`-t`、`-v`）。

### `craft remove <packages...>`
移除依赖（`go get pkg@none` + `go mod tidy`），支持仓库别名。

### `craft sync`
依次运行 `go mod tidy`、`go mod download` 和 `go mod verify`，随后打印新增、移除和更新模块的变更摘要。

### `craft install [flags...] [packages...]`（别名：`craft i`）
- **本地安装**（`craft install`、`craft install .`、`craft install ./cmd/api`）：应用 `.craft.yaml` 中的构建配置（`strip_debug`、`trimpath`、`version_pkg`、`tags`、`build_flags`、`cgo_enabled`）并与 CLI 标志合并，同时支持 `auto_install` 重试。在非 Craft 项目目录下，其行为与原生 `go install` 完全一致。
- **远程安装**（`craft install gh:air-verse/air`、`craft install golang.org/x/tools/gopls@v0.16.0`）：展开仓库别名，仅对未指定版本的远程模块路径追加 `@latest`，且绝不会将本地 `.craft.yaml` 标志泄漏给第三方工具。

---

## 诊断与维护

### `craft doctor`
向 `stderr` 输出版本与环境诊断矩阵：系统 `go`、项目锁定的 Craft 工具链状态与路径、`go.mod` 和 `go.work` / `GOWORK` 版本、生效的 `GOTOOLCHAIN`、`GOROOT`、`GOPATH` 以及 Linux inotify 监听上限。标出潜在冲突（如 `go.mod` 要求比 `.craft.yaml` 锁定版本更高的 Go，或 `GOPATH == GOROOT`），并附带 `GODEBUG=toolchaintrace=1` 追踪提示。

### `craft check`
按顺序执行 `craft fmt`、`craft vet` 和 `craft test`，任意一步失败即以非零状态码退出。

### `craft clean [--go-cache] [--all]`
清理 `output_dir`、已下载的工具链归档缓存以及当前项目的 `craft-dev-*` 临时二进制文件。
- `--go-cache`：同时执行 `go clean -cache`。
- `--all`：清理本机所有项目残留的 `craft-dev-*` 临时二进制文件。

---

## Go 工具链封装与版本管理器

### 原生封装命令
所有封装命令均通过项目锁定的工具链（`GOTOOLCHAIN=local`）运行，并完整转发原生 Go 标志：
- `craft go [args...]`：透传执行任意原生 `go` 命令（`env`、`mod`、`work`、`list`、`doc`、`tool`、`fix`、`run` 等）。
- `craft tidy [flags...]`：运行 `go mod tidy`。
- `craft fmt [packages/flags...]`：运行 `go fmt`（默认 `./...`）。
- `craft vet [packages/flags...]`：运行 `go vet`（默认 `./...`）。
- `craft test [packages/flags...]`：运行 `go test`（默认 `./...`；传入 `-v`、`-json` 或 `-bench` 时实时流式输出）。
- `craft gen [packages/flags...]`：运行 `go generate`（默认 `./...`）。

### `craft toolchain`
管理 `~/.craft/toolchains` 下的隔离 Go 编译器：
- `craft toolchain`：显示当前激活的工具链摘要与快捷命令。
- `craft toolchain install <version> [--remote] [--no-cache]`：下载、对照官方 `go.dev` 元数据校验 SHA-256、验证 `go version` 并原子安装 `<version>`。必须提供完整补丁版本号（如 `1.25.0`）。
- `craft toolchain use <version>`：在 `.craft.yaml` 中锁定 `toolchain`（如未安装则自动下载）。
- `craft toolchain list [--remote] [--select-mode]`：列出本地已安装的工具链及其磁盘占用，或交互式浏览 `go.dev` 发布版本。
- `craft toolchain remove <version>`：删除已安装的指定工具链目录。
- `craft toolchain clean [version]`：清理 `~/.craft/cache/archives` 中缓存的 `.tar.gz`/`.zip` 归档文件。
