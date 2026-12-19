# Derleyici Hata Ayrıştırıcısı

`craft build`, `craft run` veya `craft dev` sırasında `go build` başarısız olduğunda Craft, derleyicinin tanılama çıktısını hedefe yönelik ipuçlarıyla birlikte yapılandırılmış dosya/satır girdilerine ayrıştırır.

---

## Biçimlendirilmiş Çıktı

Ham derleyici satırları (Unix yolları, boşluk içeren yollar ve `C:\project\main.go:12:4: ...` gibi Windows sürücü yolları dahil) şu şekilde biçimlendirilir:

```text
✖ Build Failed [linux/amd64]
  ↳ cmd/server/main.go:42
    undefined: fiber.New
    Hint: Check for typos or a missing import.
```

### Yerleşik İpuçları

| Derleyici Tanılama Deseni | Gösterilen İpucu |
| :--- | :--- |
| `missing go.sum entry` / `no required module` | `Run 'craft tidy' or 'craft sync' to resolve missing modules.` |
| `undefined:` | `Check for typos or a missing import.` |
| `syntax error:` | `Check for missing commas, brackets, or typos around line <N>.` |

Derleyici çıktısı bir dosya/satır deseniyle eşleşmiyorsa (örneğin bağlayıcı hataları veya paket döngüsü hataları), Craft yorum olmayan her hata satırını olduğu gibi yazdırır.

---

## Ham Derleyici Çıktısı (`--verbose`)

Hata ayrıştırıcısını atlamak ve ham Go derleyici çıktısını doğrudan yazdırmak için herhangi bir komuta `--verbose` bayrağını geçin:

```bash
craft build --verbose
craft dev --verbose
```
