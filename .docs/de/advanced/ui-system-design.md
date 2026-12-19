# Internes UI/UX-Systemdesign-Dokument
**Zielgruppe**: Frontend-Entwickler / Internes Team
**Geltungsbereich**: `docs/index.html` (Landing Page) & `docs/docs.html` (Dokumentations-SPA)

Dieses Dokument dient als verbindliche Single Source of Truth für das Styling, die Architektur und die Interaktionsmuster der Craft-Web-Assets.

---

## 1. Zentrale Design-Philosophie

Das Design vermittelt Verlässlichkeit, Performance und Modernität — direkt inspiriert von Benchmarks wie **Vercel**, **Linear** und **Stripe Docs**.

**Die drei Säulen dieser UI sind:**
1. **Absolutes Schwarz**: Verwendung von `#000000` (reines Schwarz) statt dunkler Grautöne als Basishintergrund. Das maximiert den Kontrast und lässt Neon-Glow-Effekte klar hervortreten.
2. **Subtiler Glassmorphismus**: Minimalistische Milchglas-Effekte statt schwerer Schatten.
3. **Typografie vor Grafik**: Hierarchie entsteht über Schriftstärken und negatives Letter-Spacing (`tracking-tight`) statt über Rahmen oder farbige Boxen.

---

## 2. Architektur der Farbpalette

Wir verzichten auf Standard-Tailwind-Grautöne zugunsten einer maßgeschneiderten Monochrom-Skala kombiniert mit halbtransparentem reinem Weiß.

### Basisfarben
- `bg-[#000000]`: Der absolute Root-Hintergrund (`body`).
- `bg-[#0A0A0A]`: Die primäre „Surface“-Farbe (Cards, Panels, Navbar). Sie hebt sich gerade ausreichend vom reinen Schwarz ab.
- `bg-[#050505]`: Die „Sub-surface“-Farbe (verwendet für die linke IDE-Sidebar), um innere Tiefe zu erzeugen.

### Akzente & Rahmen
30
<truncated 3389 bytes>
plication (SPA) Architecture (`docs.html`)

Das Dokumentationsportal ist eine clientseitige SPA ohne React/Vue, die ausschließlich auf Alpine.js und Browser-APIs aufsetzt.

### Die State-Machine (`docsApp()`)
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

### Routing & Deep-Linking
Wir nutzen die Hash-API des Browsers, damit Benutzer gezielt Lesezeichen auf einzelne Seiten setzen können.
1. Benutzer klickt auf einen Link -> `loadDoc(doc)` wird ausgeführt.
2. Wir aktualisieren die URL ohne Reload: `window.history.pushState(null, '', '#' + doc.name.replace('.md', ''));`
3. Wir lauschen auf manuelle URL-Änderungen (Zurück-/Vorwärts-Buttons): `window.addEventListener('hashchange', ...)`

### Markdown-Parsing-Pipeline
1. **Fetch**: Rohtext über die GitHub-API oder einen lokalen Pfad abrufen.
2. **Parse**: Rohtext an `marked.parse()` übergeben.
3. **Inject**: `this.mdContent = html` setzen. Alpine.js injiziert den Inhalt über `x-html="mdContent"`.
4. **Highlight**: DOM-Update abwarten (`$nextTick`) und anschließend `Prism.highlightAllUnder(document.getElementById('markdown-content'))` ausführen.

### Der Content-Container
```html
<article class="prose prose-invert prose-sm md:prose-base max-w-none">
```
Wir nutzen das Typography-Plugin von Tailwind (`@tailwindcss/typography`).
- `prose-invert` stylt das erzeugte Markdown-HTML (H1, p, ul, strong) automatisch für den Dark Mode.
- Wir überschreiben die `prose`-Defaults im `<style>`-Tag gezielt für unsere eigene Typografie (Unterstreichungen von Links entfernen, Abstände straffen und Prism.js Codeblöcke mit transparentem Hintergrund rendern lassen).
