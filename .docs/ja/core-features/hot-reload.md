# ホットリロード開発（`craft dev`）

`craft dev` はプロジェクトファイルを監視し、変更を検知すると自動で再ビルドしてバイナリを再起動します。

```bash
craft dev
craft dev -race -- --port 8080
```

任意のネイティブ `go build` フラグ（`-race`、`-buildvcs=false`、`-tags=dev` 等）は `--` の前に、アプリケーション引数は `--` の後に指定できます。

---

## 仕組み

1. **再帰監視 + サブディレクトリの動的追従**: `filepath.WalkDir` でワークスペースを走査し、対象ディレクトリを `fsnotify` に登録します。`craft dev` の実行中に新しいパッケージディレクトリを作成した場合も、再起動なしで自動的に監視対象へ追加されます。
2. **イベントデバウンス**: 最後の対象ファイル変更から `delay_ms`（デフォルト `500` ms）待機してから再ビルドを開始し、IDE による複数ファイルの同時保存に伴う無駄なビルドを防ぎます。
3. **ライフサイクルフック**: 毎回のリロードサイクルで、コンパイル前に `scripts.pre_build`、ビルド成功後に `scripts.post_build` を実行します。
4. **一時バイナリ**: ワークスペースを汚さないよう OS の一時ディレクトリ（`craft-dev-<name>-<timestamp>`）へコンパイルし、再ビルド時および `SIGINT`/`SIGTERM` 受信時に古いバイナリを削除します。
5. **自動インストールリトライ**: `auto_install: true` の状態で、新規インポートしたモジュール不足によりリロードが失敗した場合、`go mod tidy` を 1 回実行して自動的にビルドをリトライします。

---

## 設定

`.craft.yaml` で監視挙動をカスタマイズできます。

```yaml
dev:
  watch:
    delay_ms: 500
    include_exts: ["go", "html", "tpl", "env", "yaml"]
    exclude_dirs: ["bin", "tmp", "vendor", "node_modules", ".git", "assets", "testdata"]
    exclude_files: [".craft.yaml", ".version"]
```

- `exclude_dirs` はディレクトリ名（例: `node_modules`）と相対パス（例: `web/dist`）の両方にマッチします。
- `exclude_files` は完全一致ファイル名またはサフィックス（例: `_test.go`）にマッチします。

---

## トラブルシューティング

### Linux の `inotify` 監視上限
Linux では、大規模リポジトリがデフォルトの `fs.inotify.max_user_watches` 上限（多くの場合 `8192`）を超えることがあります。`craft doctor` で現在の上限を確認し、必要に応じて引き上げてください。

```bash
echo fs.inotify.max_user_watches=524288 | sudo tee -a /etc/sysctl.conf
sudo sysctl -p
```

### 残存した一時バイナリの削除
`SIGKILL` などでセッションが強制終了された場合は、以下で残存する一時バイナリを一掃できます。

```bash
craft clean        # Current project only
craft clean --all  # All Craft projects on this machine
```
