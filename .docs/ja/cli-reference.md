# CLI リファレンス

Craft のすべてのコマンドはプロジェクトの `.craft.yaml` で固定されたツールチェーンを使用し、`NO_COLOR` を尊重し、失敗時には非ゼロの終了コードを返します。

---

## コマンド一覧

| コマンド | エイリアス | 用途 |
| :--- | :--- | :--- |
| `craft build` | — | 設定済みターゲットをコンパイル（ネイティブ `go build` フラグ対応） |
| `craft run` | — | プロジェクトバイナリをビルドして実行（または `--script <file.go>`） |
| `craft task` | `craft t` | `.craft.yaml` のカスタムタスクを実行（`-g` でグローバル実行） |
| `craft global` | — | グローバル登録プロジェクトの管理（`add`、`ls`、`rm`、`prune`） |
| `craft dev` | — | ファイル変更を監視してホットリロード |
| `craft irun` | — | コンパイル済みのホスト用バイナリを即座に実行 |
| `craft install` | `craft i` | ローカルバイナリ（`.craft.yaml` フラグ適用）またはリモート Go ツールのインストール |
| `craft add` / `remove` / `sync` | — | レジストリエイリアス対応の Go モジュール依存関係管理 |
| `craft go` | — | 固定ツールチェーンを使った任意のネイティブ `go` コマンドへのパススルー |
| `craft tidy` / `fmt` / `vet` / `test` / `gen` | — | 固定ツールチェーンを使った標準 Go サブコマンドへの転送 |
| `craft toolchain` | — | 分離された Go バージョンのインストール・一覧・切替・削除・キャッシュ掃除 |
| `craft check` | — | `fmt`、`vet`、`test` を順次実行 |
| `craft clean` | — | ビルド成果物、一時開発バイナリ、キャッシュの削除 |
| `craft doctor` | — | Go ツールチェーン、`go.mod`/`go.work`、環境状態の診断 |
| `craft init` / `create` | — | 既存 Go プロジェクトへの導入、または新規プロジェクトのスキャフォールディング |
| `craft version` | `-v`, `--version` | Craft のバージョンを表示 |

---

## コアビルド・実行コマンド

### `craft build [entry] [flags...] [-- go-build-flags...]`
`.craft.yaml`、任意のプロファイル、CLI 上書き設定を使用してプロジェクトをコンパイルします。

すべてのネイティブ `go build` フラグを直接受け付けます（`-buildvcs=false`、`-race`、`-msan`、`-asan`、`-gcflags`、`-ldflags`、`-asmflags`、`-buildmode`、`-cover`、`-covermode`、`-coverpkg`、`-mod`、`-modfile`、`-overlay`、`-pgo`、`-pkgdir`、`-tags`、`-toolexec`、`-trimpath`、`-a`、`-x`、`-work`、`-json`、`-linkshared`、`-modcacherw`、`-C`）。

Craft の短縮フラグと重複する 1 文字の Go フラグ（`-v`、`-n`、`-p`、`-o`）は `--` の後ろに渡せます。

```bash
craft build -buildvcs=false -gcflags="-N -l"
craft build ./cmd/api -- -v -p 4
craft build -P release
```

**Craft フラグ:**
- `-n, --name <string>`: バイナリ名を上書きします。
- `-v, --version <string>`: 埋め込むバージョン文字列を上書きします。
- `-e, --entry <string>`: `main` パッケージのパスを上書きします（デフォルト: `.`）。
- `-o, --out <string>`: 出力先ディレクトリを上書きします（デフォルト: `bin`）。
- `--ver-pkg <string>`: `-ldflags -X` バージョン埋め込み先の変数パス（例: `main.AppVersion`）。
- `--all`: Linux、Windows、macOS（AMD64/ARM64）向けに並行クロスコンパイルします。
- `-p, --platform <strings>`: 特定の `os/arch` ペアを指定します（例: `linux/arm64,windows/amd64`）。
- `--strip`: デバッグシンボルを除去します（`-s -w`、デフォルト: `true`）。
- `--exact-name`: 出力ファイル名から OS/Arch サフィックスを省略します。
- `-P, --profile <string>`: `.craft.yaml` のビルドプロファイルを適用します。
- `--no-auto-install`: モジュール不足時の `go mod tidy` 自動リトライを無効化します。
- `--verbose`: 整形済み診断の代わりに Go コンパイラの生出力を表示します。

---

### `craft run [go-build-flags...] [-- app-args...]`
現在のホスト向けにプロジェクトをコンパイルし、即座に実行します。ステータス出力（`Building`、`Finished`、`Running`）は `stderr` に書き出されるため、`stdout` は一切汚れません。

- **成果物の分離:** 有効な Go ビルドフラグが `craft build` と一致する場合は `./bin/<name>` を再利用します。`-race` や `-gcflags` など実行固有のフラグが異なる場合は `./.craft/bin/<name>` に書き出すため、`./bin/` 配下のプロダクション用バイナリが上書きされません。
- **引数の転送:** バイナリへ引数をそのまま渡すには `--` を使用します（例: `craft run -- --port 8080`、`craft run -race -- migrate`）。
- **廃止されたタスク構文:** 先頭引数（`--` より前）が `commands:` 配下のタスクと一致する場合、`craft task <name>`（`craft t <name>`）の案内を出力して非ゼロで終了します。
- **インラインスクリプト:** `--script <file.go> [args...]` を指定すると、単体の Go ファイルを分離されたキャッシュ済みモジュール内で実行します。

```bash
craft run
craft run -race -- --port 8080
craft run --script example/script.go --count=5
```

---

### `craft task [-g|--project <name>] [--path <path>] [name] [args...]`（エイリアス: `craft t`）
`.craft.yaml` の `commands:` 配下に定義されたカスタムタスクを実行します。

- `craft task` / `craft t`: 利用可能なタスク一覧を表示します。
- `craft task <name> [args...]`: 一致するタスク（`craft t migrate db --force` のようなネストグループを含む）を実行し、後続の引数とフラグをすべてそのまま `{ARGS}` に転送します。プロジェクトのビルドへフォールバックすることはありません。
- `-g, --project <name>`: グローバル登録されたプロジェクトのタスクを実行します（ローカルに `.craft.yaml` がない任意のディレクトリから実行可能）。対象プロジェクトのルートディレクトリで実行され、`CRAFT_CALLER_DIR` / `{CALLER_DIR}` には呼び出し元のカレントディレクトリが設定されます。
- `--path <path>`: 同名のグローバルプロジェクトが複数登録されている場合に、対象ディレクトリを明示指定します（非 TTY / CI 環境では必須）。

```bash
craft task
craft t migrate db --force
craft t -g craft mdview README.md
craft t -g craft --path /home/user/work/craft mdview README.md
```

---

### `craft global <add|ls|rm|prune>`
`~/.craft/projects.yaml` に保存されるグローバル登録 Craft プロジェクトを管理します。

- `craft global add [name] [--force]`: カレントディレクトリを登録します（`.craft.yaml` が必須）。名前を省略すると `.craft.yaml` の `name:` フィールドまたはディレクトリ名が使われます。同一パス・同一名の再登録は冪等、同一パス・別名の登録には `--force` が必要、異なるパス間での重複名は許可されます。
- `craft global ls [name]`: 登録済みプロジェクトを `ok`/`missing` ステータス付きで一覧表示します。`<name>` を指定すると、一致する全プロジェクトのタスクをパスごとにグループ化して表示します。
- `craft global rm [name] [--path <path>]`: ディスク上のプロジェクトファイルには触れず、レジストリからエントリを削除します。`<name>` に一致するプロジェクトが複数ある場合、TTY 環境では対話型ピッカーが開きます。
- `craft global prune`: ディレクトリまたは `.craft.yaml` が存在しなくなったエントリをすべて削除します。

---

### `craft irun [args...]`
コンパイルをスキップし、`output_dir` にあるビルド済みホスト用バイナリを実行します。すべての引数とフラグはそのままバイナリに転送されます。

```bash
craft irun --port 8080
```

---

### `craft dev [go-build-flags...] [-- app-args...]`
ホットリロードウォッチャーを起動します。設定された拡張子および新規作成されたサブディレクトリを監視し、`pre_build`/`post_build` フックを実行したうえで一時バイナリへコンパイルし、保存のたびにプロセスを再起動します。

```bash
craft dev
craft dev -race -- --port 8080
```

---

## プロジェクト・依存関係管理

### `craft create`
新規 Fiber API、Gin API、または Cobra CLI プロジェクト向けの対話型スキャフォールディングウィザードです。

### `craft init [name|fix]`
- `craft init [name]`: `go.mod` とプロジェクト構成を解析し、`.craft.yaml` と `.version` を生成します。
- `craft init fix`: 既存の `.craft.yaml` に不足している `commands:` セクションを追記します。

### `craft add [flags...] <packages...>`
ネイティブ Go フラグ（`-u`、`-t`、`-v`）を転送しつつ、レジストリエイリアス（`gh:`、`gl:`、`bb:`、`x:`、`in:`）対応で `go get` + `go mod tidy` をラップ実行します。

### `craft remove <packages...>`
レジストリエイリアス対応で依存関係を削除します（`go get pkg@none` + `go mod tidy`）。

### `craft sync`
`go mod tidy`、`go mod download`、`go mod verify` を実行し、追加・削除・更新されたモジュールのサマリーを表示します。

### `craft install [flags...] [packages...]`（エイリアス: `craft i`）
- **ローカルインストール**（`craft install`、`craft install .`、`craft install ./cmd/api`）: `.craft.yaml` のビルド設定（`strip_debug`、`trimpath`、`version_pkg`、`tags`、`build_flags`、`cgo_enabled`）と CLI フラグをマージして適用し、`auto_install` リトライにも対応します。Craft プロジェクト外では `go install` と完全に同じ動作になります。
- **リモートインストール**（`craft install gh:air-verse/air`、`craft install golang.org/x/tools/gopls@v0.16.0`）: レジストリエイリアスを展開し、バージョン指定のないリモートモジュールパスにのみ `@latest` を補完します。ローカルの `.craft.yaml` フラグがサードパーティ製ツールに漏れ込むことはありません。

---

## 診断・メンテナンス

### `craft doctor`
バージョンと環境の診断マトリクスを `stderr` に出力します。システム `go`、固定された Craft ツールチェーンの状態・パス、`go.mod` および `go.work` / `GOWORK` のバージョン、有効な `GOTOOLCHAIN`・`GOROOT`・`GOPATH`、Linux の inotify 上限を表示します。不整合（`go.mod` が `.craft.yaml` の固定バージョンより新しい Go を要求している、`GOPATH == GOROOT` である等）を警告し、`GODEBUG=toolchaintrace=1` によるトレース手順も案内します。

### `craft check`
`craft fmt`、`craft vet`、`craft test` を順次実行し、いずれかのステップが失敗した場合は非ゼロで終了します。

### `craft clean [--go-cache] [--all]`
`output_dir`、ダウンロード済みツールチェーンのアーカイブキャッシュ、およびプロジェクトの `craft-dev-*` 一時バイナリを削除します。
- `--go-cache`: `go clean -cache` もあわせて実行します。
- `--all`: 全プロジェクトにわたる `craft-dev-*` 一時バイナリをすべて削除します。

---

## Go ツールチェーンラッパーとバージョン管理

### ネイティブラッパー
すべてのラッパーはプロジェクトの固定ツールチェーン（`GOTOOLCHAIN=local`）経由で実行され、ネイティブ Go フラグを転送します。
- `craft go [args...]`: 任意のネイティブ `go` コマンド（`env`、`mod`、`work`、`list`、`doc`、`tool`、`fix`、`run` など）へのパススルー。
- `craft tidy [flags...]`: `go mod tidy` を実行。
- `craft fmt [packages/flags...]`: `go fmt` を実行（デフォルト: `./...`）。
- `craft vet [packages/flags...]`: `go vet` を実行（デフォルト: `./...`）。
- `craft test [packages/flags...]`: `go test` を実行（デフォルト: `./...`、`-v`・`-json`・`-bench` 指定時はリアルタイムストリーミング出力）。
- `craft gen [packages/flags...]`: `go generate` を実行（デフォルト: `./...`）。

### `craft toolchain`
`~/.craft/toolchains` 配下の分離された Go コンパイラを管理します。
- `craft toolchain`: アクティブなツールチェーンのサマリーとクイックコマンドを表示します。
- `craft toolchain install <version> [--remote] [--no-cache]`: 公式 `go.dev` メタデータと照合して SHA-256 を検証し、`go version` を確認したうえで `<version>` をアトミックにインストールします。完全なパッチバージョン指定が必要です（例: `1.25.0`）。
- `craft toolchain use <version>`: `.craft.yaml` の `toolchain` を固定します（未インストールの場合は自動ダウンロード）。
- `craft toolchain list [--remote] [--select-mode]`: ローカルのツールチェーンをディスク使用量付きで一覧表示、または `go.dev` リリースを対話的に閲覧します。
- `craft toolchain remove <version>`: インストール済みツールチェーンのディレクトリを削除します。
- `craft toolchain clean [version]`: `~/.craft/cache/archives` にあるキャッシュ済み `.tar.gz`/`.zip` アーカイブを削除します。
