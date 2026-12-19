# 工具链隔离

Craft 在 `~/.craft/toolchains` 下管理项目级 Go 工具链，确保每位开发者和每台 CI Runner 都使用 `.craft.yaml` 中声明的精确 Go 版本进行编译，同时不改动系统全局的 Go 安装。

---

## 1. 锁定 Go 版本

在 `.craft.yaml` 中添加完整的补丁版本号（`go1.25.0` 和 `1.25.0` 都会规范化为 `go1.25.0`）：

```yaml
toolchain: "go1.25.0"
```

也可以通过 CLI 锁定版本：

```bash
craft toolchain use 1.25.0
```

> [!IMPORTANT]
> 仅包含次版本号的写法（例如 `1.25` 或 `go1.25`）会被刻意拒绝，以防构建在补丁版本之间悄然漂移。请始终指定显式的补丁版本号（如 `go1.25.0`）或合法的预发布版本（如 `go1.25rc1`）。

---

## 2. 管理工具链（`craft toolchain`）

| 命令 | 说明 |
| :--- | :--- |
| `craft toolchain` | 显示当前项目规则、解析后的 Go 引擎以及常用命令 |
| `craft toolchain install <ver>` | 下载、校验 SHA-256、验证 `go version` 并安装 `<ver>` |
| `craft toolchain install --remote` | 打开交互式菜单，从 `go.dev` 选择并安装发布版本 |
| `craft toolchain install <ver> --no-cache` | 跳过 `~/.craft/cache/archives` 缓存并重新下载 |
| `craft toolchain use <ver>` | 在 `.craft.yaml` 中锁定 `<ver>`（若本地缺失则自动安装） |
| `craft toolchain list` | 列出已安装的工具链、磁盘占用及当前激活标记 |
| `craft toolchain list --remote` | 浏览 `go.dev` 上的可用发布版本 |
| `craft toolchain list --select-mode` | 交互式切换本地已安装的工具链 |
| `craft toolchain remove <ver>` | 从 `~/.craft/toolchains` 中删除已安装的工具链目录 |
| `craft toolchain clean [ver]` | 清理 `~/.craft/cache/archives` 中缓存的归档文件 |

---

## 3. 隔离与安全保障

### 严格的子进程环境
Craft 执行的每个 `go` 命令和任务均通过统一的环境构建器（`ResolveToolchain` / `BuildToolchainEnvForDir`）运行：
- 直接调用 `<toolchainDir>/bin/go`，而非依赖宿主机 `PATH`。
- 强制设置 **`GOTOOLCHAIN=local`**，覆盖 `go env -w` 或 `$GOROOT/go.env`，防止 Go 在后台静默下载或切换版本。
- 将 **`GOROOT`** 覆盖为隔离工具链目录，并将 **`<toolchainDir>/bin`** 前置到 `PATH`（确保 `go generate` 与 Shell 任务等子进程同样解析到锁定的 `go`）。
- 当 `GOPATH` 解析到与 `GOROOT` 相同的目录时，在 `stderr` 输出警告。
- 对于全局任务（`craft task -g <project>`），严格从**目标项目**的 `.craft.yaml` 解析工具链。

### 校验和、并发锁与原子安装
1. **按版本隔离的文件锁**：针对同一版本的并发下载（跨 goroutine 或跨 Craft 进程）通过 `~/.craft/toolchains/.locks/<version>.lock`（Unix 下为 `flock`，Windows 下为 `LockFileEx`）配合双重检查锁定进行串行化。
2. **官方 SHA-256 校验**：Craft 从 `go.dev/dl/?mode=json&include=all` 获取官方 `sha256` 摘要，在解压前校验每个新下载或缓存的归档文件。校验不匹配时立即中止并清理临时文件。
3. **加固的归档解压**：自动剥离顶层 `go/` 目录，保留 Unix 可执行权限（`+x`），并拒绝 `..` 路径穿越、绝对路径、Windows 盘符前缀、逃逸硬链接以及直接或链式逃逸符号链接。
4. **隔离环境 `go version` 验证**：最终生效前，Craft 会在**空临时目录**中以 `GOTOOLCHAIN=local` 执行 `<staged>/bin/go version`，避免工作区内的 `go.mod` 干扰验证结果。
5. **原子替换生效**：解压过程在同一文件系统下的 `~/.craft/toolchains/.tmp-*` 中完成，写入 `.craft-toolchain-ok` 完成标记后通过原子 `os.Rename` 提升为正式目录。中断残留或缺少完成标记的目录绝不会被视为已安装。

---

## 4. `go.work` 与 `go.mod` 兼容性检查

使用锁定工具链启动 Go 之前，Craft 会按以下顺序校验版本约束：
1. **`go.work`**：除非设置了 `GOWORK=off`，否则检查绝对路径 `GOWORK` 指定的文件，或从 `entry_point` 向上查找最近的 `go.work`。
2. **`go.mod`**：从当前 `entry_point` 目录向上查找最近的 `go.mod`（可准确捕获 `cmd/` 或 `services/` 下的嵌套子模块）。

若任一文件声明的 `go` 版本严格高于 `.craft.yaml` 中锁定的 `toolchain`，Craft 会以非零状态码退出并给出明确诊断，而不会静默切换工具链：

```text
error: services/api/go.mod requires go1.26.0, but .craft.yaml pins go1.25.0
```

---

## 5. 故障排查

运行 `craft doctor` 查看完整版本矩阵（`System Go`、`Craft Toolchain`、`go.mod`、`go.work`、`GOTOOLCHAIN`、`GOROOT`、`GOPATH` 及版本冲突警告）：

```bash
craft doctor
```

如需底层 Go 工具链追踪日志，可在任意命令前加上：

```bash
GODEBUG=toolchaintrace=1 craft build
```
