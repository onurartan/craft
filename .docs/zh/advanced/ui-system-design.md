# 内部 UI/UX 系统设计文档
**目标受众**：前端工程师 / 内部团队
**适用范围**：`docs/index.html`（落地页）与 `docs/docs.html`（文档 SPA）

本文档是 Craft Web 资产在样式规范、前端架构及交互模式方面的唯一事实来源。

---

## 1. 核心视觉哲学

整体设计旨在传递可靠性、高性能与现代感——直接汲取了 **Vercel**、**Linear** 与 **Stripe Docs** 等行业标杆的设计理念。

**本套 UI 的三大支柱：**
1. **极致纯黑**：使用 `#000000`（纯黑）而非深灰作为基础背景色，以最大化对比度并突出霓虹发光效果。
2. **克制的毛玻璃质感（Glassmorphism）**：采用极简磨砂玻璃效果，而非厚重的阴影。
3. **排版优先于图形装饰**：通过字重变化和紧凑负字距（`tracking-tight`）建立信息层级，而不是依赖边框或彩色色块。

---

## 2. 色彩体系架构

我们弃用了 Tailwind 默认灰阶，转而采用定制的单色色阶并配合低透明度纯白叠加。

### 基础色
- `bg-[#000000]`：绝对根背景色（`body`）。
- `bg-[#0A0A0A]`：主“表面”色（卡片、面板、导航栏），在纯黑背景上提供恰到好处的层次抬升。
- `bg-[#050505]`：“次表面”色（用于 IDE 左侧边栏），营造内部纵深感。

### 强调色与边框
30
<truncated 3389 bytes>
单页应用（SPA）架构（`docs.html`）

文档门户是一个不依赖 React/Vue 的纯客户端 SPA，仅基于 Alpine.js 与原生浏览器 API 构建。

### 状态机（`docsApp()`）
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

### 路由与深度链接
我们利用浏览器的 Hash API，让用户可以直接收藏特定文档页面。
1. 用户点击链接 -> 触发 `loadDoc(doc)`。
2. 在不刷新页面的情况下更新 URL：`window.history.pushState(null, '', '#' + doc.name.replace('.md', ''));`
3. 监听手动 URL 变更（浏览器前进/后退按钮）：`window.addEventListener('hashchange', ...)`

### Markdown 解析流水线
1. **获取（Fetch）**：从 GitHub API 或本地路径拉取原始文本。
2. **解析（Parse）**：将原始文本传入 `marked.parse()`。
3. **注入（Inject）**：设置 `this.mdContent = html`，由 Alpine.js 通过 `x-html="mdContent"` 注入 DOM。
4. **语法高亮（Highlight）**：等待 DOM 更新（`$nextTick`）后，执行 `Prism.highlightAllUnder(document.getElementById('markdown-content'))`。

### 内容容器
```html
<article class="prose prose-invert prose-sm md:prose-base max-w-none">
```
我们使用 Tailwind 的排版插件（`@tailwindcss/typography`）。
- `prose-invert` 自动为深色模式下的 Markdown HTML 元素（H1、p、ul、strong）应用样式。
- 我们在 `<style>` 标签中对 `prose` 默认样式进行了深度覆盖，以匹配定制排版规范（移除链接下划线、收紧外边距，并强制由 Prism.js 接管透明背景的代码块渲染）。
