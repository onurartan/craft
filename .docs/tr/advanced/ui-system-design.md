# Dahili UI/UX Sistem Tasarımı Belgesi
**Hedef Kitle**: Frontend Mühendisleri / Dahili Ekip
**Kapsam**: `docs/index.html` (Açılış Sayfası) ve `docs/docs.html` (Dokümantasyon SPA)

Bu belge, Craft web varlıklarının stil, mimari ve etkileşim desenleri için tek doğruluk kaynağıdır.

---

## 1. Temel Estetik Felsefe

Tasarım; **Vercel**, **Linear** ve **Stripe Docs** gibi standart belirleyicilerden doğrudan ilham alarak güven, performans ve modernlik hissi verecek şekilde kurgulanmıştır.

**Bu arayüzün üç temel dayanağı:**
1. **Mutlak Karanlık**: Temel arka plan için koyu griler yerine `#000000` (saf siyah) kullanımı. Bu yaklaşım kontrastı en üst düzeye çıkarır ve neon parıltı efektlerini öne çıkarır.
2. **Cam Efektleri (İncelikli Glassmorphism)**: Ağır gölgeler yerine minimalist buzlu cam efektleri.
3. **Grafikler Yerine Tipografi**: Kenarlıklara veya renkli kutulara yaslanmak yerine hiyerarşi kurmak için yazı tipi ağırlıklarının ve negatif harf aralığının (`tracking-tight`) kullanılması.

---

## 2. Renk Paleti Mimarisi

Varsayılan Tailwind grileri yerine, düşük opaklıklı saf beyazlarla harmanlanmış özel bir monokrom ölçek tercih edilmiştir.

### Temel Renkler
- `bg-[#000000]`: Mutlak kök arka plan (`body`).
- `bg-[#0A0A0A]`: Birincil "Yüzey" rengi (Kartlar, Paneller, Gezinme Çubuğu). Saf siyah arka plandan ayrışacak kadar hafif bir yükselti sağlar.
- `bg-[#050505]`: İç derinlik oluşturmak için kullanılan "Alt yüzey" rengi (IDE sol kenar çubuğu).

### Vurgular ve Kenarlıklar
30
<truncated 3389 bytes>
plication (SPA) Mimarisi (`docs.html`)

Dokümantasyon Portalı, React/Vue olmadan yalnızca Alpine.js ve tarayıcı API'lerine dayanan istemci taraflı bir SPA'dır.

### Durum Makinesi (`docsApp()`)
```javascript
function docsApp() {
  return {
    docs: [],          // Flat list of markdown files
    groups: [],        // Categorized docs for the sidebar
    activeDoc: null,   // The currently selected markdown document
    mdContent: '',     // The rendered HTML from Marked.js
    isLoading: true,   // Controls loading skeletons
  }
}
```

### Yönlendirme ve Derin Bağlantılar (Deep Linking)
Kullanıcıların belirli sayfaları yer imlerine ekleyebilmesi için tarayıcının Hash API'sinden yararlanılır.
1. Kullanıcı bir bağlantıya tıklar -> `loadDoc(doc)` çalışır.
2. Sayfayı yenilemeden URL güncellenir: `window.history.pushState(null, '', '#' + doc.name.replace('.md', ''));`
3. Manuel URL değişiklikleri (Geri/İleri düğmeleri) dinlenir: `window.addEventListener('hashchange', ...)`

### Markdown Ayrıştırma Hattı
1. **Getirme (Fetch)**: GitHub API veya yerel yoldan ham metin indirilir.
2. **Ayrıştırma (Parse)**: Ham metin `marked.parse()` işlevine iletilir.
3. **Enjekte Etme (Inject)**: `this.mdContent = html` atanır. Alpine.js bunu `x-html="mdContent"` aracılığıyla enjekte eder.
4. **Söz Dizimi Vurgulama (Highlight)**: DOM güncellemesi beklenir (`$nextTick`), ardından `Prism.highlightAllUnder(document.getElementById('markdown-content'))` çalıştırılır.

### İçerik Kapsayıcısı
```html
<article class="prose prose-invert prose-sm md:prose-base max-w-none">
```
Tailwind'in Typography eklentisi (`@tailwindcss/typography`) kullanılır.
- `prose-invert`, markdown HTML çıktısını (H1, p, ul, strong) koyu mod için otomatik olarak stillendirir.
- Özel tipografimize uyması için `<style>` etiketi içinde `prose` varsayılanları agresif biçimde geçersiz kılınır (bağlantılardaki alt çizgiler kaldırılır, kenar boşlukları sıkılaştırılır ve Prism.js'in kod bloklarını şeffaf arka planlarla işlemesi sağlanır).
