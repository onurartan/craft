# はじめに

Craft は Go プロジェクト向けの宣言的なビルドツール兼タスクランナーです。標準の Go ツールチェーンを単一の `.craft.yaml` ファイルでラップし、Linux・macOS・Windows 間で Go バージョンの固定、クロスコンパイル、ホットリロード、プロジェクトタスクの実行を一貫して行えるようにします。

---

## 前提条件

- ローカル環境に Go がインストールされていること（Craft 自体のインストールに必要）
- `GOBIN` が `PATH` に通っていること（デフォルト: Linux/macOS は `~/go/bin`、Windows は `%USERPROFILE%\go\bin`）

---

## インストール

`go install` で最新リリースをインストールします。

```bash
go install github.com/onurartan/craft@latest
```

インストールを確認し、環境を診断します。

```bash
craft --version
craft doctor
```

---

## 方法 1: 新規プロジェクトを作成する

対話型のスキャフォールディングコマンドを使って新しい Go リポジトリを作成します。

```bash
craft create
```

テンプレート（Fiber REST API、Gin REST API、または Cobra CLI）、モジュール名、出力先ディレクトリを指定すると、`go.mod` の初期化、依存関係の取得、初期 `.craft.yaml` の生成が自動で行われます。

---

## 方法 2: 既存プロジェクトに Craft を導入する

既存の Go プロジェクトのルートディレクトリで以下を実行します。

```bash
craft init
```

Craft は `go.mod` を読み取り、`main` パッケージのエントリーポイント（`.` または `./cmd/<name>`）とローカルの Go バージョンを検出し、`.craft.yaml` と `.version` を生成します。

---

## 日常の基本ワークフロー

### 1. ビルドと実行

```bash
# Compile configured targets (accepts native 'go build' flags)
craft build
craft build -buildvcs=false -gcflags="-N -l"

# Build and run the project binary for the current host
craft run
craft run -- --port 8080

# Run with different build flags without overwriting ./bin/<app>
# (automatically writes to ./.craft/bin/<app>)
craft run -race -- --port 8080

# Execute an already-built binary without recompiling
craft irun --port 8080
```

> [!NOTE]
> `craft run` は簡潔なステータス行（`Building`、`Finished`、`Running`）を `stderr` に出力するため、アプリケーションの `stdout` が汚れず、パイプやリダイレクトと安全に組み合わせられます。

### 2. ホットリロード開発

```bash
craft dev
craft dev -race -- --port 8080
```

`craft dev` は設定された拡張子のファイル（新しく作成されたサブディレクトリを含む）を監視し、`pre_build` / `post_build` フックを実行したうえで一時バイナリへコンパイルし、ファイル変更時にプロセスを再起動します。

### 3. カスタムタスクの実行（ローカル・グローバル）

`.craft.yaml` の `commands:` 配下に再利用可能なコマンドを定義し、`craft task`（またはエイリアスの `craft t`）で実行します。

```bash
# List tasks defined in the current project
craft task

# Run a task and forward flags verbatim
craft t migrate db --force

# Register a project globally and run its tasks from any directory
craft global add
craft t -g my-app migrate db --force
```

### 4. 検証・同期・クリーンアップ

```bash
# Run go fmt, go vet, and go test sequentially
craft check

# Add, remove, or sync dependencies with registry aliases (gh:, gl:, x:, in:)
craft add gh:gofiber/fiber/v2
craft sync

# Run any native Go command with your project's pinned toolchain
craft go env GOVERSION

# Remove build outputs and temporary dev binaries
craft clean
```

---

## 次のステップ

- [設定ガイド](#configuration) — `.craft.yaml` の全スキーマ、ビルドプロファイル、バージョン埋め込み。
- [CLI リファレンス](#cli-reference) — 全コマンド、フラグ、終了挙動。
- [ツールチェーン分離](#core-features/toolchain) — プロジェクト単位の Go バージョン固定、SHA-256 検証、`go.mod`/`go.work` チェック。
- [タスクランナー](#core-features/task-runner) — マクロ、`$` によるタスク合成、ライフサイクルフック、グローバルタスク。
- [変更履歴](#changelog) — `v1.0.0` での変更点。
