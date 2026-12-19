# Hot-Reload ile Geliştirme (`craft dev`)

`craft dev`, proje dosyalarınızı izler, değişikliklerde yeniden derler ve ikili dosyanızı otomatik olarak yeniden başlatır.

```bash
craft dev
craft dev -race -- --port 8080
```

Tüm yerel `go build` bayrakları (`-race`, `-buildvcs=false`, `-tags=dev` gibi) `--` öncesine yerleştirilebilir; uygulama argümanları ise `--` sonrasından iletilir.

---

## Nasıl Çalışır?

1. **Özyinelemeli izleme + dinamik alt dizinler**: Çalışma alanını `filepath.WalkDir` ile tarar ve izlenen dizinleri `fsnotify` üzerine kaydeder. `craft dev` çalışırken yeni bir paket dizini oluşturduğunuzda Craft, yeniden başlatmaya gerek kalmadan bu dizini otomatik olarak izlemeye başlar.
2. **Olay debounce mekanizması**: Çok dosyalı IDE kaydetmeleri sırasında gereksiz derlemelerden kaçınmak için, ilgili son dosya değişikliğinden sonra yeniden derlemeden önce `delay_ms` (varsayılan `500` ms) kadar bekler.
3. **Yaşam döngüsü kancaları**: Her yeniden yükleme döngüsünde derlemeden önce `scripts.pre_build`, başarılı derlemeden sonra `scripts.post_build` kancalarını çalıştırır.
4. **Geçici ikililer**: Çalışma alanınızı temiz tutmak için işletim sisteminin geçici dizinine (`craft-dev-<name>-<timestamp>`) derler; her yeniden derlemede ve `SIGINT`/`SIGTERM` sinyallerinde eski ikiliyi siler.
5. **Otomatik kurulum yeniden denemesi**: `auto_install: true` iken yeni eklenmiş eksik bir modül yüzünden yeniden yükleme başarısız olursa, Craft bir kez `go mod tidy` çalıştırır ve derlemeyi otomatik olarak yeniden dener.

---

## Yapılandırma

İzleme davranışını `.craft.yaml` içinde özelleştirin:

```yaml
dev:
  watch:
    delay_ms: 500
    include_exts: ["go", "html", "tpl", "env", "yaml"]
    exclude_dirs: ["bin", "tmp", "vendor", "node_modules", ".git", "assets", "testdata"]
    exclude_files: [".craft.yaml", ".version"]
```

- `exclude_dirs`, hem dizin taban adlarıyla (ör. `node_modules`) hem de göreli yollarla (ör. `web/dist`) eşleşir.
- `exclude_files`, tam dosya adlarıyla veya dosya adı sonekleriyle (ör. `_test.go`) eşleşir.

---

## Sorun Giderme

### Linux `inotify` İzleme Limiti
Linux'ta büyük depolar varsayılan `fs.inotify.max_user_watches` limitini (genellikle `8192`) aşabilir. Mevcut limitinizi `craft doctor` ile kontrol edin ve gerekirse artırın:

```bash
echo fs.inotify.max_user_watches=524288 | sudo tee -a /etc/sysctl.conf
sudo sysctl -p
```

### Artık Geçici İkilileri Temizleme
Bir oturum `SIGKILL` ile aniden sonlandırıldıysa, geride kalan geçici ikilileri şu komutlarla temizleyebilirsiniz:

```bash
craft clean        # Current project only
craft clean --all  # All Craft projects on this machine
```
