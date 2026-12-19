# パッケージ管理と Go ラッパー

Craft は Go のモジュールコマンド（`go get`、`go mod`、`go install`）をレジストリショートカットと自動 `go mod tidy` 付きでラップします。実行時は常にプロジェクトの `.craft.yaml` で固定されたツールチェーンが使用されます。

---

## レジストリエイリアス

`craft add`、`craft remove`、`craft install` では以下のショートカットが自動展開されます。

| プレフィックス | 展開先 | 例 |
| :--- | :--- | :--- |
| `gh:` | `github.com/` | `gh:gofiber/fiber/v2` → `github.com/gofiber/fiber/v2` |
| `gl:` | `gitlab.com/` | `gl:org/pkg` → `gitlab.com/org/pkg` |
| `bb:` | `bitbucket.org/` | `bb:org/pkg` → `bitbucket.org/org/pkg` |
| `x:` | `golang.org/x/` | `x:crypto` → `golang.org/x/crypto` |
| `in:` | `gopkg.in/` | `in:yaml.v3` → `gopkg.in/yaml.v3` |

---

## 依存関係の追加・削除

### `craft add`
ネイティブ Go フラグ（`-u`、`-t`、`-v`）を転送しながら `go get` に続けて `go mod tidy` を実行します。

```bash
craft add gh:gofiber/fiber/v2
craft add -u gh:joho/godotenv x:sync
```

### `craft remove`
`go get <pkg>@none` でパッケージを削除し、`go mod tidy` を実行します。

```bash
craft remove gh:joho/godotenv
```

### 自動モジュール解決（`auto_install`）
`.craft.yaml` で `auto_install: true`（デフォルト）の場合、`craft build`、`craft run`、`craft dev`、またはローカルの `craft install` がモジュール不足や `go.sum` エントリ不足で失敗すると、Craft が `go mod tidy` を 1 回実行してビルドを自動リトライします。実行単位で無効化する場合は `--no-auto-install` を指定してください。

---

## 依存関係の同期（`craft sync`）

`craft sync` は `go mod tidy`、`go mod download`、`go mod verify` を順次実行し、追加・削除・更新されたモジュールのサマリーを出力します。

```bash
craft sync
```

---

## バイナリのインストール（`craft install` / `craft i`）

`craft install` はネイティブの `go install` フラグ（`-p`、`-buildvcs=false`、`-ldflags`、`-tags`、`-race`、`-v`）を保持したまま、ローカルプロジェクトとリモート Go ツールの両方に対応します。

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

## Go コマンド直接パススルー（`craft go`）

専用の Craft ラッパーがない任意の Go サブコマンド（`go env`、`go work`、`go list`、`go doc`、`go tool`、`go mod graph`、`go fix` 等）は、`craft go` を使ってプロジェクトの固定ツールチェーン経由で直接実行できます。

```bash
craft go env GOVERSION
craft go mod graph
craft go list -m all
craft go tool pprof cpu.prof
```
