# Araç Zinciri İzolasyonu

Craft, `~/.craft/toolchains` altında proje bazlı Go araç zincirlerini yönetir; böylece sistem genelindeki Go kurulumlarını değiştirmeden her geliştiricinin ve CI çalıştırıcısının `.craft.yaml` içinde bildirilen tam Go sürümüyle derleme yapmasını garanti eder.

---

## 1. Go Sürümünü Sabitleme

`.craft.yaml` dosyasına tam bir yama sürümü ekleyin (hem `go1.25.0` hem de `1.25.0`, `go1.25.0` biçimine normalleştirilir):

```yaml
toolchain: "go1.25.0"
```

Veya CLI üzerinden sabitleyin:

```bash
craft toolchain use 1.25.0
```

> [!IMPORTANT]
> Derlemelerin yama sürümleri arasında sessizce kaymaması için `1.25` veya `go1.25` gibi yalnızca minör sürüm içeren değerler bilinçli olarak reddedilir. Her zaman açık bir yama sürümü (ör. `go1.25.0`) veya geçerli bir ön sürüm (ör. `go1.25rc1`) belirtin.

---

## 2. Araç Zincirlerini Yönetme (`craft toolchain`)

| Komut | Açıklama |
| :--- | :--- |
| `craft toolchain` | Etkin proje kuralını, çözümlenen Go motorunu ve hızlı komutları gösterir |
| `craft toolchain install <ver>` | `<ver>` sürümünü indirir, SHA-256 ve `go version` doğrulamasını yapar ve kurar |
| `craft toolchain install --remote` | `go.dev` üzerinden sürüm seçip kurmak için etkileşimli menü açar |
| `craft toolchain install <ver> --no-cache` | `~/.craft/cache/archives` önbelleğini atlar ve yeniden indirir |
| `craft toolchain use <ver>` | `<ver>` sürümünü `.craft.yaml` içinde sabitler (eksikse otomatik kurar) |
| `craft toolchain list` | Kurulu araç zincirlerini disk kullanımı ve etkin işaretçisiyle listeler |
| `craft toolchain list --remote` | `go.dev` üzerindeki mevcut sürümlere göz atar |
| `craft toolchain list --select-mode` | Yerel kurulu araç zincirleri arasında etkileşimli geçiş yapar |
| `craft toolchain remove <ver>` | `~/.craft/toolchains` içinden kurulu bir araç zinciri dizinini siler |
| `craft toolchain clean [ver]` | `~/.craft/cache/archives` içindeki önbellekli arşiv(ler)i temizler |

---

## 3. İzolasyon ve Güvenlik Garantileri

### Katı Alt Süreç Ortamı
Craft tarafından çalıştırılan her `go` komutu ve görev, tek bir ortam oluşturucudan (`ResolveToolchain` / `BuildToolchainEnvForDir`) geçer:
- Ana makinenin `PATH` değişkenine güvenmek yerine doğrudan `<toolchainDir>/bin/go` ikilisini çağırır.
- **`GOTOOLCHAIN=local`** zorunlu kılar; `go env -w` veya `$GOROOT/go.env` ayarlarını geçersiz kılarak Go'nun Craft'tan habersiz sürüm indirmesini veya değiştirmesini engeller.
- **`GOROOT`** değerini izole araç zinciri dizinine ayarlar ve **`<toolchainDir>/bin`** yolunu `PATH` başına ekler (böylece `go generate` ve kabuk görevleri gibi alt süreçler de sabitlenmiş `go` sürümünü çözümler).
- `GOPATH`, `GOROOT` ile aynı dizine çözümleniyorsa `stderr` akışında uyarı verir.
- Global görevlerde (`craft task -g <project>`), araç zincirini kesinlikle **hedef projenin** `.craft.yaml` dosyasından çözümler.

### Sağlama Toplamları, Kilitleme ve Atomik Kurulum
1. **Sürüm bazlı dosya kilitleri**: Aynı sürüm için eşzamanlı indirmeler (goroutine'ler veya ayrı Craft süreçleri arasında), çift kontrollü kilitleme ile `~/.craft/toolchains/.locks/<version>.lock` dosyası üzerinde sıralanır (Unix'te `flock`, Windows'ta `LockFileEx`).
2. **Resmi SHA-256 doğrulaması**: Craft, `go.dev/dl/?mode=json&include=all` adresinden resmi `sha256` özetini alır ve arşiv açılmadan önce indirilen veya önbellekten okunan her arşivi doğrular. Uyuşmazlık durumunda işlem derhal iptal edilir ve geçici dosyalar silinir.
3. **Sertleştirilmiş arşiv açma**: Baştaki `go/` klasörünü soyar, Unix çalıştırılabilir (`+x`) izinlerini korur ve `..` dizin geçişi, mutlak yollar, Windows sürücü önekleri, kaçan sabit bağlantılar (hardlinks) ile doğrudan veya zincirleme kaçan symlink'leri reddeder.
4. **İzole `go version` kontrolü**: Kurulumu tamamlamadan önce Craft, hiçbir çalışma alanı `go.mod` dosyasının çıktıyı bozmaması için **boş bir geçici dizin** içinde `GOTOOLCHAIN=local` ile `<staged>/bin/go version` komutunu çalıştırır.
5. **Atomik yükseltme**: Arşiv açma işlemi aynı dosya sisteminde `~/.craft/toolchains/.tmp-*` altında yürütülür, `.craft-toolchain-ok` tamamlanma işaretçisi yazılır ve atomik `os.Rename` ile hedefe taşınır. Kesintiye uğramış veya işaretçisi eksik dizinler asla kurulu kabul edilmez.

---

## 4. `go.work` ve `go.mod` Uyumluluk Kontrolleri

Sabitlenmiş bir araç zinciriyle Go'yu başlatmadan önce Craft, sürüm kısıtlarını sırayla doğrular:
1. **`go.work`**: `GOWORK=off` olmadığı sürece, mutlak `GOWORK` ile belirtilen dosyayı veya `entry_point` konumundan yukarı doğru yürüyerek en yakın `go.work` dosyasını kontrol eder.
2. **`go.mod`**: En yakın `go.mod` dosyasını bulmak için etkin `entry_point` dizininden yukarı doğru yürür (`cmd/` veya `services/` altındaki iç içe alt modülleri yakalar).

Bu dosyalardan herhangi biri `.craft.yaml` içinde sabitlenmiş `toolchain` sürümünden kesinlikle daha yüksek bir `go` sürümü bildiriyorsa, Craft sessizce araç zinciri değiştirmek yerine açık bir tanılama mesajıyla sıfır dışı çıkış kodu döndürür:

```text
error: services/api/go.mod requires go1.26.0, but .craft.yaml pins go1.25.0
```

---

## 5. Sorun Giderme

Tam sürüm matrisini (`System Go`, `Craft Toolchain`, `go.mod`, `go.work`, `GOTOOLCHAIN`, `GOROOT`, `GOPATH` ve olası uyumsuzluk uyarılarını) incelemek için `craft doctor` çalıştırın:

```bash
craft doctor
```

Düşük seviyeli Go araç zinciri izlemesi için herhangi bir komutu şu şekilde çalıştırın:

```bash
GODEBUG=toolchaintrace=1 craft build
```
