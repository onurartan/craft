# 設定ガイド（`.craft.yaml`）

`.craft.yaml` は Craft プロジェクトにおける単一の設定ファイルです。すべてのフィールドに妥当なデフォルト値が用意されているため、プロジェクト固有の差分だけを宣言すれば機能します。

---

## 完全なスキーマ例

```yaml
# Metadata & Layout
name: "my-api"
toolchain: "go1.25.0"
version: "file:.version"
version_pkg: "main.Version"
entry_point: "./cmd/api"
output_dir: "bin"

# Target Platforms
build_all: false
exact_name: true
platforms:
  - "current"

# Build Flags & Optimization
auto_install: true
strip_debug: true
trimpath: true
cgo_enabled: false
race: false
tags: ["prod"]
build_flags:
  - "-buildvcs=false"

# Build Profiles (craft build -P <name>)
profiles:
  release:
    output_dir: "dist/release"
    build_all: true
    exact_name: false
    tags: ["release"]
    build_flags:
      - "-buildvcs=false"

# Hot-Reload Watcher (craft dev)
dev:
  watch:
    delay_ms: 500
    include_exts: ["go", "html", "tpl", "env", "yaml"]
    exclude_dirs: ["bin", "tmp", "vendor", "node_modules", ".git", "testdata"]
    exclude_files: [".craft.yaml", ".version"]

# Asset Minification
minify:
  enabled: false
  extensions: [".html", ".css", ".js", ".json", ".svg"]
  dirs: ["public"]

# Lifecycle Hooks
scripts:
  pre_build:
    - "craft gen"
  post_build:
    - "echo 'Build complete for {APP_NAME}'"
  pre_run:
    - "echo 'Starting {APP_NAME}...'"

# Task Runner (craft task <name> / craft t <name>)
commands:
  envs:
    DB_HOST: "localhost:5432"
  lint: "golangci-lint run ./..."
  migrate:
    db: "{APP_BIN_PATH:NOBUILD} migrate --host {DB_HOST} {ARGS}"
  ci:
    - "$lint"
    - "craft check"
```

---

## フィールドリファレンス

### 1. メタデータ・ツールチェーン・パス

| フィールド | 型 | デフォルト | 説明 |
| :--- | :--- | :--- | :--- |
| `name` | `string` | `"craft-app"` | 出力バイナリのベース名。ビルドに必須。 |
| `toolchain` | `string` | `""` | 明示的なパッチバージョンを含む固定 Go バージョン（例: `go1.25.0` または `1.25.0`）。空の場合はシステム Go を使用。 |
| `entry_point` | `string` | `"."` | `main` パッケージのパス（`"."` または `"./cmd/api"`）。`./` のない相対ディレクトリは自動正規化される。 |
| `output_dir` | `string` | `"bin"` | コンパイル済み成果物の出力先ディレクトリ。 |
| `auto_install` | `bool` | `true` | モジュール不足または `go.sum` エントリ不足でビルドが失敗した際、`go mod tidy` を 1 回実行してリトライする。 |

---

### 2. バージョニングと LDFLAGS 埋め込み

| フィールド | 型 | デフォルト | 説明 |
| :--- | :--- | :--- | :--- |
| `version` | `string` | `"1.0.0"` | 静的文字列、`file:<path>`、`file:<path>\|<key.path>`、または `in_go:<pkg>.<Var>`。 |
| `version_pkg` | `string` | `""` | `-ldflags -X` 埋め込み先の Go シンボルパス（例: `main.Version`）。あわせて `<version_pkg>_Date` も埋め込まれる。 |

**サポートされる `version` 抽出方式:**
- **静的文字列:** `"1.0.0"`
- **プレーンテキストファイル:** `"file:.version"`（ファイル内容を読み取り前後の空白をトリム）
- **JSON / YAML キー:** `"file:package.json|version"` または `"file:meta.yaml|app.release.version"`
- **Go AST 解析:** `"in_go:./pkg/version.AppVersion"`（コンパイルせずに `const` または `var` の文字列リテラルを読み取り）

---

### 3. ターゲットプラットフォーム

| フィールド | 型 | デフォルト | 説明 |
| :--- | :--- | :--- | :--- |
| `build_all` | `bool` | `false` | `linux/amd64`、`linux/arm64`、`windows/amd64`、`darwin/amd64`、`darwin/arm64` 向けに並行コンパイルする。 |
| `platforms` | `[]string` | `["current"]` | `os/arch` ターゲットの明示リスト（`"current"` はホストの `GOOS/GOARCH` に解決）。`build_all: true` 時は無視される。 |
| `exact_name` | `bool` | `false` | マルチターゲットビルド時でも `-<os>-<arch>` サフィックスを省略する（Windows では引き続き `.exe` が付与される）。 |

---

### 4. コンパイラフラグと最適化

| フィールド | 型 | デフォルト | 説明 |
| :--- | :--- | :--- | :--- |
| `strip_debug` | `bool` | `true` | `-ldflags` に `-s -w` を追加し、シンボルテーブルと DWARF デバッグ情報を除去する。 |
| `trimpath` | `bool` | `true` | `-trimpath` を渡し、バイナリからホストのファイルシステムパスを除去する。 |
| `cgo_enabled` | `bool` | `false` | `true` のとき `CGO_ENABLED=1`、`false` のとき `0` を設定。`-race`、`-msan`、`-asan` が有効な場合は自動的に `1` が強制される。 |
| `race` | `bool` | `false` | `-race` を渡す（自動的に CGO を有効化）。 |
| `tags` | `[]string` | `[]` | `-tags` にマージされる Go ビルドタグ。 |
| `build_flags` | `[]string` | `[]` | 追加のネイティブ `go build` フラグ（例: `["-buildvcs=false", "-gcflags=-N -l"]`）。Craft デフォルトと適切にマージされる。 |

---

### 5. ビルドプロファイル（`profiles`）

`craft build -P <name>` または `craft run -P <name>` で選択された際、ベースフィールドを上書きします。

| プロファイルフィールド | 型 | 挙動 |
| :--- | :--- | :--- |
| `name` | `string` | 空でない場合、バイナリ名を上書き。 |
| `output_dir` | `string` | 空でない場合、出力先ディレクトリを上書き。 |
| `build_all` | `bool` | `true` の場合、全マトリクスビルドを有効化。 |
| `platforms` | `[]string` | 空でない場合、`platforms` を上書き。 |
| `exact_name` | `bool` | `true` の場合、`exact_name` を有効化。 |
| `tags` | `[]string` | ベースの `tags` にプロファイルのタグを追記。 |
| `build_flags` | `[]string` | ベースの `build_flags` にプロファイルのフラグを追記。 |

---

### 6. 開発用ウォッチャー（`dev.watch`）

| フィールド | 型 | デフォルト | 説明 |
| :--- | :--- | :--- | :--- |
| `delay_ms` | `int` | `500` | ファイル変更後に再ビルドを開始するまでのデバウンス待機時間（ミリ秒）。 |
| `include_exts` | `[]string` | `["go","html","tpl","env","yaml"]` | 再ビルドをトリガーするファイル拡張子（先頭のドットは任意）。 |
| `exclude_dirs` | `[]string` | `["bin","tmp","vendor","node_modules",".git","assets","testdata"]` | ウォッチャーがスキップするディレクトリ名または相対パス。 |
| `exclude_files` | `[]string` | `[".craft.yaml"]` | ウォッチャーが無視するファイル名またはサフィックス。 |

---

### 7. アセットミニファイア（`minify`）

| フィールド | 型 | デフォルト | 説明 |
| :--- | :--- | :--- | :--- |
| `enabled` | `bool` | `false` | コンパイル前のミニファイ処理を有効化する。 |
| `dirs` | `[]string` | `[]` | `<dir>_min` へミラーリングするソースディレクトリ一覧。 |
| `extensions` | `[]string` | `[".html",".css",".js",".json",".svg"]` | 圧縮対象のファイル拡張子。`dirs` 内のそれ以外のファイルは `io.Copy` でそのままストリーミングコピーされる。 |

---

### 8. ライフサイクルフック（`scripts`）とカスタムタスク（`commands`）

- **`scripts`**: `pre_build`、`post_build`、`pre_run`、`post_run` をサポートします。各フックには任意の有効なタスク形式（文字列、ステップ配列、OS マップ、`$` 参照）を指定できます。
- **`commands`**: `craft task <name>` / `craft t <name>`（およびグローバル実行 `craft task -g <project> <name>`）で実行するユーザー定義タスクです。詳細な構文、マクロ、グローバルタスクについては [タスクランナーガイド](#core-features/task-runner) を参照してください。

---

## 関連ガイド

- [CLI リファレンス](#cli-reference) — フラグによる上書きとコマンドの使い方。
- [タスクランナーガイド](#core-features/task-runner) — タスク、マクロ、フック、`craft global`。
- [ツールチェーン分離](#core-features/toolchain) — Go バージョンの固定と検証。
