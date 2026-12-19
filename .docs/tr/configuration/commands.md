---
deprecated: true
---

> [!WARNING]
> **Kullanımdan Kaldırılmış Belge**
> Bu belgenin içeriği büyük ölçüde genişletilmiş ve birleşik bir rehbere taşınmıştır.
> En güncel ve kapsamlı bilgiler için lütfen [Görev Çalıştırıcısı Rehberi](#core-features/task-runner) belgesine başvurun.

# Komutlar ve Görev Çalıştırıcısı Yapılandırması

`.craft.yaml` içindeki `commands` bloğu Craft'ın en güçlü özelliklerinden biridir. Temel olarak derleme yaşam döngünüze derinden entegre edilmiş, çapraz platformlu yerleşik bir görev çalıştırıcısı (`Make`, `npm scripts` veya `Just` gibi) olarak çalışır.

Sıralı dizileri, işletim sistemine özgü hedefleri ve hatta dinamik komut referanslarını destekler!

---

## 1. Çoklu Komut Çalıştırma (Sıralı)

`commands` bloğu içinde bir komut listesi (dizi) vererek istediğiniz sırayla çalışacak kabuk betikleri tanımlayabilirsiniz. Bunlar sırayla çalıştırılır.

```yaml
commands:
  lint:
    - "echo 'Running golangci-lint...'"
    - "golangci-lint run ./..."
```

**Kullanım:**

```bash
$ craft task lint
```

> [!TIP]
> Dizideki herhangi bir adım başarısız olursa (sıfır dışı çıkış kodu döndürürse), görev çalıştırıcısı dizinin geri kalanını derhal iptal eder.

---

## 2. İşletim Sistemine Özgü Komutlar

Komutlar çoğu zaman geliştiricinin Windows ya da UNIX tabanlı bir sistem kullanmasına göre farklılık gösterir. Craft, görevlerinizin içinde işletim sistemine özgü sözlükleri doğal olarak destekler.

Craft bir dizi yerine bir nesneyle karşılaştığında, mevcut işletim sisteminize göre (`windows`, `linux`, `macos` veya `default`) komutu otomatik olarak çözümler.

```yaml
commands:
  open-api:
    windows: "swag.exe init --parseDependency --parseInternal"
    macos: "swag init --parseDependency --parseInternal"
    linux: "swag init --parseDependency --parseInternal"
    default: "swag init"

  clean:
    windows: "del /Q /S bin\\*"
    default: "rm -rf bin/*"
```

---

## 3. Komut Referanslama ve Bileşim

Daha küçük komutları birleştirerek daha büyük komutlar oluşturabilir ve `.craft.yaml` dosyanızdaki tekrarı büyük ölçüde azaltabilirsiniz. Bir komut dizesinin başına `$` koyduğunuzda Craft, referans verilen komut bloğunu dinamik olarak çözümler ve çağırır.

```yaml
commands:
  # Atomic commands
  lint: "golangci-lint run ./..."
  test: "go test -v ./..."
  build-ui: "npm run build"

  # Composite command using the '$' operator
  ci-pipeline:
    - "$lint"
    - "$test"
    - "$build-ui"
    - "echo 'CI pipeline completed successfully!'"
```

Bu, tam olarak `craft task lint`, `craft task test` vb. çağırmakla aynı davranışı sergiler, ancak yapılandırmanızı DRY (Kendini Tekrar Etme) prensibine uygun tutar.

---

## 4. Derleme Yaşam Döngüsü Kancaları (Pre & Post Build)

Craft, `.craft.yaml` dosyanızdaki özel `scripts` bloğunu kullanarak doğrudan derleme hattına kanca atmanıza olanak tanır. Desteklenen yaşam döngüsü kancaları `pre_build`, `post_build`, `pre_run` ve `post_run` kancalarıdır. Bu kancalar, `commands` bloğunun desteklediği tüm makro ve işletim sistemine özgü özellikleri doğal olarak destekler.

```yaml
scripts:
  pre_build:
    - "$open-api"
    - "echo 'Code generation completed.'"
  post_build:
    - "echo 'Build completed successfully!'"
  pre_run:
    - "echo 'Starting dev server...'"
```

### Çalıştırma Akışı:

1. **Bağımlılık Çözümleme**: Craft `toolchain` sürümünü kurar ve `go mod tidy` çalıştırır.
2. **`pre_build` Kancası**: Derleme öncesi betikleriniz çalışır (ör. kod üretimi, proto derleme).
3. **Derleme**: Go derleyicisi ikili dosyanızı derler.
4. **Küçültme (Minification)**: Craft HTML/JS/CSS varlıklarınızı küçültür.
5. **`post_build` Kancası**: Derleme sonrası betikleriniz çalışır (ör. arşivleme, yükleme).

---

## 5. Makrolar ve Değişken Yerleştirme

`.craft.yaml` içinde tanımlanan komutlar yerleşik makro motoruna otomatik olarak erişebilir. Güvenilmez bash ortam değişkenlerine bel bağlamak yerine Craft, çalıştırmadan önce `{MACRO}` söz dizimiyle değişkenleri doğrudan dizelerinize enjekte eder.

### Yerleşik Makrolar

- `{OS}` - Hedef işletim sistemi (ör. `linux`, `windows`).
- `{ARCH}` - Hedef mimari (ör. `amd64`, `arm64`).
- `{SRC_DIR}` - Yapılandırmanızda tanımlı giriş noktası dizini.
- `{OUT_DIR}` - Yapılandırmanızda tanımlı hedef çıktı dizini.
- `{APP_NAME}` - Uygulamanızın temel adı.
- `{WORKSPACE_ROOT}` - Projenizin kök dizini.
- `{TIMESTAMP}` - `YYYYMMDD_HHMM` biçiminde geçerli zaman.
- `{GIT_COMMIT}` - Geçerli Git commit özeti.
- `{ARGS}` - CLI üzerinden geçirilen ek argümanlar.

### Dinamik İkili Yolu (`{APP_BIN_PATH}`)

Craft, derlenmiş ikili dosyanızın tam olarak nerede olacağını bilir. Sabit kodlanmış yollardan kaçınmak için üretilen yürütülebilir dosyaya `{APP_BIN_PATH}` makrosuyla başvurabilirsiniz.

Değiştiriciler:

- `{APP_BIN_PATH:NOBUILD}`: Yolu döndürür ancak Craft'a görevi çalıştırmadan önce otomatik derleme tetiklememesini (**tetiklememe**) söyler.
- `{APP_BIN_PATH:linux/amd64}`: Belirli bir platform için ikili dosya yolunu döndürür.

### Özel Değişkenler (`envs`)

`commands.envs` altında kendi özel değişkenlerinizi tanımlayabilirsiniz. Craft bunları iki güçlü biçimde işler:

1. **Makro Olarak:** Komutlarınızda doğrudan `{KEY}` biçiminde kullanabilirsiniz.
2. **Kabuk Ortam Değişkeni Olarak:** Craft bunları başlatılan işletim sistemi sürecine doğal olarak enjekte eder. Böylece kabuk betikleriniz veya Node/Go uygulamalarınız bunları `$KEY` (Linux/Mac) ya da `%KEY%` (Windows) üzerinden okuyabilir.

```yaml
commands:
  envs:
    DB_USER: "admin"
    DB_HOST: "localhost:5432"

  migrate:
    db: "echo Migrating DB on {OS} for {DB_USER} at {DB_HOST}"
```

## 6. İzleme Modunda Arka Plan Görevleri

`craft dev` kullanıyorsanız, görev çalıştırıcısı her hot-reload döngüsünde kancalarınızı otomatik olarak tetikler:

1. Bir dosya değiştiğinde `pre_build` çalışır.
2. İkili dosya yeniden derlenir.
3. `post_build` çalışır.
4. Sunucu yeniden başlatılır.

Bu akış, geliştirme sırasında TailwindCSS derlemesi için idealdir:

```yaml
scripts:
  pre_build:
    - "npx tailwindcss -i ./src/input.css -o ./assets/output.css"
```

---

## 7. Görevleri Çalıştırma

Özel görevleri `craft task` (veya kısa adı `craft t`) ile çalıştırın:

```bash
$ craft task lint
$ craft t migrate db --force
```

Bir görev adıyla eşleşen argümanı `craft run` üzerinden doğrudan Go ikilinize iletmek için `--` kullanın:

```bash
# Executes the custom YAML task
$ craft task setup

# Compiles the project and passes "setup" to the Go binary
$ craft run -- setup
```

### Çapraz Platform Kabuk Yürütme

Arka planda Craft, komutları ana işletim sisteminin yerel kabuğu üzerinden yönlendirir (Windows'ta `cmd.exe /C`, Unix/macOS'ta `/bin/sh -c`). Bu sayede `&&`, `||` gibi yerel operatörler ve `>` standart çıktı yönlendirmesi `.craft.yaml` dizelerinizde doğrudan desteklenir.
