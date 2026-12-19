# コンパイラエラーパーサー

`craft build`、`craft run`、`craft dev` の実行中に `go build` が失敗すると、Craft はコンパイラの診断出力を解析し、ファイル・行番号ごとの構造化された表示と原因に応じたヒントを出力します。

---

## 整形された出力

コンパイラの生出力行（Unix パス、空白を含むパス、`C:\project\main.go:12:4: ...` のような Windows ドライブパスに対応）は以下のように整形されます。

```text
✖ Build Failed [linux/amd64]
  ↳ cmd/server/main.go:42
    undefined: fiber.New
    Hint: Check for typos or a missing import.
```

### 組み込みヒント

| コンパイラ診断パターン | 表示されるヒント |
| :--- | :--- |
| `missing go.sum entry` / `no required module` | `Run 'craft tidy' or 'craft sync' to resolve missing modules.` |
| `undefined:` | `Check for typos or a missing import.` |
| `syntax error:` | `Check for missing commas, brackets, or typos around line <N>.` |

リンカエラーやパッケージ循環参照エラーなど、ファイル/行パターンに一致しないコンパイラ出力については、コメント以外の各エラー行をそのまま出力します。

---

## コンパイラの生出力（`--verbose`）

任意のコマンドに `--verbose` を指定するとエラーパーサーをバイパスし、Go コンパイラの生出力をそのまま表示します。

```bash
craft build --verbose
craft dev --verbose
```
