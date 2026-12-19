---
deprecated: true
---

> [!WARNING]
> **非推奨ドキュメント**
> このドキュメントの内容は大幅に拡充され、統合ガイドへ移行されました。
> 最新かつ網羅的な情報については [タスクランナーガイド](#core-features/task-runner) を参照してください。

# コマンドおよびタスクランナー設定

`.craft.yaml` の `commands` ブロックは Craft の中でも特に強力な機能の 1 つです。ビルドライフサイクルに深く統合された、クロスプラットフォーム対応の組み込みタスクランナー（`Make`、`npm scripts`、`Just` のような役割）として機能します。

順次実行配列、OS 別ターゲット、さらには動的なコマンド参照にも対応しています。

---

## 1. マルチコマンド実行（順次実行）

`commands` ブロック内にコマンドのリスト（配列）を記述することで、任意の順序で実行するシェルスクリプト群を定義できます。各要素は先頭から順次実行されます。

```yaml
commands:
  lint:
    - "echo 'Running golangci-lint...'"
    - "golangci-lint run ./..."
```

**使用例:**

```bash
$ craft task lint
```

> [!TIP]
> シーケンス内のいずれかのステップが失敗（非ゼロの終了コードを返却）した場合、タスクランナーは残りのステップを即座に中断します。

---

## 2. OS 別コマンド

開発環境が Windows か UNIX 系 OS かによって、実行すべきコマンドが異なることはよくあります。Craft はタスク内での OS 別辞書定義をネイティブにサポートしています。

配列ではなくオブジェクトが定義されている場合、Craft は現在の OS（`windows`、`linux`、`macos`、または `default`）に基づいて実行コマンドを自動的に解決します。

```yaml
commands:
  open-api:
    windows: "swag.exe init --parseDependency --parseInternal"
    macos: "swag init --parseDependency --parseInternal"
    linux: "swag init --parseDependency --parseInternal"
    default: "swag init"

  clean:
    windows: "del /Q /S bin\\*"
    default: "rm -rf bin/*"
```

---

## 3. コマンド参照と合成

小さなコマンドを組み合わせて大きなタスクを構成することで、`.craft.yaml` 内の重複を大幅に削減できます。コマンド文字列の先頭に `$` を付けると、Craft は参照先のコマンドブロックを動的に解決して呼び出します。

```yaml
commands:
  # Atomic commands
  lint: "golangci-lint run ./..."
  test: "go test -v ./..."
  build-ui: "npm run build"

  # Composite command using the '$' operator
  ci-pipeline:
    - "$lint"
    - "$test"
    - "$build-ui"
    - "echo 'CI pipeline completed successfully!'"
```

これは `craft task lint` や `craft task test` を個別に呼び出すのと同等に動作しつつ、設定を DRY（Don't Repeat Yourself）に保ちます。

---

## 4. ビルドライフサイクルフック（ビルド前後）

`.craft.yaml` の専用 `scripts` ブロックを使うことで、ビルドパイプラインに直接フックを差し込めます。サポートされるライフサイクルフックは `pre_build`、`post_build`、`pre_run`、`post_run` です。これらのフックでは `commands` ブロックと同じマクロ機能および OS 別定義をすべてそのまま利用できます。

```yaml
scripts:
  pre_build:
    - "$open-api"
    - "echo 'Code generation completed.'"
  post_build:
    - "echo 'Build completed successfully!'"
  pre_run:
    - "echo 'Starting dev server...'"
```

### 実行フロー:

1. **依存関係の解決**: Craft が `toolchain` を準備し、`go mod tidy` を実行します。
2. **`pre_build` フック**: ビルド前スクリプト（コード生成、proto コンパイル等）を実行します。
3. **コンパイル**: Go コンパイラがバイナリをコンパイルします。
4. **ミニファイ**: HTML/JS/CSS アセットをミニファイします。
5. **`post_build` フック**: ビルド後スクリプト（アーカイブ作成、アップロード等）を実行します。

---

## 5. マクロと変数展開

`.craft.yaml` に定義されたコマンドでは、組み込みのマクロエンジンが自動的に利用できます。シェル依存の環境変数に頼る代わりに、実行前に `{MACRO}` 構文で文字列へ直接値が展開されます。

### 組み込みマクロ

- `{OS}` - ターゲット OS（例: `linux`、`windows`）。
- `{ARCH}` - ターゲットアーキテクチャ（例: `amd64`、`arm64`）。
- `{SRC_DIR}` - 設定で定義されたエントリーポイントディレクトリ。
- `{OUT_DIR}` - 設定で定義された出力先ディレクトリ。
- `{APP_NAME}` - アプリケーションのベース名。
- `{WORKSPACE_ROOT}` - プロジェクトのルートディレクトリ。
- `{TIMESTAMP}` - `YYYYMMDD_HHMM` 形式の現在時刻。
- `{GIT_COMMIT}` - 現在の Git コミットハッシュ。
- `{ARGS}` - CLI から渡された追加引数。

### 動的バイナリパス（`{APP_BIN_PATH}`）

Craft はコンパイルされたバイナリの出力先を正確に把握しています。`{APP_BIN_PATH}` マクロを使用すると、パスをハードコードせずに生成された実行ファイルを参照できます。

修飾子:

- `{APP_BIN_PATH:NOBUILD}`: パスを返しますが、タスク実行前の自動コンパイルを行わ**ない**よう指示します。
- `{APP_BIN_PATH:linux/amd64}`: 特定プラットフォーム向けのバイナリパスを取得します。

### カスタム変数（`envs`）

`commands.envs` 配下に独自のカスタム変数を定義できます。Craft はこれらを以下の 2 通りの方法で扱います。

1. **マクロとして:** コマンド内で `{KEY}` として直接参照できます。
2. **シェル環境変数として:** 起動される OS プロセスへネイティブに注入されます。これにより、シェルスクリプトや Node/Go アプリから `$KEY`（Linux/Mac）または `%KEY%`（Windows）として読み取れます。

```yaml
commands:
  envs:
    DB_USER: "admin"
    DB_HOST: "localhost:5432"

  migrate:
    db: "echo Migrating DB on {OS} for {DB_USER} at {DB_HOST}"
```

## 6. ウォッチモードでのバックグラウンドタスク

`craft dev` を使用している場合、タスクランナーは毎回のホットリロードサイクルでフックを自動的に発火させます。

1. ファイルが変更されると `pre_build` が実行されます。
2. バイナリが再コンパイルされます。
3. `post_build` が実行されます。
4. サーバーが再起動されます。

これは開発中の TailwindCSS コンパイルなどに適しています。

```yaml
scripts:
  pre_build:
    - "npx tailwindcss -i ./src/input.css -o ./assets/output.css"
```

---

## 7. タスクの実行

カスタムタスクは `craft task`（または短縮エイリアスの `craft t`）で実行します。

```bash
$ craft task lint
$ craft t migrate db --force
```

タスク名と一致する引数を `craft run` 経由で Go バイナリへ直接渡す場合は `--` を使用します。

```bash
# Executes the custom YAML task
$ craft task setup

# Compiles the project and passes "setup" to the Go binary
$ craft run -- setup
```

### クロスプラットフォームなシェル実行

内部では、ホスト OS のネイティブシェル（Windows では `cmd.exe /C`、Unix/macOS では `/bin/sh -c`）経由でコマンドが実行されます。そのため、`&&`、`||`、標準出力リダイレクト `>` などのネイティブ演算子を `.craft.yaml` の文字列内でそのまま利用できます。
