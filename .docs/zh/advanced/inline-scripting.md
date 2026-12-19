# 内联 Go 脚本

直接运行包含外部依赖导入的独立 `.go` 文件——无需本地 `go.mod` 或完整项目结构：

```bash
craft run --script script.go
craft run --script script.go --count=5 --dry-run
```

脚本文件名之后的所有参数都会直接传递给该 Go 程序。

---

## 缓存与执行机制

Craft 会为每个脚本分配独立的确定性缓存目录，使重复运行能够跳过依赖解析并立即启动：

1. 根据脚本规范化绝对路径的 SHA-256 哈希计算 **cache ID**，并在 `~/.craft/script-cache/<cache-id>/` 下创建隔离模块。
2. 计算脚本文件内容的 SHA-256 **内容哈希**，并与 `.craft-content-hash` 比对：
   - **缓存命中（文件未修改）**：跳过 `go mod tidy`，直接执行 `go run <script.go> [args...]`。
   - **缓存未命中（首次运行或文件已修改）**：将脚本复制到缓存目录，若不存在 `go.mod`（`craft-inline`）则自动初始化，运行 `go mod tidy` 解析并下载导入的依赖包，更新 `.craft-content-hash`，随后执行脚本。
3. 更新缓存目录的修改时间，并在后台被动触发垃圾回收，清理超过 **24 小时**未使用的脚本缓存。

如果当前工作目录包含配置了 `toolchain` 的 `.craft.yaml`，脚本将使用该锁定的 Go 工具链执行（`GOTOOLCHAIN=local`）。

---

## 示例脚本

```go
package main

import (
	"fmt"
	"os"

	"github.com/pterm/pterm"
)

func main() {
	pterm.Success.Printf("Arguments: %v\n", os.Args[1:])
	fmt.Println("Executed from isolated cached module.")
}
```

运行该脚本：

```bash
craft run --script example/script.go --hello world
```

首次运行时，Craft 会将 `github.com/pterm/pterm` 下载到脚本的隔离缓存中并执行文件；后续在未修改脚本内容的情况下再次运行，将直接命中缓存即时启动。
