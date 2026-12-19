# 包管理与 Go 命令封装

Craft 在 Go 模块命令（`go get`、`go mod`、`go install`）之上提供了仓库别名快捷方式与自动 `go mod tidy` 能力，且始终遵循项目 `.craft.yaml` 中锁定的工具链。

---

## 仓库别名

以下简写前缀会在 `craft add`、`craft remove` 和 `craft install` 中自动展开：

| 前缀 | 展开为 | 示例 |
| :--- | :--- | :--- |
| `gh:` | `github.com/` | `gh:gofiber/fiber/v2` → `github.com/gofiber/fiber/v2` |
| `gl:` | `gitlab.com/` | `gl:org/pkg` → `gitlab.com/org/pkg` |
| `bb:` | `bitbucket.org/` | `bb:org/pkg` → `bitbucket.org/org/pkg` |
| `x:` | `golang.org/x/` | `x:crypto` → `golang.org/x/crypto` |
| `in:` | `gopkg.in/` | `in:yaml.v3` → `gopkg.in/yaml.v3` |

---

## 添加与移除依赖

### `craft add`
依次执行 `go get` 与 `go mod tidy`，同时转发原生 Go 标志（`-u`、`-t`、`-v`）：

```bash
craft add gh:gofiber/fiber/v2
craft add -u gh:joho/godotenv x:sync
```

### `craft remove`
通过 `go get <pkg>@none` 移除依赖包并执行 `go mod tidy`：

```bash
craft remove gh:joho/godotenv
```

### 自动模块解析（`auto_install`）
当 `.craft.yaml` 中 `auto_install: true`（默认值）时，如果 `craft build`、`craft run`、`craft dev` 或本地 `craft install` 因缺少模块或 `go.sum` 条目而失败，Craft 会自动执行一次 `go mod tidy` 并重新构建。如需单次禁用，可传入 `--no-auto-install`。

---

## 同步依赖（`craft sync`）

`craft sync` 按顺序执行 `go mod tidy`、`go mod download` 和 `go mod verify`，然后打印新增、移除和更新模块的变更摘要：

```bash
craft sync
```

---

## 安装二进制文件（`craft install` / `craft i`）

`craft install` 同时支持本地项目和远程 Go 工具，并完整保留原生 `go install` 标志（`-p`、`-buildvcs=false`、`-ldflags`、`-tags`、`-race`、`-v`）：

```bash
# Local project install (applies .craft.yaml flags such as strip_debug, trimpath, version_pkg)
craft install
craft install -ldflags="-X main.commit=abc123" .
craft install ./cmd/server

# Remote tool install (expands aliases, appends @latest when version is omitted,
# and does NOT inject local .craft.yaml flags into third-party tools)
craft install gh:air-verse/air
craft install golang.org/x/tools/gopls@v0.16.0
```

---

## 原生 Go 命令透传（`craft go`）

对于未提供独立 Craft 封装的任意 Go 子命令（`go env`、`go work`、`go list`、`go doc`、`go tool`、`go mod graph`、`go fix` 等），使用 `craft go` 即可直接通过项目锁定的工具链执行：

```bash
craft go env GOVERSION
craft go mod graph
craft go list -m all
craft go tool pprof cpu.prof
```
