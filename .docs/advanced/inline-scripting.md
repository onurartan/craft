# Inline Go Scripting

Run standalone `.go` files directly with external imports — no local `go.mod` or project setup required:

```bash
craft run --script script.go
craft run --script script.go --count=5 --dry-run
```

All arguments after the script filename are passed directly to the Go program.

---

## How Caching & Execution Work

Craft isolates each script in a deterministic cache directory so repeat runs skip dependency resolution and start immediately:

1. Computes a **cache ID** from the SHA-256 hash of the script's normalized absolute path, placing the isolated module under `~/.craft/script-cache/<cache-id>/`.
2. Computes a **content hash** (SHA-256 of the script file contents) and compares it with `.craft-content-hash`:
   - **Cache hit (unchanged file):** Skips `go mod tidy` and executes `go run <script.go> [args...]` immediately.
   - **Cache miss (first run or edited file):** Copies the script into the cache directory, initializes `go.mod` (`craft-inline`) if missing, runs `go mod tidy` to resolve and download imported packages, updates `.craft-content-hash`, and executes the script.
3. Updates the cache directory's modification time and runs passive background garbage collection that removes inactive script caches older than **24 hours**.

If the current working directory has a `.craft.yaml` with `toolchain` configured, the script executes using that pinned Go toolchain (`GOTOOLCHAIN=local`).

---

## Example Script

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

Run it with:

```bash
craft run --script example/script.go --hello world
```

On the first run, Craft downloads `github.com/pterm/pterm` into the script's isolated cache and runs the file. On subsequent runs without edits, it runs immediately from cache.
