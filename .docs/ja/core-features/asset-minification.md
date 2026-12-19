# アセットミニファイ

Craft は `tdewolff/minify/v2` を組み込んでおり、Node.js や外部バンドラーを使わずに `craft build` および `craft run` の過程で Web アセットを圧縮できます。

---

## 設定

`.craft.yaml` でミニファイを有効にします。

```yaml
minify:
  enabled: true
  dirs: ["public", "web/templates"]
  extensions: [".html", ".css", ".js", ".json", ".svg"]
```

拡張子ごとの対応 MIME タイプ:
- `.css`（`text/css`）
- `.html`、`.htm`、`.tpl`（`text/html`）
- `.js`（`application/javascript`）
- `.json`（`application/json`）
- `.svg`（`image/svg+xml`）

---

## 仕組み

コンパイル開始前に、設定された各ディレクトリ（例: `public`）に対して以下の処理を行います。
1. パスを正規化し、同階層のミラーディレクトリ `<dir>_min`（例: `public_min`）を作成します。
2. `filepath.WalkDir` で `dir` を再帰的に走査します。
3. 拡張子が `minify.extensions` に一致するファイルをミニファイし、対象ファイル数と削減バイト数を報告します。
4. 一致しないアセット（画像、フォント、バイナリファイル等）はストリーミング `io.Copy` でコピーするため、大容量ファイルでもメモリ使用量が急増しません。個別ファイルのミニファイに失敗した場合はエラーをログ出力し、元のファイルのコピーへフォールバックします。

---

## Go へのミニファイ済みアセットの埋め込み

生成された `_min` ディレクトリを `//go:embed` の対象に指定します。

```go
//go:embed public_min/*
var assets embed.FS
```

> [!TIP]
> ビルドおよび CI リリースのたびにミニファイ済みアセットを新規生成する場合は、`.gitignore` に `*_min/` を追加してください。
