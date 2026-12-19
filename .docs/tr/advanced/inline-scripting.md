# Satır İçi Go Betik Çalıştırma

Bağımsız `.go` dosyalarını harici import'larla birlikte doğrudan çalıştırın — yerel `go.mod` veya proje kurulumu gerekmez:

```bash
craft run --script script.go
craft run --script script.go --count=5 --dry-run
```

Betik dosya adından sonraki tüm argümanlar doğrudan Go programına iletilir.

---

## Önbellekleme ve Yürütme Nasıl Çalışır?

Craft, yinelenen çalıştırmaların bağımlılık çözümlemeyi atlayıp hemen başlaması için her betiği deterministik bir önbellek dizininde izole eder:

1. Betiğin normalleştirilmiş mutlak yolunun SHA-256 özetinden bir **önbellek kimliği** hesaplar ve izole modülü `~/.craft/script-cache/<cache-id>/` altına yerleştirir.
2. Bir **içerik özeti** (betik dosya içeriğinin SHA-256 özeti) hesaplar ve `.craft-content-hash` ile karşılaştırır:
   - **Önbellek isabeti (değişmemiş dosya):** `go mod tidy` adımını atlar ve hemen `go run <script.go> [args...]` çalıştırır.
   - **Önbellek ıskası (ilk çalıştırma veya düzenlenmiş dosya):** Betiği önbellek dizinine kopyalar, eksikse `go.mod` (`craft-inline`) dosyasını başlatır, import edilen paketleri çözümleyip indirmek için `go mod tidy` çalıştırır, `.craft-content-hash` dosyasını günceller ve betiği yürütür.
3. Önbellek dizininin değiştirilme zamanını günceller ve **24 saatten** eski etkin olmayan betik önbelleklerini temizleyen pasif arka plan çöp toplama işlemini çalıştırır.

Mevcut çalışma dizininde `toolchain` yapılandırılmış bir `.craft.yaml` varsa, betik o sabitlenmiş Go araç zinciri (`GOTOOLCHAIN=local`) kullanılarak yürütülür.

---

## Örnek Betik

```go
package main

import (
	"fmt"
	"os"

	"github.com/pterm/pterm"
)

func main() {
	pterm.Success.Printf("Arguments: %v\n", os.Args[1:])
	fmt.Println("Executed from isolated cached module.")
}
```

Şu şekilde çalıştırın:

```bash
craft run --script example/script.go --hello world
```

İlk çalıştırmada Craft, `github.com/pterm/pterm` paketini betiğin izole önbelleğine indirir ve dosyayı çalıştırır. Düzenleme yapılmayan sonraki çalıştırmalarda doğrudan önbellekten anında çalışır.
