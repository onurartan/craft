# ツールチェーン分離

Craft は `~/.craft/toolchains` 配下でプロジェクト単位の Go ツールチェーンを管理します。システム全体の Go インストール環境を変更することなく、すべての開発者と CI ランナーが `.craft.yaml` に宣言された厳密な Go バージョンでコンパイルすることを保証します。

---

## 1. Go バージョンの固定

完全なパッチバージョンを `.craft.yaml` に記述します（`go1.25.0` と `1.25.0` はいずれも `go1.25.0` に正規化されます）。

```yaml
toolchain: "go1.25.0"
```

または CLI から固定します。

```bash
craft toolchain use 1.25.0
```

> [!IMPORTANT]
> パッチリリース間でビルド環境が暗黙にずれるのを防ぐため、`1.25` や `go1.25` のようなマイナーバージョンのみの指定は意図的に拒否されます。必ず明示的なパッチバージョン（例: `go1.25.0`）または有効なプレリリース（例: `go1.25rc1`）を指定してください。

---

## 2. ツールチェーン管理（`craft toolchain`）

| コマンド | 説明 |
| :--- | :--- |
| `craft toolchain` | 現在のプロジェクト設定、解決された Go エンジン、クイックコマンドを表示 |
| `craft toolchain install <ver>` | `<ver>` をダウンロードし、SHA-256 と `go version` を検証してインストール |
| `craft toolchain install --remote` | `go.dev` からリリースを選んでインストールする対話型メニュー |
| `craft toolchain install <ver> --no-cache` | `~/.craft/cache/archives` をスキップして新規ダウンロード |
| `craft toolchain use <ver>` | `.craft.yaml` に `<ver>` を固定（未インストールの場合は自動インストール） |
| `craft toolchain list` | インストール済みツールチェーンをディスク使用量とアクティブ表示付きで一覧表示 |
| `craft toolchain list --remote` | `go.dev` で公開されているリリースを閲覧 |
| `craft toolchain list --select-mode` | ローカルのインストール済みツールチェーンを対話的に切替 |
| `craft toolchain remove <ver>` | `~/.craft/toolchains` からインストール済みディレクトリを削除 |
| `craft toolchain clean [ver]` | `~/.craft/cache/archives` からキャッシュ済みアーカイブを削除 |

---

## 3. 分離とセキュリティの保証

### 厳格なサブプロセス環境
Craft が実行するすべての `go` コマンドおよびタスクは、単一の環境ビルダー（`ResolveToolchain` / `BuildToolchainEnvForDir`）を通過します。
- ホストの `PATH` に依存せず、`<toolchainDir>/bin/go` を直接呼び出します。
- **`GOTOOLCHAIN=local`** を強制設定し、`go env -w` や `$GOROOT/go.env` の設定を上書きすることで、Go が Craft の知らない間に別バージョンを自動ダウンロード・切替することを防ぎます。
- **`GOROOT`** を分離ツールチェーンディレクトリで上書きし、**`<toolchainDir>/bin`** を `PATH` の先頭に追加します（これにより `go generate` やシェルタスクなどの子プロセスも固定バージョンの `go` を参照します）。
- `GOPATH` が `GOROOT` と同一ディレクトリを指している場合、`stderr` に警告を出力します。
- グローバルタスク（`craft task -g <project>`）では、**対象プロジェクトの** `.craft.yaml` からツールチェーンを厳密に解決します。

### チェックサム検証・ロック・アトミックインストール
1. **バージョン単位のファイルロック**: 同一バージョンに対する同時ダウンロード（同一プロセス内のゴルーチン間、または別個の Craft プロセス間）は、`~/.craft/toolchains/.locks/<version>.lock` 上のロック（Unix は `flock`、Windows は `LockFileEx`）とダブルチェックロックにより直列化されます。
2. **公式 SHA-256 検証**: `go.dev/dl/?mode=json&include=all` から公式の `sha256` ダイジェストを取得し、展開前にすべてのダウンロード済み・キャッシュ済みアーカイブを検証します。不一致の場合は即座に中断し一時ファイルを削除します。
3. **堅牢なアーカイブ展開**: 先頭の `go/` フォルダを除去し、Unix の実行権限（`+x`）を保持しつつ、`..` によるパストラバーサル、絶対パス、Windows ドライブプレフィックス、外部を指すハードリンク、および直接・連鎖シンボリックリンクによるディレクトリ脱出を拒否します。
4. **分離された `go version` 検証**: インストール確定前に、ワークスペースの `go.mod` が出力に影響しないよう**空の一時ディレクトリ**内で `GOTOOLCHAIN=local` を設定して `<staged>/bin/go version` を実行・検証します。
5. **アトミックな昇格**: 展開は同一ファイルシステム上の `~/.craft/toolchains/.tmp-*` で行われ、`.craft-toolchain-ok` 完了マーカーを書き込んだうえでアトミックな `os.Rename` により昇格されます。中断されたディレクトリやマーカーのないディレクトリがインストール済みとして扱われることはありません。

---

## 4. `go.work` と `go.mod` の互換性チェック

固定ツールチェーンで Go を起動する前に、Craft は以下の順序でバージョン制約を検証します。
1. **`go.work`**: `GOWORK=off` でない限り、絶対パスの `GOWORK` で指定されたファイル、または `entry_point` から親方向へ遡って最初に見つかる `go.work` を検査します。
2. **`go.mod`**: アクティブな `entry_point` ディレクトリから親方向へ遡り、最も近い `go.mod` を検査します（`cmd/` や `services/` 配下のネストされたサブモジュールにも対応）。

いずれかのファイルが `.craft.yaml` で固定された `toolchain` より厳密に新しい `go` バージョンを宣言している場合、Craft は暗黙にツールチェーンを切り替えず、明確な診断メッセージを出して非ゼロで終了します。

```text
error: services/api/go.mod requires go1.26.0, but .craft.yaml pins go1.25.0
```

---

## 5. トラブルシューティング

完全なバージョンマトリクス（`System Go`、`Craft Toolchain`、`go.mod`、`go.work`、`GOTOOLCHAIN`、`GOROOT`、`GOPATH`、および不整合警告）を確認するには `craft doctor` を実行します。

```bash
craft doctor
```

低レベルな Go ツールチェーンのトレースを行う場合は、任意のコマンドに以下を付けて実行します。

```bash
GODEBUG=toolchaintrace=1 craft build
```
