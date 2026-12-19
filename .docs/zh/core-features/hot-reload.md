# 热重载开发（`craft dev`）

`craft dev` 会持续监听项目文件，在源码变更时自动重新构建并重启二进制进程。

```bash
craft dev
craft dev -race -- --port 8080
```

任意原生 `go build` 标志（例如 `-race`、`-buildvcs=false`、`-tags=dev`）均可置于 `--` 之前，应用程序参数则放在 `--` 之后。

---

## 工作原理

1. **递归监听 + 动态子目录**：通过 `filepath.WalkDir` 扫描工作区并将目录注册到 `fsnotify`。当你在 `craft dev` 运行期间新建包目录时，Craft 会自动将其纳入监听，无需重启。
2. **事件防抖**：在最后一次相关文件变更后等待 `delay_ms`（默认 `500` ms）再触发编译，避免 IDE 多文件连续保存时引发冗余构建。
3. **生命周期钩子**：每次重载循环中，编译前执行 `scripts.pre_build`，构建成功后执行 `scripts.post_build`。
4. **临时二进制文件**：编译产物输出到操作系统临时目录（`craft-dev-<name>-<timestamp>`），保持工作区整洁，并在每次重建及收到 `SIGINT`/`SIGTERM` 时自动清理旧的临时文件。
5. **自动安装重试**：当 `auto_install: true` 且某次重载因新引入的缺失模块失败时，Craft 会自动运行一次 `go mod tidy` 并重试构建。

---

## 配置

在 `.craft.yaml` 中自定义监听行为：

```yaml
dev:
  watch:
    delay_ms: 500
    include_exts: ["go", "html", "tpl", "env", "yaml"]
    exclude_dirs: ["bin", "tmp", "vendor", "node_modules", ".git", "assets", "testdata"]
    exclude_files: [".craft.yaml", ".version"]
```

- `exclude_dirs` 同时支持目录基名（如 `node_modules`）和相对路径（如 `web/dist`）。
- `exclude_files` 支持精确文件名或文件名后缀（如 `_test.go`）。

---

## 故障排查

### Linux `inotify` 监听上限
在 Linux 上，大型仓库可能会超出默认的 `fs.inotify.max_user_watches` 上限（通常为 `8192`）。可通过 `craft doctor` 查看当前上限，并按需调高：

```bash
echo fs.inotify.max_user_watches=524288 | sudo tee -a /etc/sysctl.conf
sudo sysctl -p
```

### 清理残留的临时二进制文件
如果开发会话因 `SIGKILL` 被异常终止，可使用以下命令清理残留的临时二进制文件：

```bash
craft clean        # Current project only
craft clean --all  # All Craft projects on this machine
```
