# CLI Referansı

Her Craft komutu projenizin sabitlenmiş `.craft.yaml` araç zincirine uyar, `NO_COLOR` değişkenini dikkate alır ve hata durumunda sıfır dışı çıkış koduyla sonlanır.

---

## Komutlara Genel Bakış

| Komut | Kısa Ad | Amaç |
| :--- | :--- | :--- |
| `craft build` | — | Yapılandırılmış hedefleri derler (yerel `go build` bayraklarını kabul eder) |
| `craft run` | — | Proje ikilisini (veya `--script <file.go>`) derler ve çalıştırır |
| `craft task` | `craft t` | `.craft.yaml` içinden özel bir görev çalıştırır (yerel veya `-g` ile global) |
| `craft global` | — | Global olarak kayıtlı projeleri yönetir (`add`, `ls`, `rm`, `prune`) |
| `craft dev` | — | Dosyaları izler ve değişikliklerde hot-reload yapar |
| `craft irun` | — | Önceden derlenmiş ana makine ikilisini hemen çalıştırır |
| `craft install` | `craft i` | Yerel ikilileri (`.craft.yaml` bayraklarıyla) veya uzak Go araçlarını kurar |
| `craft add` / `remove` / `sync` | — | Kayıt defteri kısaltmalarıyla Go modül bağımlılıklarını yönetir |
| `craft go` | — | Sabitlenmiş araç zinciriyle herhangi bir yerel `go` komutuna doğrudan iletim yapar |
| `craft tidy` / `fmt` / `vet` / `test` / `gen` | — | Sabitlenmiş araç zinciriyle standart Go alt komutlarına yönlendirir |
| `craft toolchain` | — | İzole Go sürümlerini kurar, listeler, değiştirir, kaldırır ve temizler |
| `craft check` | — | `fmt`, `vet` ve `test` komutlarını sırayla çalıştırır |
| `craft clean` | — | Derleme çıktılarını, geçici dev ikililerini ve önbellekleri temizler |
| `craft doctor` | — | Go araç zinciri, `go.mod`/`go.work` ve ortam sağlığını inceler |
| `craft init` / `create` | — | Mevcut bir Go projesini benimser veya yeni bir proje iskelesi oluşturur |
| `craft version` | `-v`, `--version` | Craft sürümünü yazdırır |

---

## Temel Derleme ve Çalıştırma Komutları

### `craft build [entry] [flags...] [-- go-build-flags...]`
Projeyi `.craft.yaml`, isteğe bağlı profiller ve CLI geçersiz kılmaları kullanarak derler.

Tüm yerel `go build` bayraklarını doğrudan kabul eder (`-buildvcs=false`, `-race`, `-msan`, `-asan`, `-gcflags`, `-ldflags`, `-asmflags`, `-buildmode`, `-cover`, `-covermode`, `-coverpkg`, `-mod`, `-modfile`, `-overlay`, `-pgo`, `-pkgdir`, `-tags`, `-toolexec`, `-trimpath`, `-a`, `-x`, `-work`, `-json`, `-linkshared`, `-modcacherw`, `-C`).

Craft kısaltmalarıyla çakışan tek harfli Go bayrakları (`-v`, `-n`, `-p`, `-o`) `--` sonrasına yerleştirilebilir:

```bash
craft build -buildvcs=false -gcflags="-N -l"
craft build ./cmd/api -- -v -p 4
craft build -P release
```

**Craft Bayrakları:**
- `-n, --name <string>`: İkili dosya adını geçersiz kılar.
- `-v, --version <string>`: Enjekte edilen sürüm dizesini geçersiz kılar.
- `-e, --entry <string>`: `main` paket yolunu geçersiz kılar (varsayılan `.`).
- `-o, --out <string>`: Çıktı dizinini geçersiz kılar (varsayılan `bin`).
- `--ver-pkg <string>`: `-ldflags -X` sürüm enjeksiyonu için değişken yolu (ör. `main.AppVersion`).
- `--all`: Linux, Windows ve macOS (AMD64/ARM64) için eşzamanlı çapraz derleme yapar.
- `-p, --platform <strings>`: Belirli `os/arch` çiftlerini hedefler (ör. `linux/arm64,windows/amd64`).
- `--strip`: Hata ayıklama sembollerini soyar (`-s -w`, varsayılan `true`).
- `--exact-name`: Çıktı dosya adlarından OS/Arch soneklerini kaldırır.
- `-P, --profile <string>`: `.craft.yaml` içinden bir derleme profili uygular.
- `--no-auto-install`: Eksik modüllerde otomatik `go mod tidy` yeniden denemesini devre dışı bırakır.
- `--verbose`: Biçimlendirilmiş tanılama çıktısı yerine ham Go derleyici çıktısını yazdırır.

---

### `craft run [go-build-flags...] [-- app-args...]`
Projeyi mevcut ana makine için derler ve hemen çalıştırır. Durum çıktıları (`Building`, `Finished`, `Running`) `stderr` akışına yazılır; `stdout` dokunulmadan kalır.

- **Yapı çıktısı izolasyonu:** Etkin Go derleme bayrakları `craft build` ile eşleştiğinde `./bin/<name>` yeniden kullanılır. Çalıştırmaya özgü bayraklar farklılaştığında (`-race` veya `-gcflags` gibi), `./bin/` içindeki üretim ikililerinin üzerine yazılmaması için `./.craft/bin/<name>` konumuna yazar.
- **Argüman iletme:** Argümanları ikili dosyanıza olduğu gibi iletmek için `--` kullanın (ör. `craft run -- --port 8080`, `craft run -race -- migrate`).
- **Kaldırılan görev söz dizimi:** İlk argüman (`--` sonrasında değilse) `commands:` altındaki bir görevle eşleşirse Craft, `craft task <name>` (`craft t <name>`) yönlendirmesiyle sıfır dışı çıkış kodu vererek sonlanır.
- **Satır içi betikler:** Bağımsız bir Go dosyasını izole önbellekli modül içinde çalıştırmak için `--script <file.go> [args...]` geçin.

```bash
craft run
craft run -race -- --port 8080
craft run --script example/script.go --count=5
```

---

### `craft task [-g|--project <name>] [--path <path>] [name] [args...]` (kısa ad: `craft t`)
`.craft.yaml` içindeki `commands:` altında tanımlanan özel görevleri çalıştırır.

- `craft task` / `craft t`: Kullanılabilir görevleri listeler.
- `craft task <name> [args...]`: Eşleşen görevi (`craft t migrate db --force` gibi iç içe gruplar dahil) çalıştırır ve sonraki tüm argümanları ile bayrakları olduğu gibi `{ARGS}` içine iletir. Asla proje derlemeye geri dönmez.
- `-g, --project <name>`: Global olarak kayıtlı bir projenin görevini çalıştırır (yerel `.craft.yaml` olmasa bile herhangi bir dizinden çalışır). Hedef proje kökünde yürütülür ve mevcut dizininizi `CRAFT_CALLER_DIR` / `{CALLER_DIR}` olarak ayarlar.
- `--path <path>`: Birden fazla global proje aynı adı paylaştığında belirli bir kayıtlı dizini seçer (TTY olmayan / CI ortamlarında zorunludur).

```bash
craft task
craft t migrate db --force
craft t -g craft mdview README.md
craft t -g craft --path /home/user/work/craft mdview README.md
```

---

### `craft global <add|ls|rm|prune>`
`~/.craft/projects.yaml` içinde saklanan global kayıtlı Craft projelerini yönetir.

- `craft global add [name] [--force]`: Mevcut dizini kaydeder (`.craft.yaml` içermelidir). Varsayılan olarak `.craft.yaml` içindeki `name:` alanını veya dizin adını kullanır. Aynı yol + aynı ad idempotenttir; aynı yol + farklı ad `--force` gerektirir; farklı yollarda aynı adın kullanılmasına izin verilir.
- `craft global ls [name]`: Tüm kayıtlı projeleri `ok`/`missing` durumuyla listeler veya `<name>` ile eşleşen tüm projelerin görevlerini yola göre gruplayarak gösterir.
- `craft global rm [name] [--path <path>]`: Diskteki proje dosyalarına dokunmadan kayıt defteri girdisini kaldırır. Birden fazla proje `<name>` adını paylaşıyorsa TTY ortamlarında etkileşimli bir seçici açar.
- `craft global prune`: Dizini veya `.craft.yaml` dosyası artık mevcut olmayan tüm girdileri temizler.

---

### `craft irun [args...]`
Derlemeyi atlar ve `output_dir` içindeki önceden derlenmiş ana makine ikilisini çalıştırır. Tüm argümanları ve bayrakları ikiliye iletir.

```bash
craft irun --port 8080
```

---

### `craft dev [go-build-flags...] [-- app-args...]`
Hot-reload izleyicisini başlatır. Yapılandırılmış uzantıları ve yeni oluşturulan alt dizinleri izler, `pre_build`/`post_build` kancalarını çalıştırır, geçici bir ikiliye derler ve kaydetmelerde süreci yeniden başlatır.

```bash
craft dev
craft dev -race -- --port 8080
```

---

## Proje ve Bağımlılık Yönetimi

### `craft create`
Yeni Fiber API, Gin API veya Cobra CLI projeleri için etkileşimli iskele oluşturma sihirbazı.

### `craft init [name|fix]`
- `craft init [name]`: `go.mod` ve proje yapısını inceleyerek `.craft.yaml` ile `.version` dosyalarını oluşturur.
- `craft init fix`: Mevcut bir `.craft.yaml` dosyasına eksik olan `commands:` bölümünü ekler.

### `craft add [flags...] <packages...>`
Yerel Go bayraklarını (`-u`, `-t`, `-v`) iletirken kayıt defteri kısaltmalarıyla (`gh:`, `gl:`, `bb:`, `x:`, `in:`) `go get` + `go mod tidy` komutlarını sarmalar.

### `craft remove <packages...>`
Kayıt defteri kısaltma desteğiyle bağımlılıkları kaldırır (`go get pkg@none` + `go mod tidy`).

### `craft sync`
`go mod tidy`, `go mod download` ve `go mod verify` komutlarını çalıştırır; ardından eklenen, kaldırılan ve güncellenen modüllerin özetini yazdırır.

### `craft install [flags...] [packages...]` (kısa ad: `craft i`)
- **Yerel kurulumlar** (`craft install`, `craft install .`, `craft install ./cmd/api`): CLI bayraklarıyla birleştirilmiş `.craft.yaml` derleme ayarlarını (`strip_debug`, `trimpath`, `version_pkg`, `tags`, `build_flags`, `cgo_enabled`) uygular ve `auto_install` yeniden denemesini destekler. Craft projesi dışında `go install` ile birebir aynı davranır.
- **Uzak kurulumlar** (`craft install gh:air-verse/air`, `craft install golang.org/x/tools/gopls@v0.16.0`): Kayıt defteri kısaltmalarını genişletir, yalnızca sürüm belirtilmemiş uzak modül yollarına `@latest` ekler ve yerel `.craft.yaml` bayraklarını üçüncü taraf araçlara asla sızdırmaz.

---

## Tanılama ve Bakım

### `craft doctor`
`stderr` akışına bir sürüm ve ortam tanılama matrisi yazdırır: sistem `go`, sabitlenmiş Craft araç zinciri durumu/yolu, `go.mod` ve `go.work` / `GOWORK` sürümleri, etkin `GOTOOLCHAIN`, `GOROOT`, `GOPATH` ve Linux inotify limitleri. Uyumsuzlukları (`go.mod` dosyasının `.craft.yaml` içinde sabitlenenden daha yeni bir Go sürümü gerektirmesi veya `GOPATH == GOROOT` olması gibi) işaretler ve bir `GODEBUG=toolchaintrace=1` izleme ipucu içerir.

### `craft check`
`craft fmt`, `craft vet` ve `craft test` komutlarını sırayla çalıştırır; herhangi bir adım başarısız olursa sıfır dışı çıkış koduyla sonlanır.

### `craft clean [--go-cache] [--all]`
`output_dir` dizinini, indirilmiş araç zinciri arşiv önbelleklerini ve projeye ait `craft-dev-*` geçici ikililerini kaldırır.
- `--go-cache`: Ayrıca `go clean -cache` çalıştırır.
- `--all`: Tüm projelerdeki bütün `craft-dev-*` geçici ikililerini temizler.

---

## Go Araç Zinciri Sarmalayıcıları ve Sürüm Yöneticisi

### Yerel Sarmalayıcılar
Tüm sarmalayıcılar projenin sabitlenmiş araç zinciri (`GOTOOLCHAIN=local`) üzerinden çalışır ve yerel Go bayraklarını iletir:
- `craft go [args...]`: Herhangi bir yerel `go` komutuna doğrudan iletim (`env`, `mod`, `work`, `list`, `doc`, `tool`, `fix`, `run` vb.).
- `craft tidy [flags...]`: `go mod tidy` çalıştırır.
- `craft fmt [packages/flags...]`: `go fmt` çalıştırır (varsayılan `./...`).
- `craft vet [packages/flags...]`: `go vet` çalıştırır (varsayılan `./...`).
- `craft test [packages/flags...]`: `go test` çalıştırır (varsayılan `./...`; `-v`, `-json` veya `-bench` verildiğinde çıktıyı canlı aktarır).
- `craft gen [packages/flags...]`: `go generate` çalıştırır (varsayılan `./...`).

### `craft toolchain`
`~/.craft/toolchains` altındaki izole Go derleyicilerini yönetir:
- `craft toolchain`: Etkin araç zinciri özetini ve hızlı komutları gösterir.
- `craft toolchain install <version> [--remote] [--no-cache]`: `<version>` sürümünü indirir, resmi `go.dev` meta verilerine karşı SHA-256 doğrulaması yapar, `go version` doğrulamasını çalıştırır ve atomik olarak kurar. Tam yama sürümü gerektirir (ör. `1.25.0`).
- `craft toolchain use <version>`: `.craft.yaml` içindeki `toolchain` değerini sabitler (gerekirse indirir).
- `craft toolchain list [--remote] [--select-mode]`: Yerel araç zincirlerini disk boyutlarıyla listeler veya `go.dev` sürümlerine etkileşimli olarak göz atar.
- `craft toolchain remove <version>`: Kurulu bir araç zinciri dizinini kaldırır.
- `craft toolchain clean [version]`: `~/.craft/cache/archives` içindeki önbelleğe alınmış `.tar.gz`/`.zip` arşivlerini temizler.
