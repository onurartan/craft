# Varlık Küçültme (Asset Minification)

Craft, Node.js veya harici paketleyicilere ihtiyaç duymadan `craft build` ve `craft run` sırasında web varlıklarını sıkıştırmak için `tdewolff/minify/v2` kütüphanesini gömülü olarak içerir.

---

## Yapılandırma

`.craft.yaml` içinde küçültmeyi etkinleştirin:

```yaml
minify:
  enabled: true
  dirs: ["public", "web/templates"]
  extensions: [".html", ".css", ".js", ".json", ".svg"]
```

Uzantıya göre desteklenen MIME türleri:
- `.css` (`text/css`)
- `.html`, `.htm`, `.tpl` (`text/html`)
- `.js` (`application/javascript`)
- `.json` (`application/json`)
- `.svg` (`image/svg+xml`)

---

## Nasıl Çalışır?

Derleme başlamadan önce, yapılandırılan her dizin için (ör. `public`):
1. Craft yolu temizler ve kardeş bir ayna dizini `<dir>_min` (ör. `public_min`) oluşturur.
2. `filepath.WalkDir` kullanarak `dir` dizinini özyinelemeli olarak tarar.
3. Uzantısı `minify.extensions` ile eşleşen dosyaları küçültür; küçültülen toplam dosya sayısını ve tasarruf edilen bayt miktarını raporlar.
4. Eşleşmeyen varlıkları (görseller, yazı tipleri, ikili dosyalar) büyük dosyalarda bellek sıçramasını önlemek için akış tabanlı `io.Copy` ile kopyalar. Tek bir dosyanın küçültülmesi başarısız olursa Craft hatayı kaydeder ve özgün dosyayı kopyalamaya geri döner.

---

## Küçültülmüş Varlıkları Go İçine Gömme

`//go:embed` yönergesini üretilen `_min` dizinine yönlendirin:

```go
//go:embed public_min/*
var assets embed.FS
```

> [!TIP]
> Küçültülmüş varlıkları her derleme ve CI sürümünde sıfırdan üretiyorsanız `*_min/` desenini `.gitignore` dosyanıza ekleyin.
