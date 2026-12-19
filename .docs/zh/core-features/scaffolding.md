# 项目脚手架与初始化

Craft 提供两种配置 `.craft.yaml` 的方式：基于内置模板创建新项目（`craft create`），或接入已有的 Go 代码库（`craft init`）。

---

## 创建新项目（`craft create`）

启动交互式向导：

```bash
craft create
```

Craft 会依次提示你输入：
1. **项目类型**：
   - **REST API 服务器** — 包含路由与基础配置的 Fiber 或 Gin 起步模板
   - **CLI 工具** — 包含根命令与子命令样板代码的 Cobra CLI 起步模板
2. **模块 / 项目名称**（例如 `my-api`）
3. **输出目录**（默认为 `./<project-name>`）

Craft 会渲染内置模板，运行 `go mod init` 和 `go mod tidy`，并针对新目录生成配置好的 `.craft.yaml`。在任意提示步骤按 `Ctrl+C` 均可干净取消。

---

## 接入现有项目（`craft init`）

在现有 Go 项目的根目录下运行 `craft init`：

```bash
craft init            # Auto-detect name from go.mod or directory name
craft init my-binary  # Specify output binary name explicitly
```

`craft init` 会执行以下操作：
1. 从 `go.mod` 的 `module` 行检测项目名称（若缺失则回退为当前目录基名）。
2. 扫描根目录下的 `main.go` 或 `cmd/<name>/main.go`，自动设置 `entry_point`（`.` 或 `./cmd/<name>`）。
3. 检测本地 Go 版本（自动剥离 `-X:nodwarf5` 等 `GOEXPERIMENT` 后缀）并设置 `toolchain`。
4. 生成 `.craft.yaml`，若不存在 `.version` 文件则创建默认值（`0.1.0`）。

### 修复现有配置（`craft init fix`）

如果较旧的 `.craft.yaml` 缺少 `commands:` 区块，可使用以下命令在不覆盖现有配置与注释的前提下安全追加初始模板：

```bash
craft init fix
```
