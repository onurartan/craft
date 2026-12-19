# Paket Yönetimi ve Go Sarmalayıcıları

Craft, Go'nun modül komutlarını (`go get`, `go mod`, `go install`) kayıt defteri kısaltmaları ve otomatik `go mod tidy` ile sarmalarken her zaman projenizin sabitlenmiş `.craft.yaml` araç zincirine uyar.

---

## Kayıt Defteri Kısaltmaları

Kısaltmalar `craft add`, `craft remove` ve `craft install` komutlarında otomatik olarak genişletilir:

| Önek | Genişlediği Adres | Örnek |
| :--- | :--- | :--- |
| `gh:` | `github.com/` | `gh:gofiber/fiber/v2` → `github.com/gofiber/fiber/v2` |
| `gl:` | `gitlab.com/` | `gl:org/pkg` → `gitlab.com/org/pkg` |
| `bb:` | `bitbucket.org/` | `bb:org/pkg` → `bitbucket.org/org/pkg` |
| `x:` | `golang.org/x/` | `x:crypto` → `golang.org/x/crypto` |
| `in:` | `gopkg.in/` | `in:yaml.v3` → `gopkg.in/yaml.v3` |

---

## Bağımlılık Ekleme ve Kaldırma

### `craft add`
Yerel Go bayraklarını (`-u`, `-t`, `-v`) ileterek `go get` ardından `go mod tidy` çalıştırır:

```bash
craft add gh:gofiber/fiber/v2
craft add -u gh:joho/godotenv x:sync
```

### `craft remove`
`go get <pkg>@none` ile paketleri kaldırır ve `go mod tidy` çalıştırır:

```bash
craft remove gh:joho/godotenv
```

### Otomatik Modül Çözümleme (`auto_install`)
`.craft.yaml` içinde `auto_install: true` olduğunda (varsayılan), `craft build`, `craft run`, `craft dev` veya yerel `craft install` eksik bir modül ya da `go.sum` girdisi nedeniyle başarısız olursa Craft bir kez `go mod tidy` çalıştırır ve derlemeyi otomatik olarak yeniden dener. Çalıştırma bazında devre dışı bırakmak için `--no-auto-install` kullanın.

---

## Bağımlılıkları Senkronize Etme (`craft sync`)

`craft sync`, sırayla `go mod tidy`, `go mod download` ve `go mod verify` komutlarını çalıştırır; ardından eklenen, kaldırılan ve güncellenen modüllerin özetini yazdırır:

```bash
craft sync
```

---

## İkilileri Kurma (`craft install` / `craft i`)

`craft install`, yerel `go install` bayraklarını (`-p`, `-buildvcs=false`, `-ldflags`, `-tags`, `-race`, `-v`) koruyarak hem yerel projeleri hem de uzak Go araçlarını destekler:

```bash
# Local project install (applies .craft.yaml flags such as strip_debug, trimpath, version_pkg)
craft install
craft install -ldflags="-X main.commit=abc123" .
craft install ./cmd/server

# Remote tool install (expands aliases, appends @latest when version is omitted,
# and does NOT inject local .craft.yaml flags into third-party tools)
craft install gh:air-verse/air
craft install golang.org/x/tools/gopls@v0.16.0
```

---

## Doğrudan Go İletimi (`craft go`)

Özel bir Craft sarmalayıcısı bulunmayan herhangi bir Go alt komutu için (`go env`, `go work`, `go list`, `go doc`, `go tool`, `go mod graph`, `go fix` vb.), komutu doğrudan projenin sabitlenmiş araç zinciri üzerinden çalıştırmak için `craft go` kullanın:

```bash
craft go env GOVERSION
craft go mod graph
craft go list -m all
craft go tool pprof cpu.prof
```
