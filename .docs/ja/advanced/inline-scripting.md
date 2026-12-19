# インライン Go スクリプティング

外部インポートを含む単体の `.go` ファイルを、ローカルの `go.mod` やプロジェクト初期化なしで直接実行できます。

```bash
craft run --script script.go
craft run --script script.go --count=5 --dry-run
```

スクリプトファイル名の後ろに指定された引数は、すべて Go プログラムへそのまま渡されます。

---

## キャッシュと実行の仕組み

Craft は各スクリプトを決定的なキャッシュディレクトリへ分離するため、2 回目以降の実行では依存関係解決をスキップして即座に起動します。

1. スクリプトの正規化絶対パスの SHA-256 ハッシュから **キャッシュ ID** を算出し、`~/.craft/script-cache/<cache-id>/` 配下に分離モジュールを配置します。
2. スクリプトファイル内容の **コンテンツハッシュ**（SHA-256）を算出し、`.craft-content-hash` と比較します。
   - **キャッシュヒット（ファイル未変更）:** `go mod tidy` をスキップし、`go run <script.go> [args...]` を即座に実行します。
   - **キャッシュミス（初回実行または編集後）:** スクリプトをキャッシュディレクトリへコピーし、`go.mod`（`craft-inline`）がなければ初期化、`go mod tidy` を実行してインポートパッケージを解決・ダウンロード、`.craft-content-hash` を更新してからスクリプトを実行します。
3. キャッシュディレクトリの更新時刻を更新し、**24 時間**以上使用されていないスクリプトキャッシュを削除する受動的なバックグラウンド GC を実行します。

カレント作業ディレクトリに `toolchain` が設定された `.craft.yaml` がある場合、スクリプトはその固定 Go ツールチェーン（`GOTOOLCHAIN=local`）を使用して実行されます。

---

## スクリプト例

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

実行コマンド:

```bash
craft run --script example/script.go --hello world
```

初回実行時は `github.com/pterm/pterm` がスクリプトの分離キャッシュにダウンロードされ、ファイルが実行されます。編集なしの次回以降の実行ではキャッシュから即座に起動します。
