# プロジェクトのスキャフォールディングと初期化

Craft で `.craft.yaml` をセットアップする方法は 2 つあります。組み込みテンプレートから新規プロジェクトを作成する（`craft create`）か、既存の Go コードベースへ導入する（`craft init`）方法です。

---

## 新規プロジェクトの作成（`craft create`）

対話型ウィザードを起動します。

```bash
craft create
```

以下の項目を対話的に指定します。
1. **プロジェクトタイプ**:
   - **REST API Server** — ルーティングと設定を備えた Fiber または Gin スターター
   - **CLI Tool** — ルートコマンドとサブコマンドのボイラープレートを備えた Cobra CLI スターター
2. **モジュール / プロジェクト名**（例: `my-api`）
3. **出力先ディレクトリ**（デフォルト: `./<project-name>`）

Craft は組み込みテンプレートを展開し、`go mod init` と `go mod tidy` を実行して、新しいディレクトリ向けに構成された `.craft.yaml` を書き出します。どのプロンプトでも `Ctrl+C` でクリーンにキャンセルできます。

---

## 既存プロジェクトへの導入（`craft init`）

既存の Go プロジェクトのルートディレクトリで `craft init` を実行します。

```bash
craft init            # Auto-detect name from go.mod or directory name
craft init my-binary  # Specify output binary name explicitly
```

`craft init` の処理内容:
1. `go.mod` の `module` 行からプロジェクト名を検出します（見つからない場合はカレントディレクトリ名にフォールバック）。
2. ルートの `main.go` または `cmd/<name>/main.go` を探索して `entry_point`（`.` または `./cmd/<name>`）を設定します。
3. ローカルの Go バージョン（`-X:nodwarf5` などの `GOEXPERIMENT` サフィックスを除去）を検出して `toolchain` を設定します。
4. `.craft.yaml` および存在しない場合はデフォルトの `.version` ファイル（`0.1.0`）を書き出します。

### 既存設定の修復（`craft init fix`）

古い `.craft.yaml` に `commands:` セクションが存在しない場合、既存の設定やコメントを上書きせずに安全にスターターブロックを追記できます。

```bash
craft init fix
```
