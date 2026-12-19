# 変更履歴

**Craft** の主要な変更点をすべて記載しています。Craft は [Semantic Versioning](https://semver.org/) に従います。

---

## v1.0.0 — 安定版リリース

Craft はベータ版（`v1.0.0-beta` / `v1.0.1-beta`）から正式に初のプロダクション向け安定版リリースへ移行しました。このリリースでは、タスク実行まわりの設計上の曖昧さを解消し、ネイティブの `go` フラグ・コマンドとの完全互換性を追加するとともに、ツールチェーン・ウォッチャー・ミニファイア全体におけるパフォーマンス、並行性、信頼性のボトルネックを修正しています。

### 破壊的変更

* **`craft run` と `craft task`（`craft t`）の明確な分離**:
  * **`craft run [go-build-flags...] [-- app-args...]`** は、Go プロジェクトのコンパイルおよび実行（および `craft run --script <file.go>` によるインラインスクリプト実行）専用となりました。
  * **`craft task <name> [args...]`**（短縮エイリアス **`craft t`**）は、`.craft.yaml` の `commands:` 配下に定義されたユーザー定義タスクの実行専用となりました。引数なしで `craft task` / `craft t` を実行すると利用可能なタスク一覧を表示し、未定義のタスク名を指定した場合はビルドを行わず非ゼロの終了コードで終了します。
  * `<task>` が `commands:` のエントリと一致する場合（かつ `--` 以降でエスケープされていない場合）、`craft run <task>` はタスクを実行せず、`error: 'craft run <name>' has been removed. Use 'craft task <name>' (or 'craft t <name>') instead.` を stderr に出力して非ゼロで終了します。同名の引数を Go バイナリに直接渡す場合は `craft run -- <arg>` を使用してください。
  * Craft の CLI 名前空間をクリーンかつ衝突のない状態に保つため、非推奨となっていたトップレベルのカスタムタスクエイリアス（`craft <custom-task>`）を削除しました。

### `craft run` の出力と成果物の保護

* **Cargo スタイルの最小限な出力**: `craft run` からバナー、`INFO Orchestrating...`、`# Spawning Process:` の出力を削除しました。ステータス行（`Building`、`Finished`、`Running`）はプロジェクト相対パス（`./bin/<app>` または `./.craft/bin/<app>`）付きで `stderr` に出力され、`NO_COLOR` および TTY 判定に完全対応するため、アプリケーションの `stdout` に一切干渉しません。
* **成果物の自動分離**: `craft run` は有効な Go ビルドフラグを `craft build` の設定と比較します。フラグが完全一致する場合は `./bin/<app-name>` を再利用し、`-race` や `-gcflags` など実行固有のフラグが異なる場合は `./.craft/bin/<app-name>` に出力することで、`./bin/` 配下のプロダクション用成果物がデバッグ/レース検出用バイナリで上書きされないようにしました。

### グローバルプロジェクトタスク（`craft global` および `craft task -g`）

* **グローバルプロジェクトレジストリ（`~/.craft/projects.yaml`）**: `craft global add [name] [--force]`、`craft global ls [name]`、`craft global rm [name] [--path <path>]`、`craft global prune` により、任意のディレクトリから登録済み Craft プロジェクトを管理できます。バージョン管理されたリスト形式スキーマを採用し、アトミックな書き込み、シンボリックリンクを考慮したパス重複排除、同名プロジェクトの複数登録をサポートします。
* **任意のディレクトリからのタスク実行**: ローカルに `.craft.yaml` がなくても、`craft task -g <name> <task> [args...]`（または `craft t --project <name> [--path <path>] ...`）で登録済みプロジェクトのタスクを実行できます。コマンドは `cmd.Dir` に対象プロジェクトのルートを設定して実行され、`CRAFT_CALLER_DIR` / `{CALLER_DIR}` をエクスポートし、対象プロジェクトに固定されたツールチェーンを使用します。プロジェクト名が重複している場合、TTY 端末では対話型ピッカーを開き、非 TTY/CI 環境では候補パスと `--path` の指定方法を提示して終了します。

### ツールチェーン分離とセキュリティ強化

* **厳格なサブプロセス分離**: Craft が起動するすべての `go` サブプロセスは単一の環境ビルダーを経由するようになりました。固定された `<toolchainDir>/bin/go` を直接呼び出し、`GOTOOLCHAIN=local` を強制、`GOROOT` を上書き、`<toolchainDir>/bin` を `PATH` の先頭に追加し、`GOPATH == GOROOT` の場合は警告を出します。
* **公式 SHA-256 検証と安全な展開**: 展開前に公式 `go.dev` リリースの SHA-256 チェックサムを検証します。`tar.gz` および `zip` の展開では先頭の `go/` ディレクトリを除去し、Unix の実行権限（`+x`）を保持しつつ、パストラバーサル（`..`）、絶対パス、Windows ドライブパス、ハードリンク、および直接・連鎖シンボリックリンクによるディレクトリ脱出を拒否します。
* **クロスプラットフォームロックとアトミックインストール**: 同一バージョンに対する同時ダウンロードをバージョン単位のファイルロック（Unix では `flock`、Windows では `LockFileEx`）とダブルチェックロックで直列化し、同一ファイルシステム上でのステージング、空の一時ディレクトリでの分離された `go version` 検証、`.craft-toolchain-ok` 完了マーカーの書き込み、およびアトミックな `os.Rename` を行います。
* **バージョン検証と `go.mod`/`go.work` チェック**: 明示的なパッチバージョン指定（例: `go1.25.0`）を必須とし、`go.work`（`GOWORK=off` の場合を除く）と `entry_point` から最も近い `go.mod` を検査して、`.craft.yaml` の固定バージョンより新しい Go を要求している場合は明確なエラーで失敗します。
* **強化された `craft doctor` マトリクス**: `System Go`、`Craft Toolchain`、`go.mod`、`go.work`、有効な `GOTOOLCHAIN`/`GOROOT`/`GOPATH`、不一致警告、および `GODEBUG=toolchaintrace=1` のトレースヒントを表示します。

### ネイティブ Go との完全互換性

* **あらゆる場面でのネイティブ `go build` フラグ対応**: `craft build`、`craft dev`、およびデフォルトの `craft` ビルドで、標準の `go build` フラグをコマンドラインから直接受け取れるようになりました（`-buildvcs=false`、`-race`、`-msan`、`-asan`、`-gcflags`、`-ldflags`、`-asmflags`、`-buildmode`、`-cover`、`-covermode`、`-coverpkg`、`-mod`、`-modfile`、`-overlay`、`-pgo`、`-pkgdir`、`-tags`、`-toolexec`、`-trimpath`、`-a`、`-x`、`-work`、`-json`、`-linkshared`、`-modcacherw`、`-C` を含む）。
* **`--` パススルーとエントリーポイント上書き**: `-v`、`-n`、`-p`、`-o` など Craft の短縮フラグと重複する 1 文字フラグを含む任意の Go フラグを `craft build -- <go flags...>` で渡せます。エントリーポイントの直接指定（`craft build ./cmd/api`）にも対応しました。
* **スマートなフラグマージ**: ユーザー指定の `-ldflags` と `-tags` を Craft のデフォルト設定（`-s -w` やバージョン埋め込みなど）と適切にマージします。パターン付き `-ldflags`（`all=-N` など）はそのまま保持され、Go の要件どおり `-C` を先頭に配置し、`-race`/`-msan`/`-asan` 指定時は自動的に `CGO_ENABLED=1` を有効にします。
* **`.craft.yaml` での永続的な `build_flags`**: デフォルトまたはプロファイル単位の `build_flags`（およびプロファイル単位の `tags`）を `.craft.yaml` に直接記述できるようになりました。
* **新設 `craft go [args...]` パススルー**: プロジェクトに固定された Craft ツールチェーンを使って、任意のネイティブ `go` サブコマンド（`env`、`mod`、`work`、`list`、`doc`、`tool`、`fix`、`run` など）を直接実行できます。
* **ツールチェーンラッパーでのフラグ転送**: `craft install`、`craft tidy`、`craft add`、`craft test`、`craft fmt`、`craft vet`、`craft gen` がネイティブ Go フラグをパッケージ名や未知の Cobra フラグとして誤認せず、正しく転送するようになりました。`craft test` は `-v`、`-json`、または `-bench` 指定時に出力をリアルタイムにストリーミングします。

### バグ修正（ベータ版からの解消）

* **`craft task` のネストされたタスク**: ネストされたタスクグループ（例: `craft task migrate db --force`）がタスクツリーを辿らず `No command defined for OS` で失敗する不具合を修正しました。
* **タスクの引数とフラグ**: カスタムタスクに渡されたフラグ（例: `craft task migrate db --force`）が Cobra のフラグパーサーに拒否される問題を修正しました。
* **非ゼロ終了コードとエラー表示の確実化**:
  * Cobra やコマンドのエラー発生時にエラーメッセージを出力せずステータス `1` でサイレント終了する不具合を修正しました。
  * いずれかのターゲットでコンパイルに失敗した場合、`craft build` が非ゼロの終了コードを返し、`post_build` フックをスキップするようになりました。
  * 子プロセスの終了コードを正確に反映するようになりました。
* **`auto_install` の動作修正**: 不足モジュールや `go.sum` エントリ不足によるコンパイル失敗時に、ビルドおよび `craft dev` が `go mod tidy` を自動実行して 1 回だけリトライするよう `auto_install` を配線しました。
* **ツールチェーンマネージャーの修正**:
  * マルチプラットフォームビルド時に `InstallToolchain` が並行起動される競合状態を修正しました。
  * `--no-cache` 未指定時にも `InstallToolchain` がキャッシュ済みアーカイブを削除してしまう問題と、停止済みスピナーに対して展開が走る問題を修正しました。
  * ステージングディレクトリによるクラッシュセーフな展開を導入し、`untar` に親ディレクトリ作成、`O_TRUNC`、安全なシンボリックリンク処理を追加しました。
  * 接続ハングを防ぐため、`go.dev` API およびアーカイブダウンロードに HTTP タイムアウトを追加しました。
  * Windows での大文字・小文字を区別しない `PATH`/`GOROOT` 環境変数の置換処理を修正しました。
* **ホットリロード（`craft dev`）の修正**:
  * ドキュメントどおり、毎回のリロードサイクルで `pre_build` / `post_build` ライフサイクルフックが実行されるよう接続しました。
  * `craft dev` を再起動せずに新規作成されたサブディレクトリを動的に監視するようになりました。
  * デバウンスタイマーのゴルーチンリーク、イベントファイル名の競合状態、`0ms` 遅延時のパニックを修正しました。
* **ミニファイアとエラーパーサーの修正**:
  * 大きなアセットでのメモリ急増を避けるため、`minifier.go` の `os.ReadFile` による一括コピーをストリーミング `io.Copy` に置き換え、`minify.dirs` に末尾スラッシュ（例: `public/`）が含まれる場合の無限再帰を修正しました。
  * `error_parser.go` の正規表現を修正して空白を含むファイルパスと Windows ドライブレターに対応し、ハードコードされたモジュールパス除去を削除して正規表現を起動時に 1 回だけコンパイルするようにしました。
* **インラインスクリプトとスキャフォールディングの修正**:
  * ツールチェーン検証失敗時に `ExecuteInlineScript` で nil ポインタパニックが起きうる不具合を修正しました。
  * `craft create` が `Ctrl+C` によるキャンセルを無視し、誤った作業ディレクトリから `entry_point` を解決する不具合を修正しました。
  * `craft doctor` での Go バージョンの辞書順比較（`go1.9` vs `go1.21`）を修正しました。
  * `craft irun` が 500 KB 未満の正常な小型バイナリを誤って拒否する不具合を修正しました。

### パフォーマンス改善

* **人為的な待機時間の撤廃**: `RunGoCommand`、`craft clean`、`craft gen`、`craft create` にハードコードされていた `300ms–500ms` の `time.Sleep` を削除しました。
* **`{GIT_COMMIT}` の遅延評価**: `task_runner` が実際に `{GIT_COMMIT}` を参照するタスクでのみ `git rev-parse` を実行するようにしました。
* **システム Go バージョン確認のキャッシュ**: ツールチェーン確認のたびに `go version` サブプロセスを再起動していた無駄を排除しました。
* **ディレクトリ走査の高速化**: ウォッチャーおよびミニファイアの走査を `filepath.Walk` から `filepath.WalkDir` と事前インデックス済みルックアップマップへ切り替えました。

---

## v1.0.0-beta / v1.0.1-beta

Craft ビルドエンジン、`.craft.yaml` による宣言的設定、分離された Go ツールチェーン管理、ホットリロードウォッチャー、アセットミニファイア、インライン Go スクリプティング、対話型プロジェクトスキャフォールディング、初期タスクランナー機能を導入した初回公開ベータリリースです。
