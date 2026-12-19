# アーキテクチャ概要

Craft はネイティブの `go` ツールチェーンを置き換えるのではなく、ラップする単一バイナリの Go CLI です。すべてのプロジェクト動作は `.craft.yaml` を起点とし、任意のプロファイルと CLI フラグをマージしたうえで、分離された Go サブプロセスへ渡されます。

---

## 高レベルの実行フロー

```mermaid
graph TD
    A["CLI 呼び出し"] --> B["Cobra ルーター & ネイティブ Go フラグ抽出"]
    B --> C[".craft.yaml + プロファイル + CLI 上書きの読み込み"]
    C --> D["ツールチェーンリゾルバー"]
    D --> D1["go.work / go.mod の検証"]
    D --> D2["分離環境の構築 (GOTOOLCHAIN=local, GOROOT, PATH)"]
    D2 --> E{"コマンドエンジン"}

    E -->|craft build| F["並行マルチターゲットビルダー"]
    E -->|craft run| G["実行エンジン + 成果物分離"]
    E -->|craft dev| H["fsnotify ウォッチャー + デバウンサー"]
    E -->|craft task / global| I["タスクランナー + グローバルレジストリ"]
    E -->|craft go / test / install| J["Go ツールチェーンラッパー"]
```

---

## 設定の優先順位

ビルドコマンドの実行時、CI パイプラインが `.craft.yaml` を変更せずにローカルのデフォルト設定を上書きできるよう、設定は以下の厳密な優先順位でマージされます。

1. **CLI フラグ**（最優先。例: `--out dist`、`-buildvcs=false`、`-- -v`）
2. **ビルドプロファイル**（`craft build -P release`）
3. **プロジェクトの `.craft.yaml`**
4. **組み込みデフォルト値**（最低優先）

---

## コアサブシステム

### 1. ツールチェーンリゾルバーと分離（`toolchain.go`）
Craft が起動するすべての `go` サブプロセスは単一のリゾルバー（`ResolveToolchain`）を通過します。
- 固定バージョンを正規化します（`go1.25.0` のように明示的なパッチバージョンが必須です）。
- `go.work`（`GOWORK=off` の場合を除く）と `entry_point` を起点とする最も近い `go.mod` を検査し、`.craft.yaml` で固定されたバージョンより新しい Go を要求している場合は即座に失敗させます。
- 未インストールのツールチェーンは、バージョン単位のクロスプラットフォームファイルロック（Unix では `flock`、Windows では `LockFileEx`）のもとでダウンロードし、公式 `go.dev` の SHA-256 チェックサムを検証したうえで、同一ファイルシステム上に安全に展開します。さらに空の一時ディレクトリで `GOTOOLCHAIN=local` を指定して `go version` を検証し、完了マーカーを書き込んでから `~/.craft/toolchains/<version>` へアトミックに移動します。
- `GOTOOLCHAIN=local`、`GOROOT`、および先頭に `<toolchainDir>/bin` を追加した `PATH` を設定し、`<toolchainDir>/bin/go` を直接呼び出します。

### 2. ビルダーエンジン（`builder.go`）
- `platforms` または `build_all` のターゲットを解決し、決定的な順序を維持しつつ並行コンパイルを行います。
- Craft のデフォルト設定（`-trimpath`、`-s -w`、`-X` バージョン埋め込み、`tags`）を `build_flags` および CLI のネイティブ `go build` フラグとマージします（`all=-N` のようなパターン付き `-ldflags` を保持し、`-C` を先頭に配置し、`-race`/`-msan`/`-asan` 指定時は `CGO_ENABLED=1` を有効化します）。
- `craft run` では、有効な Go ビルドフラグを `craft build` と比較します。フラグが一致する場合は `./bin/<app>` を再利用し、異なる場合（`-race` など）は `./.craft/bin/<app>` にバイナリを分離出力することで、プロダクション用バイナリの上書きを防ぎます。
- `auto_install: true` の場合、モジュール不足や `go.sum` エントリ不足でコンパイルが失敗すると `go mod tidy` を 1 回実行してリトライします。

### 3. タスクランナーとグローバルレジストリ（`task_runner.go`、`global.go`）
- `craft task`（エイリアス `craft t`）経由で `commands:` 配下のタスクを実行します。文字列、順次実行配列、ネストされたタスクグループ、OS 別マップ、`$` タスク参照（深さ上限 4）、マクロ（`{OS}`、`{ARCH}`、`{WORKSPACE_ROOT}`、`{CALLER_DIR}`、`{APP_BIN_PATH}`、`{ARGS}`）、および `commands.envs` をサポートします。
- `craft global` は `~/.craft/projects.yaml`（一時ファイル + `os.Rename` でアトミックに書き込まれるバージョン付きリストスキーマ）を管理し、任意のディレクトリから `craft task -g <project>` でタスクを実行できるようにします。対象プロジェクト自身の `.craft.yaml` が常に唯一の信頼できる情報源（Single Source of Truth）であり、タスクは `cmd.Dir` に対象プロジェクトルートを、`CRAFT_CALLER_DIR` に呼び出し元の作業ディレクトリを設定して実行されます。

### 4. ホットリロードウォッチャー（`watcher.go`）
- `fsnotify` を使用し、`filepath.WalkDir` による再帰的なディレクトリ検出と、新規作成サブディレクトリの動的監視を行います。
- IDE による短時間の連続保存をデバウンス（`delay_ms`、デフォルト 500 ms）し、`pre_build` / `post_build` フックを発火させ、OS の一時ファイルへコンパイルします。再ビルド時および `SIGINT`/`SIGTERM` 受信時には、実行中の子プロセスと一時バイナリを確実にクリーンアップします。

### 5. アセットミニファイアとインラインスクリプト（`minifier.go`、`tools.go`）
- **ミニファイア**: `tdewolff/minify/v2` を用いて設定済みの Web アセットを `<dir>_min` へ圧縮出力し、ミニファイ対象外のファイルは `io.Copy` でストリーミングコピーすることでメモリ使用量を一定に保ちます。
- **インラインスクリプト**: `craft run --script <file.go>` は正規化パスとコンテンツの SHA-256 ハッシュごとに分離されたモジュールを `~/.craft/script-cache/` 配下にキャッシュし、内容が変更されたときのみ `go mod tidy` を実行します。24 時間以上経過したキャッシュは受動的に期限切れ削除されます。

---

## 出力ストリームの規約

Craft はパイプやスクリプトと安全に組み合わせられるよう、診断出力とプログラム出力を分離しています。
- **Craft のステータス、警告、エラー、および `craft run` / `craft global` / `craft doctor` のメッセージ**は `stderr` に出力されます（TTY 判定および `NO_COLOR` を尊重）。
- **アプリケーションおよびタスクの出力**は加工せずそのまま `stdout` / `stderr` に流されます。
