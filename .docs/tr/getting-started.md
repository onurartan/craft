# Başlangıç

Craft, Go projeleri için bildirimsel (declarative) bir derleme aracı ve görev çalıştırıcısıdır (task runner). Standart Go araç zincirini tek bir `.craft.yaml` dosyası etrafında sarmalayarak ekibinizin Linux, macOS ve Windows ortamlarında Go sürümlerini sabitlemesini, çapraz derleme (cross-compile) yapmasını, hot-reload ile geliştirmesini ve proje görevlerini tutarlı biçimde çalıştırmasını sağlar.

---

## Ön Koşullar

- Yerel olarak kurulu Go (Craft'ın kendisini kurmak için)
- `PATH` üzerinde tanımlı `GOBIN` (varsayılan: Linux/macOS için `~/go/bin`, Windows için `%USERPROFILE%\go\bin`)

---

## Kurulum

En güncel sürümü `go install` ile kurun:

```bash
go install github.com/onurartan/craft@latest
```

Kurulumu doğrulayın ve ortamınızı kontrol edin:

```bash
craft --version
craft doctor
```

---

## Seçenek 1: Yeni Bir Proje Başlatma

Yeni bir Go deposu oluşturmak için etkileşimli iskele oluşturma (scaffolding) komutunu kullanın:

```bash
craft create
```

Craft sizden bir şablon (Fiber REST API, Gin REST API veya Cobra CLI), modül adı ve çıktı dizini ister; ardından `go.mod` dosyasını başlatır, bağımlılıkları indirir ve başlangıç düzeyinde bir `.craft.yaml` dosyası oluşturur.

---

## Seçenek 2: Mevcut Bir Projede Craft'ı Benimseme

Mevcut bir Go projesinin kök dizininde şu komutu çalıştırın:

```bash
craft init
```

Craft `go.mod` dosyasını okur, `main` paketinin giriş noktasını (`.` veya `./cmd/<name>`) ve yerel Go sürümünüzü tespit eder, ardından `.craft.yaml` ile `.version` dosyalarını oluşturur.

---

## Temel Günlük İş Akışı

### 1. Derleme ve Çalıştırma

```bash
# Compile configured targets (accepts native 'go build' flags)
craft build
craft build -buildvcs=false -gcflags="-N -l"

# Build and run the project binary for the current host
craft run
craft run -- --port 8080

# Run with different build flags without overwriting ./bin/<app>
# (automatically writes to ./.craft/bin/<app>)
craft run -race -- --port 8080

# Execute an already-built binary without recompiling
craft irun --port 8080
```

> [!NOTE]
> `craft run`, kısa durum satırlarını (`Building`, `Finished`, `Running`) `stderr` akışına yazar; böylece uygulamanızın `stdout` çıktısı pipe ve yönlendirmeler için temiz kalır.

### 2. Hot-Reload ile Geliştirme

```bash
craft dev
craft dev -race -- --port 8080
```

`craft dev`, yapılandırılmış dosya uzantılarını (yeni oluşturulan alt dizinler dahil) izler, `pre_build` / `post_build` kancalarını (hooks) çalıştırır, geçici bir ikili (binary) dosyaya derler ve dosya değişikliklerinde sürecinizi yeniden başlatır.

### 3. Özel Görevleri Çalıştırma (Yerel ve Global)

Yeniden kullanılabilir komutları `.craft.yaml` içindeki `commands:` altında tanımlayın ve `craft task` (veya kısa adı `craft t`) ile çalıştırın:

```bash
# List tasks defined in the current project
craft task

# Run a task and forward flags verbatim
craft t migrate db --force

# Register a project globally and run its tasks from any directory
craft global add
craft t -g my-app migrate db --force
```

### 4. Doğrulama, Senkronizasyon ve Temizleme

```bash
# Run go fmt, go vet, and go test sequentially
craft check

# Add, remove, or sync dependencies with registry aliases (gh:, gl:, x:, in:)
craft add gh:gofiber/fiber/v2
craft sync

# Run any native Go command with your project's pinned toolchain
craft go env GOVERSION

# Remove build outputs and temporary dev binaries
craft clean
```

---

## Sonraki Adımlar

- [Yapılandırma Rehberi](#configuration) — Tam `.craft.yaml` şeması, derleme profilleri ve sürüm enjeksiyonu.
- [CLI Referansı](#cli-reference) — Tüm komutlar, bayraklar ve çıkış davranışları.
- [Araç Zinciri İzolasyonu](#core-features/toolchain) — Proje bazlı Go sürüm sabitleme, SHA-256 doğrulaması ve `go.mod`/`go.work` kontrolleri.
- [Görev Çalıştırıcısı](#core-features/task-runner) — Makrolar, `$` bileşimi, yaşam döngüsü kancaları ve global görevler.
- [Değişiklik Günlüğü](#changelog) — `v1.0.0` sürümündeki değişiklikler.
