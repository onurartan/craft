# Documento interno de diseño del sistema UI/UX
**Público objetivo**: Ingenieros frontend / Equipo interno
**Alcance**: `docs/index.html` (Página de inicio) y `docs/docs.html` (SPA de documentación)

Este documento sirve como fuente única de verdad para el estilo, la arquitectura y los patrones de interacción de los recursos web de Craft.

---

## 1. Filosofía estética principal

El diseño busca transmitir solidez, rendimiento y modernidad, tomando inspiración directa de referentes como **Vercel**, **Linear** y **Stripe Docs**.

**Los tres pilares de esta interfaz son:**
1. **Oscuridad absoluta**: Uso de `#000000` (negro puro) en lugar de grises oscuros para el fondo base. Esto maximiza el contraste y hace destacar los efectos de brillo neón.
2. **Glassmorphism (sutil)**: Efectos minimalistas de vidrio esmerilado en lugar de sombras pesadas.
3. **Tipografía por encima de gráficos**: Uso de pesos tipográficos y espaciado negativo entre letras (`tracking-tight`) para establecer jerarquía en lugar de depender de bordes o cajas de color.

---

## 2. Arquitectura de la paleta de colores

Prescindimos de los grises predeterminados de Tailwind en favor de una escala monocroma hecha a medida combinada con blancos puros de baja opacidad.

### Colores base
- `bg-[#000000]`: Fondo raíz absoluto (`body`).
- `bg-[#0A0A0A]`: Color principal de «superficie» (tarjetas, paneles, barra de navegación). Aporta el contraste justo sobre el fondo negro puro.
- `bg-[#050505]`: Color de «subsuperficie» (usado en la barra lateral izquierda estilo IDE) para crear profundidad interior.

### Acentos y bordes
30
<truncated 3389 bytes>
Arquitectura de aplicación (SPA) (`docs.html`)

El portal de documentación es una SPA del lado del cliente construida sin React ni Vue, apoyándose únicamente en Alpine.js y las API del navegador.

### La máquina de estados (`docsApp()`)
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

### Enrutamiento y enlaces profundos (*deep linking*)
Aprovechamos la API de Hash del navegador para que los usuarios puedan guardar marcadores de páginas específicas.
1. El usuario hace clic en un enlace -> se ejecuta `loadDoc(doc)`.
2. Actualizamos la URL sin recargar: `window.history.pushState(null, '', '#' + doc.name.replace('.md', ''));`
3. Escuchamos cambios manuales en la URL (botones Atrás/Adelante): `window.addEventListener('hashchange', ...)`

### Pipeline de análisis de Markdown
1. **Fetch**: Descarga el texto sin procesar desde la API de GitHub o una ruta local.
2. **Parse**: Pasa el texto sin procesar a `marked.parse()`.
3. **Inject**: Asigna `this.mdContent = html`. Alpine.js lo inyecta mediante `x-html="mdContent"`.
4. **Highlight**: Espera la actualización del DOM (`$nextTick`) y luego ejecuta `Prism.highlightAllUnder(document.getElementById('markdown-content'))`.

### El contenedor de contenido
```html
<article class="prose prose-invert prose-sm md:prose-base max-w-none">
```
Usamos el plugin de tipografía de Tailwind (`@tailwindcss/typography`).
- `prose-invert` aplica automáticamente el estilo oscuro al HTML generado desde Markdown (H1, p, ul, strong).
- Sobrescribimos de forma agresiva los valores predeterminados de `prose` en la etiqueta `<style>` para ajustarlos a nuestra tipografía personalizada (eliminando subrayados en los enlaces, ajustando márgenes y forzando a Prism.js a renderizar los bloques de código con fondo transparente).
