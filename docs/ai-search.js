(function () {
  const DB_NAME = 'craft-ai-search-v1';
  const STORE_NAME = 'indexes';
  const MODEL_ID = 'Xenova/all-MiniLM-L6-v2';
  const CACHE_VERSION = 'v1.0.0-sec1';

  function escapeHtml(str) {
    return String(str || '')
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;');
  }

  function tokenize(text) {
    if (!text) return [];
    const cleaned = text.toLowerCase().replace(/[`*_#>\[\]()/\\.,:;!?'"~|+-]/g, ' ');
    const base = cleaned.split(/\s+/).filter((w) => w.length >= 2);
    const out = [];
    for (const w of base) {
      out.push(w);
      // Add 2-character grams for CJK runs so unspaced Chinese/Japanese queries match cleanly
      if (/[\u3040-\u30ff\u4e00-\u9fff]/.test(w) && w.length > 2) {
        for (let i = 0; i < w.length - 1; i++) {
          out.push(w.slice(i, i + 2));
        }
      }
    }
    return out;
  }

  function cleanMarkdownText(md) {
    return String(md || '')
      .replace(/^---[\s\S]*?---\s*/, '')
      .replace(/```[\s\S]*?```/g, (block) => {
        // Keep short command lines from code blocks so CLI queries match cleanly
        const lines = block
          .replace(/```[a-zA-Z0-9_-]*/g, '')
          .split('\n')
          .map((l) => l.trim())
          .filter((l) => l && !l.startsWith('#') && l.length <= 90)
          .slice(0, 4);
        return lines.length ? ' ' + lines.join(' ; ') + ' ' : ' ';
      })
      .replace(/!\[[^\]]*\]\([^)]*\)/g, '')
      .replace(/\[([^\]]+)\]\([^)]*\)/g, '$1')
      .replace(/`([^`]+)`/g, '$1')
      .replace(/^[>\s]*\[!(NOTE|TIP|IMPORTANT|WARNING|CAUTION)\]\s*/gim, '')
      .replace(/[#>*_|~]/g, ' ')
      .replace(/\s+/g, ' ')
      .trim();
  }

  /**
   * Split a markdown document into compact heading-based sections (~75-95 total across 15 docs).
   * Much faster to embed and far cleaner to rank/display than raw paragraphs.
   */
  function buildSections(docObj, docTitle, rawMd) {
    const stripped = String(rawMd || '').replace(/^---[\s\S]*?---\s*/, '');
    const lines = stripped.split(/\r?\n/);
    const sections = [];
    let currentHeading = docTitle;
    let buffer = [];
    let inFence = false;

    const flush = () => {
      const rawBody = buffer.join('\n').trim();
      buffer = [];
      if (!rawBody) return;
      const clean = cleanMarkdownText(rawBody);
      if (clean.length < 30) return;

      // Cap each section to ~550 chars so MiniLM (256-token window) embeds cleanly and quickly
      const maxLen = 550;
      const textForEmbed = `${docTitle} — ${currentHeading}: ${clean.slice(0, maxLen)}`;
      const snippet = clean.slice(0, 175).trim() + (clean.length > 175 ? '...' : '');
      const targetAnchor = clean.toLowerCase().replace(/[^a-z0-9\u00c0-\u024f\u0400-\u04ff\u3040-\u30ff\u4e00-\u9fff]/g, '').slice(0, 45);
      const headingTokens = tokenize(`${docTitle} ${currentHeading}`);
      const bodyTokens = tokenize(clean.slice(0, 900));

      sections.push({
        id: `${docObj.name}#${sections.length}`,
        docName: docObj.name,
        docTitle,
        heading: currentHeading,
        textForEmbed,
        snippet,
        targetAnchor,
        headingTokens,
        bodyTokens
      });
    };

    for (const line of lines) {
      if (/^```/.test(line.trim())) {
        inFence = !inFence;
        buffer.push(line);
        continue;
      }
      if (!inFence) {
        const hMatch = line.match(/^(#{1,3})\s+(.+?)\s*$/);
        if (hMatch) {
          flush();
          currentHeading = cleanMarkdownText(hMatch[2]) || docTitle;
          continue;
        }
      }
      buffer.push(line);
    }
    flush();

    if (sections.length === 0) {
      const clean = cleanMarkdownText(stripped);
      if (clean.length > 0) {
        sections.push({
          id: `${docObj.name}#0`,
          docName: docObj.name,
          docTitle,
          heading: docTitle,
          textForEmbed: `${docTitle}: ${clean.slice(0, 550)}`,
          snippet: clean.slice(0, 175).trim(),
          targetAnchor: clean.toLowerCase().replace(/[^a-z0-9]/g, '').slice(0, 45),
          headingTokens: tokenize(docTitle),
          bodyTokens: tokenize(clean.slice(0, 900))
        });
      }
    }
    return sections;
  }

  /**
   * Instant BM25-inspired lexical scorer (< 3ms) used both for immediate results while
   * the AI model downloads and for hybrid reranking across all 6 languages.
   */
  function scoreBM25(sections, query) {
    const qTokens = tokenize(query);
    if (qTokens.length === 0) return new Map();

    const qLower = query.toLowerCase().trim();
    const df = new Map();
    const N = sections.length || 1;
    for (const sec of sections) {
      const uniq = new Set([...sec.headingTokens, ...sec.bodyTokens]);
      for (const tok of uniq) {
        df.set(tok, (df.get(tok) || 0) + 1);
      }
    }

    const avgLen = sections.reduce((sum, s) => sum + s.bodyTokens.length, 0) / N || 1;
    const k1 = 1.2;
    const b = 0.75;
    const scores = new Map();

    for (const sec of sections) {
      let score = 0;
      const bodyLen = sec.bodyTokens.length || 1;
      const tfBody = new Map();
      for (const t of sec.bodyTokens) tfBody.set(t, (tfBody.get(t) || 0) + 1);
      const tfHead = new Map();
      for (const t of sec.headingTokens) tfHead.set(t, (tfHead.get(t) || 0) + 1);

      for (const qt of qTokens) {
        const docFreq = df.get(qt) || 0;
        const idf = Math.log(1 + (N - docFreq + 0.5) / (docFreq + 0.5));

        // Exact or prefix match in heading (strong boost)
        let hCount = tfHead.get(qt) || 0;
        if (!hCount && qt.length >= 3) {
          for (const ht of tfHead.keys()) {
            if (ht.startsWith(qt) || qt.startsWith(ht)) hCount += 0.5;
          }
        }
        if (hCount > 0) score += idf * (2.6 * hCount);

        // Exact or prefix match in body
        let bCount = tfBody.get(qt) || 0;
        if (!bCount && qt.length >= 3) {
          for (const bt of tfBody.keys()) {
            if (bt.startsWith(qt)) bCount += 0.4;
          }
        }
        if (bCount > 0) {
          score += idf * ((bCount * (k1 + 1)) / (bCount + k1 * (1 - b + b * (bodyLen / avgLen))));
        }
      }

      // Bonus for exact phrase substring match
      const textLower = sec.textForEmbed.toLowerCase();
      if (qLower.length >= 3 && textLower.includes(qLower)) {
        score += 3.5;
      }

      if (score > 0) scores.set(sec.id, score);
    }
    return scores;
  }

  function quantizeInt8(floatVec) {
    const out = new Int8Array(floatVec.length);
    for (let i = 0; i < floatVec.length; i++) {
      const v = Math.max(-1, Math.min(1, floatVec[i]));
      out[i] = Math.round(v * 127);
    }
    return out;
  }

  function dotFloatInt8(qFloat, int8Vec) {
    let sum = 0;
    const len = Math.min(qFloat.length, int8Vec.length);
    for (let i = 0; i < len; i++) {
      sum += qFloat[i] * (int8Vec[i] / 127);
    }
    return sum;
  }

  function hashSections(sections) {
    // Sort deterministically by section id so parallel fetch order never invalidates the cache key.
    const keys = sections.map((s) => `${s.id}:${s.textForEmbed.length}`).sort();
    let h = 2166136261;
    for (const str of keys) {
      for (let i = 0; i < str.length; i++) {
        h ^= str.charCodeAt(i);
        h = Math.imul(h, 16777619);
      }
    }
    return (h >>> 0).toString(36);
  }

  // Minimal IndexedDB helper (no 5MB localStorage quota failures)
  function openDB() {
    return new Promise((resolve, reject) => {
      if (!window.indexedDB) return resolve(null);
      const req = indexedDB.open(DB_NAME, 1);
      req.onupgradeneeded = () => {
        const db = req.result;
        if (!db.objectStoreNames.contains(STORE_NAME)) {
          db.createObjectStore(STORE_NAME);
        }
      };
      req.onsuccess = () => resolve(req.result);
      req.onerror = () => resolve(null);
    });
  }

  async function idbGet(key) {
    const db = await openDB();
    if (!db) return null;
    return new Promise((resolve) => {
      const tx = db.transaction(STORE_NAME, 'readonly');
      const req = tx.objectStore(STORE_NAME).get(key);
      req.onsuccess = () => resolve(req.result || null);
      req.onerror = () => resolve(null);
    });
  }

  async function idbSet(key, val) {
    const db = await openDB();
    if (!db) return;
    return new Promise((resolve) => {
      const tx = db.transaction(STORE_NAME, 'readwrite');
      tx.objectStore(STORE_NAME).put(val, key);
      tx.oncomplete = () => resolve();
      tx.onerror = () => resolve();
    });
  }

  // Inline module Web Worker so ONNX WASM inference never blocks the UI thread
  const WORKER_SOURCE = `
    let extractor = null;
    let initPromise = null;

    async function ensureModel(modelId) {
      if (extractor) return extractor;
      if (initPromise) return initPromise;
      initPromise = (async () => {
        const { pipeline, env } = await import('https://cdn.jsdelivr.net/npm/@xenova/transformers@2.17.2');
        env.allowLocalModels = false;
        env.useBrowserCache = true;
        extractor = await pipeline('feature-extraction', modelId, {
          quantized: true,
          progress_callback: (info) => {
            self.postMessage({ type: 'progress', info });
          }
        });
        return extractor;
      })();
      return initPromise;
    }

    self.onmessage = async (e) => {
      const { id, type, modelId, texts } = e.data;
      try {
        if (type === 'init') {
          await ensureModel(modelId);
          self.postMessage({ id, type: 'ready' });
        } else if (type === 'embed') {
          const pipe = await ensureModel(modelId);
          const vectors = [];
          for (const text of texts) {
            const out = await pipe(text, { pooling: 'mean', normalize: true });
            vectors.push(Array.from(out.data));
          }
          self.postMessage({ id, type: 'embedded', vectors });
        }
      } catch (err) {
        self.postMessage({ id, type: 'error', message: err && err.message ? err.message : String(err) });
      }
    };
  `;

  class CraftAISearchEngine {
    constructor() {
      this.worker = null;
      this.workerFailed = false;
      this.mainExtractor = null;
      this.pending = new Map();
      this.reqSeq = 1;
      this.onProgress = null;
      this.modelReady = false;
      this.modelInitPromise = null;
      this.vectorsByLang = new Map(); // lang -> Map(sectionId -> Int8Array)
      this.queryCache = new Map();    // query -> Float32Array
    }

    _ensureWorker() {
      if (this.worker || this.workerFailed) return this.worker;
      try {
        const blob = new Blob([WORKER_SOURCE], { type: 'application/javascript' });
        const url = URL.createObjectURL(blob);
        const w = new Worker(url, { type: 'module' });
        URL.revokeObjectURL(url);
        w.onmessage = (e) => {
          const msg = e.data;
          if (msg.type === 'progress') {
            if (this.onProgress) this.onProgress(msg.info);
            return;
          }
          const waiter = this.pending.get(msg.id);
          if (!waiter) return;
          this.pending.delete(msg.id);
          if (msg.type === 'error') waiter.reject(new Error(msg.message));
          else waiter.resolve(msg);
        };
        w.onerror = () => {
          this.workerFailed = true;
          this.worker = null;
          for (const [, waiter] of this.pending) {
            waiter.reject(new Error('Worker failed'));
          }
          this.pending.clear();
        };
        this.worker = w;
        return w;
      } catch (_) {
        this.workerFailed = true;
        return null;
      }
    }

    _callWorker(payload) {
      return new Promise((resolve, reject) => {
        const w = this._ensureWorker();
        if (!w) return reject(new Error('No worker'));
        const id = this.reqSeq++;
        this.pending.set(id, { resolve, reject });
        w.postMessage({ id, ...payload });
      });
    }

    async _ensureMainThreadModel(onProgress) {
      if (this.mainExtractor) return this.mainExtractor;
      const { pipeline, env } = await import('https://cdn.jsdelivr.net/npm/@xenova/transformers@2.17.2');
      env.allowLocalModels = false;
      env.useBrowserCache = true;
      this.mainExtractor = await pipeline('feature-extraction', MODEL_ID, {
        quantized: true,
        progress_callback: (info) => {
          if (onProgress) onProgress(info);
        }
      });
      return this.mainExtractor;
    }

    async initModel(onProgress) {
      if (this.modelReady) return;
      if (this.modelInitPromise) return this.modelInitPromise;

      this.onProgress = onProgress;
      this.modelInitPromise = (async () => {
        try {
          await this._callWorker({ type: 'init', modelId: MODEL_ID });
          this.modelReady = true;
        } catch (_) {
          this.workerFailed = true;
          await this._ensureMainThreadModel(onProgress);
          this.modelReady = true;
        }
      })();

      try {
        await this.modelInitPromise;
      } catch (err) {
        this.modelInitPromise = null;
        throw err;
      }
    }

    async embedTexts(texts) {
      if (!this.workerFailed && this.worker) {
        const res = await this._callWorker({ type: 'embed', modelId: MODEL_ID, texts });
        return res.vectors.map((arr) => new Float32Array(arr));
      }
      const pipe = await this._ensureMainThreadModel(this.onProgress);
      const out = [];
      for (const text of texts) {
        const res = await pipe(text, { pooling: 'mean', normalize: true });
        out.push(new Float32Array(res.data));
        // Yield to keep UI responsive on main-thread fallback
        await new Promise((r) => setTimeout(r, 0));
      }
      return out;
    }

    async embedQuery(query) {
      const key = query.toLowerCase().trim();
      if (this.queryCache.has(key)) return this.queryCache.get(key);
      const [vec] = await this.embedTexts([key]);
      if (this.queryCache.size >= 50) {
        const oldest = this.queryCache.keys().next().value;
        this.queryCache.delete(oldest);
      }
      this.queryCache.set(key, vec);
      return vec;
    }

    async loadCachedVectors(lang, sections) {
      const cacheKey = `${CACHE_VERSION}:${lang}:${hashSections(sections)}`;
      const mem = this.vectorsByLang.get(lang);
      if (mem && mem.size >= sections.length) {
        return mem;
      }

      const map = mem || new Map();
      const cached = await idbGet(cacheKey);
      if (cached && cached.entries) {
        for (const [id, vec] of cached.entries) {
          if (!map.has(id)) {
            map.set(id, vec instanceof Int8Array ? vec : new Int8Array(vec));
          }
        }
      }
      this.vectorsByLang.set(lang, map);
      return map;
    }

    async saveCachedVectors(lang, sections, vecMap) {
      const cacheKey = `${CACHE_VERSION}:${lang}:${hashSections(sections)}`;
      const entries = [];
      for (const [id, vec] of vecMap.entries()) {
        entries.push([id, vec]);
      }
      await idbSet(cacheKey, { updatedAt: Date.now(), entries });
    }

    /**
     * Rank sections using hybrid BM25 + Cosine Similarity (for whatever vectors are already available).
     * Works smoothly for partial indexing (streaming results) AND complete indexing!
     */
    rankHybrid(sections, query, qVec, vecMap, docMap, badges) {
      const bm25Scores = scoreBM25(sections, query);
      let maxBm25 = 0;
      for (const v of bm25Scores.values()) if (v > maxBm25) maxBm25 = v;

      const ranked = [];
      for (const sec of sections) {
        const lexRaw = bm25Scores.get(sec.id) || 0;
        const lexNorm = maxBm25 > 0 ? lexRaw / maxBm25 : 0;

        let semScore = 0;
        let hasSem = false;
        if (qVec && vecMap && vecMap.has(sec.id)) {
          semScore = Math.max(0, dotFloatInt8(qVec, vecMap.get(sec.id)));
          hasSem = true;
        }

        // Hybrid blend: semantic vector carries strong weight, lexical BM25 boosts exact/multilingual terms
        const combined = hasSem ? (semScore * 0.68 + lexNorm * 0.32) : (lexNorm * 0.62);
        if (combined < 0.14) continue;

        const docObj = docMap.get(sec.docName);
        if (!docObj) continue;

        const pct = Math.min(99, Math.max(15, Math.round(combined * 100)));
        const badgeLabel = hasSem ? badges.ai : badges.instant;
        const badgeClass = hasSem
          ? 'bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 border-emerald-500/25'
          : 'bg-zinc-500/15 text-zinc-600 dark:text-zinc-300 border-zinc-500/20';

        const headingPart = sec.heading && sec.heading.toLowerCase() !== sec.docTitle.toLowerCase()
          ? ` › ${sec.heading}`
          : '';

        ranked.push({
          score: combined,
          isAI: hasSem,
          title: `${sec.docTitle}${headingPart}`,
          meta: `${pct}%`,
          snippet: `<span class="inline-block px-1.5 py-0.5 rounded text-[10px] font-semibold border mr-1.5 align-middle ${badgeClass}">${escapeHtml(badgeLabel)} ${pct}%</span>${escapeHtml(sec.snippet)}`,
          docObj,
          query: sec.targetAnchor
        });
      }

      ranked.sort((a, b) => b.score - a.score);
      return ranked.slice(0, 6);
    }

    /**
     * Progressive batch indexing: embeds missing sections in batches of 8,
     * prioritizing sections relevant to the current query so live results sharpen almost immediately.
     */
    async indexProgressively(lang, sections, priorityQuery, activeDocName, callbacks) {
      const vecMap = await this.loadCachedVectors(lang, sections);
      const missing = sections.filter((s) => !vecMap.has(s.id));

      if (missing.length === 0) {
        if (callbacks.onBatch) callbacks.onBatch(sections.length, sections.length, vecMap);
        return vecMap;
      }

      // Prioritize sections that lexically match the current query or belong to the active doc
      const bm25 = priorityQuery ? scoreBM25(missing, priorityQuery) : new Map();
      missing.sort((a, b) => {
        const sa = (bm25.get(a.id) || 0) + (a.docName === activeDocName ? 0.5 : 0);
        const sb = (bm25.get(b.id) || 0) + (b.docName === activeDocName ? 0.5 : 0);
        return sb - sa;
      });

      const batchSize = 8;
      let done = sections.length - missing.length;

      for (let i = 0; i < missing.length; i += batchSize) {
        const batch = missing.slice(i, i + batchSize);
        const vectors = await this.embedTexts(batch.map((s) => s.textForEmbed));
        for (let j = 0; j < batch.length; j++) {
          vecMap.set(batch[j].id, quantizeInt8(vectors[j]));
        }
        done += batch.length;
        // Persist progress after every batch so interrupted indexing resumes cleanly from where it stopped.
        await this.saveCachedVectors(lang, sections, vecMap);
        if (callbacks.onBatch) callbacks.onBatch(done, sections.length, vecMap);
      }

      return vecMap;
    }
  }

  window.CRAFT_AI = {
    engine: new CraftAISearchEngine(),
    buildSections,
    escapeHtml
  };
})();
