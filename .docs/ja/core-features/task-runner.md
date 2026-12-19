# タスクランナーとグローバルタスク

Craft は `.craft.yaml` の `commands:` 配下で設定するクロスプラットフォーム対応のタスクランナーを内蔵しています。場当たり的な Makefile やシェルスクリプトを、Linux・macOS・Windows 間で一貫した構文に置き換えられ、ローカル実行だけでなく `craft global` 経由で任意のディレクトリから呼び出すこともできます。

---

## 1. タスクの定義

`.craft.yaml` の `commands:` 配下にタスクを宣言します。Craft は 4 種類のタスク形式をサポートしています。

```yaml
commands:
  # 1. Single shell command
  seed: "go run ./cmd/seed"

  # 2. Sequential steps (aborts immediately on first non-zero exit)
  ci:
    - "go fmt ./..."
    - "go vet ./..."
    - "go test -race ./..."

  # 3. OS-specific command map (keys: windows, linux, darwin/macos, default)
  purge:
    windows: "del /Q /S bin\\*"
    darwin: "rm -rf bin/*"
    linux: "rm -rf bin/*"
    default: "rm -rf bin/*"

  # 4. Nested task groups
  migrate:
    db: "goose -dir ./migrations up {ARGS}"
    status: "goose -dir ./migrations status"
```

---

## 2. タスクの実行（`craft task` / `craft t`）

`craft task` または短縮エイリアスの `craft t` を使用します。

```bash
# List all tasks defined in .craft.yaml
craft task

# Run a top-level task
craft task seed
craft t seed

# Run a nested task and forward flags verbatim
craft task migrate db --force
craft t migrate db --force
```

### `craft run` および組み込みコマンドとの分離
- `craft task` は `commands:` 配下に宣言されたタスク**のみ**を実行します。未定義のタスク名は即座に非ゼロの終了コードで失敗し、Go ビルドをトリガーすることはありません。
- `craft run` は Go バイナリのコンパイルと実行を行います。`commands:` のエントリと一致する名前を誤って `craft run <task-name>` で実行した場合、Craft はこれを拒否し `craft task <name>`（`craft t <name>`）を使うよう案内します。同名の引数を Go バイナリに直接渡す場合は `--` でエスケープしてください（`craft run -- migrate`）。
- タスク名の後ろに指定されたフラグ（例: `--force`、`--port 8080`、`-v`）はすべて加工せずタスクへ転送されます。

---

## 3. タスク合成（`$`）

ステップの先頭に `$` を付けることで別のタスク（スペース区切りのネストされたタスクを含む）を再利用できます。循環参照や過度なネストは深さ 4 で拒否されます。

```yaml
commands:
  lint: "golangci-lint run ./..."
  test: "craft test -race ./..."
  migrate:
    db: "goose up"

  verify:
    - "$lint"
    - "$test"
    - "$migrate db"
```

---

## 4. 環境変数（`commands.envs`）

`commands.envs` 配下にタスク共通の環境変数を宣言できます。これらはすべてのタスクの OS 環境に注入される**と同時に**、`{VAR_NAME}` マクロとしても展開可能になります。

```yaml
commands:
  envs:
    DB_USER: "admin"
    MIGRATE_DIR: "./db/migrations"

  migrate: "goose -dir {MIGRATE_DIR} up --user $DB_USER"
```

---

## 5. マクロ

Craft はホストシェル（Unix では `sh -c`、Windows では `cmd /C`）へコマンド文字列を渡す前に、`{MACRO}` プレースホルダを展開します。`commands.envs` のユーザー変数は組み込みマクロより優先されます。

| マクロ | 値 |
| :--- | :--- |
| `{OS}` | ホストの `runtime.GOOS`（`linux`、`darwin`、`windows`） |
| `{ARCH}` | ホストの `runtime.GOARCH`（`amd64`、`arm64` 等） |
| `{SRC_DIR}` | プロジェクトの `entry_point` |
| `{OUT_DIR}` | プロジェクトの `output_dir` |
| `{APP_NAME}` | プロジェクトの `name` |
| `{WORKSPACE_ROOT}` | 対象プロジェクトのルートディレクトリ（スラッシュ区切り） |
| `{CALLER_DIR}` | ユーザーが `craft task` を呼び出したディレクトリ（`CRAFT_CALLER_DIR` としてもエクスポート） |
| `{TIMESTAMP}` | 現在時刻（`YYYYMMDD_HHMM`） |
| `{GIT_COMMIT}` | 対象プロジェクトルートにおける短縮 `HEAD` コミットハッシュ（記述がある場合のみ遅延評価） |
| `{ARGS}` | タスク名の後ろに渡された引数・フラグ（そのまま転送） |

> [!NOTE]
> - 単一文字列タスクで `{ARGS}` が省略されている場合、CLI 引数はコマンド末尾に自動追加されます。
> - 複合ステップ配列では、明示的に `{ARGS}` を含むステップにのみ CLI 引数が渡されます。
> - `{ARGS}` の値は絶対パスへ自動書き換えされることは**ない**ため、フラグや URL がそのまま保持されます。

### `{APP_BIN_PATH}` マクロ
OS を問わずプロジェクトバイナリのパスをクリーンに解決します。
- `{APP_BIN_PATH}` — 現在のターゲットを先にコンパイルしてからバイナリパスへ置換します。
- `{APP_BIN_PATH:NOBUILD}` — ビルドを発生させずにバイナリパスへ置換します。
- `{APP_BIN_PATH:linux/amd64}` または `{APP_BIN_PATH:NOBUILD:windows/amd64}` — 特定プラットフォームターゲットのパスを解決します。

---

## 6. グローバルタスク（`craft global` および `craft task -g`）

Craft プロジェクトを一度登録しておけば、`.craft.yaml` のないディレクトリを含む**任意のディレクトリ**からそのタスクを実行できます。対象プロジェクト自身の `.craft.yaml` が常に唯一の信頼できる情報源（Single Source of Truth）であり、Craft がタスク定義をキャッシュ・複製することはありません。

### プロジェクトの登録と管理

```bash
# Run from inside a Craft project directory (must contain .craft.yaml)
craft global add                  # Uses .craft.yaml 'name:' or folder basename
craft global add my-tools         # Register under an explicit alias
craft global add my-tools --force # Rename an already registered directory

# List all registered projects with ok/missing status
craft global ls

# Inspect tasks for all registered projects matching a name
craft global ls my-tools

# Unregister without touching files on disk
craft global rm my-tools
craft global rm --path /path/to/project

# Remove all missing/deleted entries at once
craft global prune
```

レジストリのメタデータは `~/.craft/projects.yaml`（バージョン管理されたリストスキーマ、アトミック書き込み）に保存されます。

### グローバルタスクの実行

`-g` / `--project`（および必要に応じて `--path`）をタスク名の**前に**指定します。

```bash
# List tasks of a registered global project
craft t -g my-tools

# Run a task from any directory and forward arguments/flags verbatim
craft task --project my-tools mdview README.md
craft t -g my-tools mdview --md-view README.md --port 8080

# Disambiguate when two registered projects share the same name
craft t -g craft --path /home/user/work/craft docs
```

### 実行コンテキストの保証
`craft task -g <project> <task>` の実行時、以下が保証されます。
1. **作業ディレクトリ（`cmd.Dir`）** は常に**対象プロジェクトのルート**に設定されるため、相対パスのスクリプト、仮想環境（`uv`）、`.env` ファイルが確実に解決されます。
2. **`CRAFT_CALLER_DIR`**（および `{CALLER_DIR}`）には Craft を呼び出したディレクトリが設定されるため、スクリプトから呼び出し元基準のファイルを明示的に参照できます。
3. **ツールチェーンと環境変数**は呼び出し元ディレクトリではなく、**対象プロジェクトの** `.craft.yaml` から厳密に解決されます。
4. **プロジェクト名の重複**:
   - 対話型端末（TTY）では、各プロジェクトのパスと `ok`/`missing` ステータスを表示するキーボードピッカー（`↑`/`↓` または `j`/`k`、`Enter` で確定、`Esc`/`Ctrl+C` でキャンセル）が開きます。
   - 非 TTY 環境（パイプ、CI、`< /dev/null`）では入力待ちでハングすることなく、すべての候補パスと `--path` の指定ヒントを出力して非ゼロで終了します。

---

## 7. ビルド・実行ライフサイクルフック（`scripts`）

`scripts:` ブロックを使って `craft build`、`craft run`、`craft irun`、`craft dev` にタスクをフックできます。

```yaml
scripts:
  pre_build:
    - "craft gen"
  post_build:
    - "echo 'Artifacts ready in {OUT_DIR}'"
  pre_run:
    - "echo 'Starting {APP_NAME}'"
  post_run:
    - "echo 'Stopped {APP_NAME}'"
```

**`craft build` での実行順序:**
1. `pre_build`
2. アセットミニファイ（`minify.enabled: true` の場合）
3. コンパイル（有効時は `auto_install` リトライ込み）
4. `post_build`（全ターゲットが成功した場合のみ実行）

`craft dev` でも毎回のリロードサイクルで `pre_build` と `post_build` が実行されます。
