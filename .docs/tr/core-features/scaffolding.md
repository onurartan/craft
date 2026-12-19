# Proje İskele Oluşturma ve Başlatma

Craft, `.craft.yaml` kurulumunu iki şekilde sağlar: gömülü şablonlardan yeni bir proje oluşturma (`craft create`) veya mevcut bir Go kod tabanını benimseme (`craft init`).

---

## Yeni Bir Proje Oluşturma (`craft create`)

Etkileşimli sihirbazı başlatın:

```bash
craft create
```

Craft sizden şu bilgileri ister:
1. **Proje türü**:
   - **REST API Sunucusu** — Yönlendirme ve yapılandırmaya sahip Fiber veya Gin başlangıç şablonu
   - **CLI Aracı** — Kök ve alt komut taslaklarını içeren Cobra CLI başlangıç şablonu
2. **Modül / proje adı** (ör. `my-api`)
3. **Çıktı dizini** (varsayılan `./<project-name>`)

Craft gömülü şablonları işler, `go mod init` ve `go mod tidy` çalıştırır ve yeni dizin için yapılandırılmış bir `.craft.yaml` dosyası oluşturur. Temiz bir şekilde iptal etmek için herhangi bir istemde `Ctrl+C` tuşlarına basın.

---

## Mevcut Bir Projeyi Benimseme (`craft init`)

Mevcut bir Go projesinin kök dizininde `craft init` çalıştırın:

```bash
craft init            # Auto-detect name from go.mod or directory name
craft init my-binary  # Specify output binary name explicitly
```

`craft init` neler yapar:
1. `go.mod` içindeki `module` satırından proje adını algılar (veya mevcut dizinin taban adına geri döner).
2. `entry_point` değerini (`.` veya `./cmd/<name>`) ayarlamak için kökteki `main.go` dosyasını veya `cmd/<name>/main.go` yolunu tarar.
3. Yerel Go sürümünüzü (`-X:nodwarf5` gibi `GOEXPERIMENT` soneklerini soyarak) algılar ve `toolchain` alanını ayarlar.
4. `.craft.yaml` dosyasını ve mevcut değilse varsayılan bir `.version` dosyasını (`0.1.0`) yazar.

### Mevcut Bir Yapılandırmayı Onarma (`craft init fix`)

Eski bir `.craft.yaml` dosyasında `commands:` bölümü eksikse, mevcut ayarları veya yorumları ezmeden güvenle bir başlangıç bloğu ekleyin:

```bash
craft init fix
```
