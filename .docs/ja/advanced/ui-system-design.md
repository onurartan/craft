# 内部 UI/UX システム設計ドキュメント
**対象読者**: フロントエンドエンジニア / 内部チーム
**対象範囲**: `docs/index.html`（ランディングページ）および `docs/docs.html`（ドキュメント SPA）

このドキュメントは、Craft の Web アセットにおけるスタイリング、アーキテクチャ、およびインタラクションパターンの唯一の信頼できる情報源（Source of Truth）です。

---

## 1. コア美学・設計思想

**Vercel**、**Linear**、**Stripe Docs** といった業界標準のベンチマークから直接着想を得て、信頼性・パフォーマンス・モダンさを想起させる設計としています。

**この UI を支える 3 つの柱:**
1. **絶対的な暗黒（Absolute Darkness）**: ベース背景にダークグレーではなく `#000000`（純黒）を採用します。これによりコントラストを最大化し、ネオングロー効果を際立たせます。
2. **控えめなグラスモーフィズム（Glassmorphism）**: 重いドロップシャドウではなく、ミニマルなすりガラス表現を使用します。
3. **グラフィックよりタイポグラフィ**: ボーダーや色付きボックスに頼るのではなく、フォントウェイトと負の字間（`tracking-tight`）によって視覚的な階層を構築します。

---

## 2. カラーパレット設計

デフォルトの Tailwind グレーは使用せず、低不透明度の純白を組み合わせたカスタムのモノクロームスケールを採用しています。

### ベースカラー
- `bg-[#000000]`: ルートの絶対背景色（`body`）。
- `bg-[#0A0A0A]`: プライマリ「サーフェス」カラー（カード、パネル、ナビゲーションバー）。純黒の背景からわずかに浮き上がる程度のコントラストを与えます。
- `bg-[#050505]`: 内側の奥行きを生むための「サブサーフェス」カラー（IDE 風の左サイドバーに使用）。

### アクセントとボーダー
30
<truncated 3389 bytes>
plication (SPA) アーキテクチャ（`docs.html`）

ドキュメントポータルは React/Vue を使用せず、Alpine.js とブラウザ標準 API のみで構築されたクライアントサイド SPA です。

### ステートマシン（`docsApp()`）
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

### ルーティングとディープリンク
ユーザーが特定ページをブックマークできるよう、ブラウザの Hash API を活用します。
1. ユーザーがリンクをクリック → `loadDoc(doc)` を実行。
2. リロードなしで URL を更新: `window.history.pushState(null, '', '#' + doc.name.replace('.md', ''));`
3. 手動での URL 変更（戻る・進むボタン）を監視: `window.addEventListener('hashchange', ...)`

### Markdown パースパイプライン
1. **取得（Fetch）**: GitHub API またはローカルパスから生のテキストをダウンロードします。
2. **パース（Parse）**: 生のテキストを `marked.parse()` に渡します。
3. **注入（Inject）**: `this.mdContent = html` を設定します。Alpine.js が `x-html="mdContent"` 経由で注入します。
4. **ハイライト（Highlight）**: DOM 更新（`$nextTick`）を待ってから、`Prism.highlightAllUnder(document.getElementById('markdown-content'))` を実行します。

### コンテンツコンテナ
```html
<article class="prose prose-invert prose-sm md:prose-base max-w-none">
```
Tailwind の Typography プラグイン（`@tailwindcss/typography`）を使用します。
- `prose-invert` により、Markdown から生成された HTML（H1、p、ul、strong）がダークモード向けに自動スタイリングされます。
- カスタムタイポグラフィに合わせるため、`<style>` タグ内で `prose` のデフォルト設定を積極的に上書きしています（リンクの下線削除、マージンの引き締め、透明背景での Prism.js コードブロック描画の強制）。
