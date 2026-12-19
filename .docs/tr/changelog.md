# Değişiklik Günlüğü

**Craft** projesindeki tüm önemli değişiklikler burada belgelenir. Craft, [Semantic Versioning](https://semver.org/) standardını takip eder.

---

## v1.0.0 — Kararlı Sürüm

Craft, beta aşamasından (`v1.0.0-beta` / `v1.0.1-beta`) resmi olarak üretime hazır ilk kararlı sürümüne geçiş yapar. Bu sürüm, görev çalıştırmayla ilgili temel mimari belirsizlikleri giderir, yerel `go` bayrakları ve komutlarıyla tam uyumluluk ekler ve araç zinciri, dosya izleyici (watcher) ile küçültücü (minifier) genelindeki performans, eşzamanlılık ve güvenilirlik darboğazlarını düzeltir.

### Geriye Dönük Uyumsuz Değişiklikler

* **`craft run` ve `craft task` (`craft t`) Arasında Net Ayrım**:
  * **`craft run [go-build-flags...] [-- app-args...]`** artık yalnızca Go projenizi derler ve çalıştırır (ek olarak `craft run --script <file.go>` ile satır içi betikleri çalıştırır).
  * **`craft task <name> [args...]`** (kısa adı **`craft t`**) artık yalnızca `.craft.yaml` içindeki `commands:` altında tanımlanan kullanıcı görevlerini çalıştırır. `craft task` / `craft t` argümansız çalıştırıldığında kullanılabilir tüm görevleri listeler; bilinmeyen görevler derleme tetiklemeden sıfır dışı çıkış koduyla sonlanır.
  * `<task>`, `commands:` altındaki bir girdiyle eşleştiğinde (ve `--` sonrasına kaçırılmadığında) `craft run <task>` çağırmak artık görevi çalıştırmaz — bunun yerine stderr'e `error: 'craft run <name>' has been removed. Use 'craft task <name>' (or 'craft t <name>') instead.` mesajını yazdırır ve sıfır dışı çıkış koduyla sonlanır. Aynı ada sahip bir argümanı doğrudan Go ikilinize iletmek için `craft run -- <arg>` kullanın.
  * Craft'ın CLI ad alanını temiz ve çakışmasız tutmak amacıyla kullanımdan kaldırılmış üst düzey özel görev takma adları (`craft <custom-task>`) kaldırıldı.

### `craft run` Çıktısı ve Yapı Çıktısı Güvenliği

* **Minimal Cargo Tarzı Çıktı**: `craft run` çıktısından banner, `INFO Orchestrating...` ve `# Spawning Process:` satırları kaldırıldı. Durum satırları (`Building`, `Finished`, `Running`), projeye göreli yollarla (`./bin/<app>` veya `./.craft/bin/<app>`) ve tam `NO_COLOR`/TTY duyarlılığıyla temiz biçimde `stderr` akışına yazılır; böylece uygulamanızın `stdout` çıktısına dokunulmaz.
* **Otomatik Yapı Çıktısı İzolasyonu**: `craft run`, etkin Go derleme bayraklarını `craft build` ile karşılaştırır. Bayraklar birebir eşleştiğinde `./bin/<app-name>` dosyasını yeniden kullanır; çalıştırmaya özgü bayraklar farklılaştığında (`-race` veya `-gcflags` gibi) `./.craft/bin/<app-name>` yoluna yazar, böylece `./bin/` içindeki üretim çıktıları hata ayıklama/race ikilileri tarafından asla üzerine yazılmaz.

### Global Proje Görevleri (`craft global` & `craft task -g`)

* **Global Proje Kayıt Defteri (`~/.craft/projects.yaml`)**: Kayıtlı Craft projelerini herhangi bir dizinden `craft global add [name] [--force]`, `craft global ls [name]`, `craft global rm [name] [--path <path>]` ve `craft global prune` komutlarıyla yönetin. Atomik yazımlar, sembolik bağlantı (symlink) duyarlı yol tekilleştirme ve aynı adı paylaşan birden fazla proje desteği içeren sürümlenmiş bir liste şeması kullanır.
* **Herhangi Bir Dizinden Görev Çalıştırma**: Yerel bir `.craft.yaml` dosyasına ihtiyaç duymadan `craft task -g <name> <task> [args...]` (veya `craft t --project <name> [--path <path>] ...`) ile kayıtlı bir projenin görevlerini çalıştırın. Komutlar, `cmd.Dir` hedef proje köküne ayarlı olarak çalışır, `CRAFT_CALLER_DIR` / `{CALLER_DIR}` değerlerini dışa aktarır ve hedef projenin sabitlenmiş araç zincirini kullanır. Yinelenen proje adları, TTY terminallerinde etkileşimli bir seçici açar; TTY olmayan/CI ortamlarında ise aday yolları ve `--path` ipuçlarını yazdırarak çıkar.

### Araç Zinciri İzolasyonu ve Güvenlik Sertleştirmesi

* **Katı Alt Süreç İzolasyonu**: Craft tarafından başlatılan her `go` alt süreci artık doğrudan sabitlenmiş `<toolchainDir>/bin/go` yürütülebilir dosyasını çağıran, `GOTOOLCHAIN=local` zorunlu kılan, `GOROOT` değerini ezen, `<toolchainDir>/bin` yolunu `PATH` başına ekleyen ve `GOPATH == GOROOT` durumunda uyarı veren tek bir ortam oluşturucudan geçer.
* **Resmi SHA-256 Doğrulaması ve Güvenli Arşiv Açma**: İndirmeler, arşiv açılmadan önce resmi `go.dev` sürüm SHA-256 sağlama toplamlarını doğrular. `tar.gz` ve `zip` arşiv açma işlemi baştaki `go/` dizinini soyar, Unix çalıştırılabilir (`+x`) izinlerini korur ve dizin geçişi (`..`), mutlak yollar, Windows sürücü yolları, sabit bağlantılar (hardlinks) ile doğrudan veya zincirleme symlink kaçışlarını reddeder.
* **Çapraz Platform Kilitleme ve Atomik Kurulumlar**: Aynı sürüm için eşzamanlı indirmeler, sürüm bazlı dosya kilitleri (Unix'te `flock`, Windows'ta `LockFileEx`), çift kontrollü kilitleme, aynı dosya sisteminde hazırlık (staging), boş bir geçici dizinde izole `go version` doğrulaması, `.craft-toolchain-ok` tamamlanma işaretçisi ve atomik `os.Rename` ile sıralanır.
* **Sürüm Doğrulaması ve `go.mod`/`go.work` Kontrolleri**: Açık yama sürümlerini (ör. `go1.25.0`) zorunlu kılar, `go.work` (`GOWORK=off` değilse) ve `entry_point` konumundan itibaren en yakın `go.mod` dosyasını kontrol eder; bunlardan biri `.craft.yaml` içinde sabitlenenden daha yeni bir Go sürümü gerektiriyorsa açık bir hata ile durur.
* **Geliştirilmiş `craft doctor` Matrisi**: `System Go`, `Craft Toolchain`, `go.mod`, `go.work`, etkin `GOTOOLCHAIN`/`GOROOT`/`GOPATH` değerlerini, uyumsuzluk uyarılarını ve `GODEBUG=toolchaintrace=1` izleme ipuçlarını gösterir.

### Tam Yerel Go Uyumluluğu

* **Her Yerde Yerel `go build` Bayrakları**: `craft build`, `craft dev` ve varsayılan `craft` derlemeleri artık standart `go build` bayraklarını doğrudan komut satırından doğal olarak kabul eder (`-buildvcs=false`, `-race`, `-msan`, `-asan`, `-gcflags`, `-ldflags`, `-asmflags`, `-buildmode`, `-cover`, `-covermode`, `-coverpkg`, `-mod`, `-modfile`, `-overlay`, `-pgo`, `-pkgdir`, `-tags`, `-toolexec`, `-trimpath`, `-a`, `-x`, `-work`, `-json`, `-linkshared`, `-modcacherw` ve `-C` dahil).
* **`--` ile Doğrudan İletim ve Giriş Noktası Geçersiz Kılma**: `-v`, `-n`, `-p` veya `-o` gibi Craft kısaltmalarıyla çakışan tek harfli bayraklar dahil olmak üzere ek Go bayraklarını `craft build -- <go flags...>` ile iletebilirsiniz. Giriş noktasını da doğrudan belirtebilirsiniz (`craft build ./cmd/api`).
* **Akıllı Bayrak Birleştirme**: Kullanıcı `-ldflags` ve `-tags` bayrakları Craft'ın varsayılanlarıyla (ör. `-s -w` ve sürüm enjeksiyonu) temiz biçimde birleştirilir; desen kapsamlı `-ldflags` (`all=-N` gibi) bozulmadan korunur, `-C` Go'nun gerektirdiği şekilde en başa yerleştirilir ve `-race`/`-msan`/`-asan` otomatik olarak `CGO_ENABLED=1` ayarlar.
* **`.craft.yaml` İçinde Kalıcı `build_flags`**: Varsayılan veya profil bazlı `build_flags` (ve profil bazlı `tags`) ayarlarını doğrudan `.craft.yaml` içinde tanımlayın.
* **Yeni `craft go [args...]` Doğrudan İletim Komutu**: Herhangi bir yerel `go` alt komutunu (`env`, `mod`, `work`, `list`, `doc`, `tool`, `fix`, `run` vb.) doğrudan projenin sabitlenmiş Craft araç zinciriyle çalıştırın.
* **Araç Zinciri Sarmalayıcılarında Bayrak İletimi**: `craft install`, `craft tidy`, `craft add`, `craft test`, `craft fmt`, `craft vet` ve `craft gen` artık yerel Go bayraklarını paket adı veya bilinmeyen Cobra bayrağı olarak yanlış yorumlamadan doğru biçimde iletir. `craft test` ayrıca `-v`, `-json` veya `-bench` verildiğinde çıktıyı canlı olarak aktarır.

### Hata Düzeltmeleri (Beta'dan Çözülenler)

* **`craft task` İçinde İç İçe Görevler**: İç içe görev gruplarının (ör. `craft task migrate db --force`) görev ağacında gezinmek yerine `No command defined for OS` hatasıyla başarısız olmasına yol açan hata düzeltildi.
* **Görev Argümanları ve Bayrakları**: Özel görevlere geçirilen bayraklar (ör. `craft task migrate db --force`) artık Cobra'nın bayrak ayrıştırıcısı tarafından reddedilmiyor.
* **Sıfır Dışı Çıkış Kodları ve Görünür Hatalar**:
  * Cobra/komut hatalarının hata mesajı yazdırmadan `1` çıkış koduyla sessizce sonlanmasına yol açan sorun düzeltildi.
  * `craft build` artık herhangi bir hedef derlenemediğinde sıfır dışı çıkış kodu döndürür ve başarısızlık durumunda `post_build` kancalarını atlar.
  * Alt süreç çıkış kodları birebir yansıtılır.
* **Çalışan `auto_install`**: Eksik modüller veya `go.sum` girdileri nedeniyle derleme başarısız olduğunda derlemelerin ve `craft dev` komutunun otomatik olarak `go mod tidy` çalıştırıp bir kez yeniden denemesi için `auto_install` bağlantısı tamamlandı.
* **Araç Zinciri Yöneticisi Düzeltmeleri**:
  * Çok platformlu derlemelerin aynı anda `InstallToolchain` tetiklemesine yol açan eşzamanlılık yarış koşulu (race condition) giderildi.
  * `--no-cache` ayarlı olmasa bile `InstallToolchain` işleminin önbelleğe alınmış arşivleri silmesi ve arşiv açma işleminin durdurulmuş bir spinner üzerinde çalışması düzeltildi.
  * Hazırlık dizini (staging directory) aracılığıyla arşiv açma çökme güvenli hale getirildi; `untar` içine eksik üst dizin oluşturma, `O_TRUNC` ve güvenli symlink işleme eklendi.
  * Askıda kalan bağlantıların sonsuza dek beklemesini önlemek için `go.dev` API ve arşiv indirmelerine HTTP zaman aşımları eklendi.
  * Windows'ta büyük/küçük harfe duyarsız `PATH`/`GOROOT` ortam değişkeni değiştirme işlemi düzeltildi.
* **Hot-Reload (`craft dev`) Düzeltmeleri**:
  * `pre_build` ve `post_build` yaşam döngüsü kancaları belgelendiği şekilde her yeniden yükleme döngüsüne bağlandı.
  * Yeni oluşturulan alt dizinler artık `craft dev` yeniden başlatılmadan dinamik olarak izleniyor.
  * Debounce zamanlayıcı goroutine sızıntıları, olay dosya adı yarış koşulları ve `0ms` gecikme panikleri giderildi.
* **Küçültücü (Minifier) ve Hata Ayrıştırıcı (Error Parser) Düzeltmeleri**:
  * Büyük varlıklarda RAM sıçramalarını önlemek için `minifier.go` içindeki tam dosya `os.ReadFile` kopyaları akış tabanlı `io.Copy` ile değiştirildi ve `minify.dirs` sondaki eğik çizgileri (ör. `public/`) içerdiğinde oluşan sonsuz özyineleme düzeltildi.
  * `error_parser.go` düzenli ifadesi boşluklu dosya yollarını ve Windows sürücü harflerini destekleyecek şekilde düzeltildi, sabit kodlanmış modül yolu soyma işlemi kaldırıldı ve düzenli ifade başlangıçta tek seferde derlenecek hale getirildi.
* **Satır İçi Betik ve İskele Oluşturma Düzeltmeleri**:
  * Araç zinciri doğrulaması başarısız olduğunda `ExecuteInlineScript` içinde oluşabilen nil-pointer panikleri giderildi.
  * `craft create` komutunun `Ctrl+C` iptallerini yok sayması ve `entry_point` yolunu yanlış çalışma dizininden çözümlemesi düzeltildi.
  * `craft doctor` içindeki sözlükbilimsel (lexicographical) Go sürüm karşılaştırması (`go1.9` vs `go1.21`) düzeltildi.
  * `craft irun` komutunun 500 KB altındaki geçerli küçük ikilileri yanlışlıkla reddetmesi düzeltildi.

### Performans İyileştirmeleri

* **Yapay Gecikmeler Kaldırıldı**: `RunGoCommand`, `craft clean`, `craft gen` ve `craft create` genelindeki sabit kodlanmış `300ms–500ms` `time.Sleep` beklemeleri kaldırıldı.
* **Tembel (Lazy) `{GIT_COMMIT}` Değerlendirmesi**: `task_runner` artık yalnızca bir görev gerçekten `{GIT_COMMIT}` referansı içerdiğinde `git rev-parse` çalıştırır.
* **Önbellekli Sistem Go Sürüm Kontrolü**: Her araç zinciri kontrolünde gereksiz `go version` alt süreci başlatılması ortadan kaldırıldı.
* **Daha Hızlı Dizin Taraması**: İzleyici ve küçültücü taramaları `filepath.Walk` yerine önceden indekslenmiş arama haritalarıyla birlikte `filepath.WalkDir` kullanacak şekilde güncellendi.

---

## v1.0.0-beta / v1.0.1-beta

Craft derleme motorunu, `.craft.yaml` bildirimsel yapılandırmasını, izole Go araç zinciri yönetimini, hot-reload izleyicisini, varlık küçültücüyü, satır içi Go betik çalıştırmayı, etkileşimli proje iskele oluşturucuyu ve ilk görev çalıştırıcısı desteğini tanıtan ilk halka açık beta sürümleri.
