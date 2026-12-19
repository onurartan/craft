# Mimariye Genel Bakış

Craft, yerel `go` araç zincirinin yerini almak yerine onu sarmalayan tek ikilili (single-binary) bir Go CLI aracıdır. Tüm proje davranışları `.craft.yaml` dosyasından okunur, isteğe bağlı profiller ve CLI bayraklarıyla birleştirilerek izole Go alt süreçlerine aktarılır.

---

## Üst Düzey Çalıştırma Akışı

```mermaid
graph TD
    A["CLI Çağrısı"] --> B["Cobra Yönlendiricisi ve Yerel Go Bayrak Ayrıştırıcısı"]
    B --> C[".craft.yaml + Profil + CLI Geçersiz Kılmalarını Yükle"]
    C --> D["Araç Zinciri Çözümleyicisi"]
    D --> D1["go.work / go.mod Doğrula"]
    D --> D2["İzole Ortam Oluştur (GOTOOLCHAIN=local, GOROOT, PATH)"]
    D2 --> E{"Komut Motoru"}

    E -->|craft build| F["Eşzamanlı Çok Hedefli Derleyici"]
    E -->|craft run| G["Çalıştırma Motoru + Çıktı İzolasyonu"]
    E -->|craft dev| H["fsnotify İzleyici + Debouncer"]
    E -->|craft task / global| I["Görev Çalıştırıcısı + Global Kayıt Defteri"]
    E -->|craft go / test / install| J["Go Araç Zinciri Sarmalayıcıları"]
```

---

## Yapılandırma Öncelik Sırası

Bir derleme komutu çalıştığında ayarlar katı bir sırayla birleştirilir; böylece CI hatları `.craft.yaml` dosyasını değiştirmeden yerel varsayılanları geçersiz kılabilir:

1. **CLI bayrakları** (en yüksek öncelik, ör. `--out dist`, `-buildvcs=false`, `-- -v`)
2. **Derleme profili** (`craft build -P release`)
3. **Proje `.craft.yaml` dosyası**
4. **Yerleşik varsayılanlar** (en düşük öncelik)

---

## Temel Alt Sistemler

### 1. Araç Zinciri Çözümleyicisi ve İzolasyon (`toolchain.go`)
Craft tarafından başlatılan her `go` alt süreci tek bir çözümleyiciden (`ResolveToolchain`) geçer:
- Sabitlenmiş sürümleri normalleştirir (`go1.25.0` gibi açık yama sürümlerini zorunlu kılar).
- `go.work` (`GOWORK=off` değilse) ve `entry_point` konumundan başlayarak en yakın `go.mod` dosyasını kontrol eder; bunlardan biri `.craft.yaml` içinde sabitlenenden daha yeni bir Go sürümü gerektiriyorsa erken hata verir.
- Eksik araç zincirlerini sürüm bazlı çapraz platform dosya kilitleri (Unix'te `flock`, Windows'ta `LockFileEx`) altında indirir, resmi `go.dev` SHA-256 sağlama toplamlarını doğrular, aynı dosya sisteminde güvenli biçimde açar, boş bir geçici dizinde `GOTOOLCHAIN=local` ile `go version` doğrulaması yapar, tamamlanma işaretçisini yazar ve atomik olarak `~/.craft/toolchains/<version>` dizinine taşır.
- Doğrudan `<toolchainDir>/bin/go` ikilisini `GOTOOLCHAIN=local`, `GOROOT` ve `PATH` başına eklenmiş `<toolchainDir>/bin` ile çağırır.

### 2. Derleme Motoru (`builder.go`)
- `platforms` veya `build_all` hedeflerini çözümler ve bunları deterministik sırada eşzamanlı olarak derler.
- Craft varsayılanlarını (`-trimpath`, `-s -w`, `-X` sürüm enjeksiyonu, `tags`), `build_flags` ve CLI yerel `go build` bayraklarıyla birleştirir (`all=-N` gibi desen kapsamlı `-ldflags` değerlerini korur, `-C` bayrağını en başa yerleştirir ve `-race`/`-msan`/`-asan` için `CGO_ENABLED=1` etkinleştirir).
- `craft run` için etkin Go derleme bayraklarını `craft build` ile karşılaştırır: aynı bayraklarda `./bin/<app>` yeniden kullanılır; farklı bayraklarda (`-race` gibi) üretim ikililerinin üzerine yazılmaması için ikili dosya `./.craft/bin/<app>` altında izole edilir.
- `auto_install: true` iken derleme eksik modüller veya `go.sum` girdileri nedeniyle başarısız olursa bir kez `go mod tidy` çalıştırır ve yeniden dener.

### 3. Görev Çalıştırıcısı ve Global Kayıt Defteri (`task_runner.go`, `global.go`)
- `commands:` altında tanımlanan görevleri `craft task` (kısa adı `craft t`) aracılığıyla çalıştırır; metin dizelerini, sıralı dizileri, iç içe görev gruplarını, işletim sistemi haritalarını, `$` görev referanslarını (derinlik sınırı 4), makroları (`{OS}`, `{ARCH}`, `{WORKSPACE_ROOT}`, `{CALLER_DIR}`, `{APP_BIN_PATH}`, `{ARGS}`) ve `commands.envs` tanımlarını destekler.
- `craft global`, `~/.craft/projects.yaml` dosyasını (geçici dosya + `os.Rename` ile atomik yazılan sürümlenmiş liste şeması) yönetir; böylece `craft task -g <project>` herhangi bir dizinden görev çalıştırabilir. Hedef projenin kendi `.craft.yaml` dosyası tek doğruluk kaynağı olarak kalır; görevler `cmd.Dir` hedef proje köküne ve `CRAFT_CALLER_DIR` çağıranın çalışma dizinine ayarlı olarak çalışır.

### 4. Hot-Reload İzleyicisi (`watcher.go`)
- Özyinelemeli dizin keşfi (`filepath.WalkDir`) ve yeni oluşturulan alt dizinlerin dinamik izlenmesiyle birlikte `fsnotify` kullanır.
- Hızlı IDE kaydetme dalgalarını debounce eder (`delay_ms`, varsayılan 500 ms), `pre_build` / `post_build` kancalarını tetikler, işletim sistemi geçici dosyasına derler ve yeniden derleme veya `SIGINT`/`SIGTERM` sırasında çalışan alt süreci ve geçici ikiliyi temizler.

### 5. Varlık Küçültücü ve Satır İçi Betikler (`minifier.go`, `tools.go`)
- **Küçültücü (Minifier)**: Yapılandırılmış web varlıklarını `tdewolff/minify/v2` kullanarak `<dir>_min` içine sıkıştırır ve RAM kullanımını sabit tutmak için küçültülemeyen dosyaları `io.Copy` ile akış halinde kopyalar.
- **Satır içi betikler**: `craft run --script <file.go>`, `~/.craft/script-cache/` altında normalleştirilmiş yol ve SHA-256 içerik özeti başına izole bir modülü önbelleğe alır; yalnızca içerik değiştiğinde `go mod tidy` çalıştırır ve 24 saatten eski önbellekleri pasif olarak temizler.

---

## Çıktı Akışı Sözleşmesi

Komutların pipe ve betiklerde güvenle birleştirilebilmesi için Craft, tanılama çıktılarını program çıktısından ayırır:
- **Craft durum, uyarı, hata ve `craft run` / `craft global` / `craft doctor` mesajları** `stderr` akışına yazılır (TTY algılaması ve `NO_COLOR` dikkate alınır).
- **Uygulama ve görev çıktıları** dokunulmadan doğrudan `stdout` / `stderr` akışına yönlendirilir.
