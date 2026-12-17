// Jellystics website generator: content/<lang>/**/*.md + src/ templates → dist/.
// node build.mjs            build once
// node build.mjs --watch    rebuild on change   (--serve: also serve dist/ on :4173)
import { cp, mkdir, readFile, readdir, rm, stat, writeFile } from 'node:fs/promises'
import { existsSync, watch } from 'node:fs'
import { createServer } from 'node:http'
import { dirname, extname, join, relative } from 'node:path'
import { fileURLToPath } from 'node:url'
import { Marked } from 'marked'
import { createHighlighter } from 'shiki'
import { docPage, docsHome, landingPage, notFoundPage, creditsPage } from './src/templates.mjs'

const ROOT = dirname(fileURLToPath(import.meta.url))
const CONTENT = join(ROOT, 'content')
const DIST = process.env.SITE_OUT ?? join(ROOT, 'dist')
const BASE = (process.env.SITE_BASE ?? '/jellystics/').replace(/\/?$/, '/')
const SITE_URL = (process.env.SITE_URL ?? 'https://jellystics.github.io').replace(/\/$/, '')
export const LANGS = [
  { code: 'en', label: 'English', prefix: '' },
  { code: 'fr', label: 'Français', prefix: 'fr/' },
  { code: 'es', label: 'Español', prefix: 'es/' },
]
const REPO = 'https://github.com/Jellystics/jellystics'

// ── Small helpers ──────────────────────────────────────────────────────────────
export const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c])
const slugify = (s) => s.toLowerCase().normalize('NFD').replace(/[\u0300-\u036f]/g, '').replace(/<[^>]+>/g, '').replace(/&[a-z]+;/g, '').replace(/[^\w\s-]/g, '').trim().replace(/[\s_]+/g, '-').replace(/-+/g, '-')
const stripTags = (s) => s.replace(/<[^>]+>/g, '').replace(/&amp;/g, '&').replace(/&lt;/g, '<').replace(/&gt;/g, '>').replace(/&quot;/g, '"').replace(/&#39;/g, "'")

async function readJSON(file, fallback) {
  try { return JSON.parse(await readFile(file, 'utf8')) } catch (e) { if (fallback !== undefined && e.code === 'ENOENT') return fallback; throw new Error(`${relative(ROOT, file)}: ${e.message}`) }
}

/** Minimal frontmatter: `key: value` lines between --- fences. */
function frontmatter(src, file) {
  const m = /^---\r?\n([\s\S]*?)\r?\n---\r?\n?/.exec(src)
  if (!m) throw new Error(`${file}: missing frontmatter`)
  const data = {}
  for (const line of m[1].split(/\r?\n/)) {
    const kv = /^(\w[\w-]*):\s*(.*)$/.exec(line)
    if (kv) data[kv[1]] = kv[2].replace(/^(['"])(.*)\1$/, '$2')
  }
  if (!data.title || !data.description) throw new Error(`${file}: frontmatter needs title and description`)
  return { data, body: src.slice(m[0].length) }
}

// ── Markdown ──────────────────────────────────────────────────────────────────
const highlighter = await createHighlighter({
  themes: ['github-light', 'github-dark-default'],
  langs: ['bash', 'yaml', 'json', 'ini', 'nginx', 'dockerfile', 'sql', 'go', 'typescript', 'javascript', 'html', 'css', 'markdown', 'http', 'toml', 'xml', 'diff', 'powershell'],
})
const LANG_ALIAS = { sh: 'bash', console: 'bash', zsh: 'bash', yml: 'yaml', env: 'ini', dotenv: 'ini', conf: 'nginx', caddy: 'text', caddyfile: 'text', promql: 'text', ts: 'typescript', js: 'javascript', md: 'markdown', text: 'text', txt: 'text', plaintext: 'text', '': 'text' }
function highlight(code, lang) {
  let l = (lang || '').toLowerCase()
  l = LANG_ALIAS[l] ?? l
  if (l !== 'text' && !highlighter.getLoadedLanguages().includes(l)) l = 'text'
  return highlighter.codeToHtml(code, { lang: l, themes: { light: 'github-light', dark: 'github-dark-default' }, defaultColor: false })
}

const ICONS = {
  tip: '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M9 18h6M10 22h4M12 2a7 7 0 0 0-4 12.7c.6.5 1 1.3 1 2.1V17h6v-.2c0-.8.4-1.6 1-2.1A7 7 0 0 0 12 2Z"/></svg>',
  note: '<svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="10"/><path d="M12 16v-4M12 8h.01"/></svg>',
  warning: '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="m21.7 18-8-14a2 2 0 0 0-3.4 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.7-3Z"/><path d="M12 9v4M12 17h.01"/></svg>',
  danger: '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M7.9 2h8.2L22 7.9v8.2L16.1 22H7.9L2 16.1V7.9Z"/><path d="M12 8v4M12 16h.01"/></svg>',
  copy: '<svg viewBox="0 0 24 24" aria-hidden="true"><rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>',
  arrow: '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12h14M13 6l6 6-6 6"/></svg>',
}
export { ICONS }

/**
 * Renders one page's Markdown. ctx: { lang, strings, pages (Set of known doc paths), file, headings[] }.
 * Container blocks (::: name … :::) are handled before marked; fenced code inside them is left alone.
 */
function renderMarkdown(src, ctx) {
  const out = []
  const lines = src.split(/\r?\n/)
  let buf = []
  const flush = () => { if (buf.length) { out.push(markedFor(ctx).parse(buf.join('\n'))); buf = [] } }
  let fence = null
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i]
    const f = /^\s*(`{3,}|~{3,})/.exec(line)
    if (f) {
      if (!fence) fence = f[1]
      else if (line.trim().startsWith(fence) && line.trim().replace(/[`~]/g, '') === '') fence = null
      buf.push(line); continue
    }
    const open = !fence && /^:::\s*(\w[\w-]*)\s*(.*)$/.exec(line)
    if (!open) { buf.push(line); continue }
    // find the matching closing ::: (nesting aware, fences ignored)
    let depth = 1, j = i + 1, inner = [], innerFence = null
    for (; j < lines.length; j++) {
      const l = lines[j]
      const ff = /^\s*(`{3,}|~{3,})/.exec(l)
      if (ff) { if (!innerFence) innerFence = ff[1]; else if (l.trim().replace(/[`~]/g, '') === '') innerFence = null }
      if (!innerFence && !ff) {
        if (/^:::\s*\w/.test(l)) depth++
        else if (/^:::\s*$/.test(l) && --depth === 0) break
      }
      inner.push(l)
    }
    if (depth !== 0) throw new Error(`${ctx.file}: unclosed ::: ${open[1]} (line ${i + 1})`)
    flush()
    out.push(container(open[1], open[2].trim(), inner.join('\n'), ctx))
    i = j
  }
  flush()
  return out.join('\n')
}

function container(kind, arg, inner, ctx) {
  const s = ctx.strings.ui
  switch (kind) {
    case 'tip': case 'note': case 'warning': case 'danger': {
      const title = arg || s.callouts[kind]
      return `<aside class="callout callout-${kind}"><div class="callout-title">${ICONS[kind]}<span>${markedFor(ctx).parseInline(title)}</span></div><div class="callout-body">${renderMarkdown(inner, ctx)}</div></aside>`
    }
    case 'steps': {
      const parts = splitOn(inner, /^###\s+(.+)$/)
      const pre = parts.shift().body.trim()
      const items = parts.map((p, n) => {
        const id = uniqueId(ctx, p.title)
        ctx.headings.push({ level: 3, id, text: stripTags(markedFor(ctx).parseInline(p.title)) })
        return `<li class="step"><div class="step-num" aria-hidden="true">${n + 1}</div><div class="step-body"><h3 id="${id}"><a class="anchor" href="#${id}" aria-hidden="true">#</a>${markedFor(ctx).parseInline(p.title)}</h3>${renderMarkdown(p.body, ctx)}</div></li>`
      })
      return `${pre ? renderMarkdown(pre, ctx) : ''}<ol class="steps">${items.join('')}</ol>`
    }
    case 'tabs': {
      const parts = splitOn(inner, /^@tab\s+(.+)$/)
      parts.shift()
      const gid = `tabs-${++ctx.tabGroups}`
      const head = parts.map((p, n) => `<button type="button" role="tab" class="tab" id="${gid}-t${n}" aria-controls="${gid}-p${n}" aria-selected="${n === 0}" tabindex="${n === 0 ? 0 : -1}">${esc(p.title)}</button>`).join('')
      const panes = parts.map((p, n) => `<div role="tabpanel" class="tab-panel" id="${gid}-p${n}" aria-labelledby="${gid}-t${n}"${n === 0 ? '' : ' hidden'}>${renderMarkdown(p.body, ctx)}</div>`).join('')
      return `<div class="tabs" data-tabs><div class="tab-list" role="tablist">${head}</div>${panes}</div>`
    }
    case 'cards': {
      const items = inner.split(/\r?\n/).filter((l) => /^\s*[-*]\s+/.test(l)).map((l) => {
        const m = /^\s*[-*]\s+\[([^\]]+)\]\(([^)]+)\)\s*[—–-]?\s*(.*)$/.exec(l)
        if (!m) throw new Error(`${ctx.file}: bad card line: ${l}`)
        const href = resolveLink(m[2], ctx)
        const ext = /^https?:/.test(m[2])
        return `<a class="card-link" href="${esc(href)}"${ext ? ' rel="noopener"' : ''}><span class="card-title">${markedFor(ctx).parseInline(m[1])}${ICONS.arrow}</span><span class="card-desc">${markedFor(ctx).parseInline(m[3])}</span></a>`
      })
      return `<div class="cards">${items.join('')}</div>`
    }
    default:
      throw new Error(`${ctx.file}: unknown block ::: ${kind}`)
  }
}

function splitOn(text, re) {
  const parts = [{ title: null, body: [] }]
  let fence = false
  for (const line of text.split(/\r?\n/)) {
    if (/^\s*(`{3,}|~{3,})/.test(line)) fence = !fence
    const m = !fence && re.exec(line)
    if (m) parts.push({ title: m[1].trim(), body: [] })
    else parts[parts.length - 1].body.push(line)
  }
  return parts.map((p) => ({ title: p.title, body: p.body.join('\n') }))
}

function uniqueId(ctx, text) {
  let id = slugify(stripTags(markedFor(ctx).parseInline(text))) || 'section'
  let n = 1
  while (ctx.ids.has(id)) id = `${id.replace(/-\d+$/, '')}-${++n}`
  ctx.ids.add(id)
  return id
}

/** /docs/... → localized URL (validated); other links untouched. */
function resolveLink(href, ctx) {
  if (href.startsWith('#')) { ctx.anchors.push({ file: ctx.file, key: ctx.key, hash: href.slice(1) }); return href }
  if (!href.startsWith('/')) return href
  const [path, hash] = href.split('#')
  const clean = path.replace(/\/$/, '').replace(/\.md$/, '')
  if (clean.startsWith('/docs')) {
    const key = clean.slice('/docs/'.length)
    if (clean !== '/docs' && !ctx.pages.has(key)) ctx.errors.push(`${ctx.file}: link to missing page ${href}`)
    else if (hash) ctx.anchors.push({ file: ctx.file, key, hash })
    return `${BASE}${ctx.prefix}${clean.slice(1)}/${hash ? `#${hash}` : ''}`
  }
  return `${BASE}${path.slice(1)}${hash ? `#${hash}` : ''}`
}

function markedFor(ctx) {
  if (ctx.marked) return ctx.marked
  const m = new Marked({ gfm: true })
  m.use({
    renderer: {
      heading({ tokens, depth, text }) {
        const html = this.parser.parseInline(tokens)
        if (depth === 1) ctx.errors.push(`${ctx.file}: do not use # headings (the title comes from the frontmatter)`)
        const id = uniqueId(ctx, text)
        if (depth <= 3) ctx.headings.push({ level: depth, id, text: stripTags(html) })
        return `<h${depth} id="${id}"><a class="anchor" href="#${id}" aria-hidden="true">#</a>${html}</h${depth}>\n`
      },
      code({ text, lang }) {
        const info = lang || ''
        const l = info.split(/\s+/)[0]
        const title = /title="([^"]+)"/.exec(info)?.[1]
        const head = `<div class="code-head">${title ? `<span class="code-title">${esc(title)}</span>` : `<span class="code-lang">${esc(l === 'bash' || l === 'sh' ? 'terminal' : l)}</span>`}<button type="button" class="copy-code" aria-label="${esc(ctx.strings.ui.copy)}">${ICONS.copy}<span>${esc(ctx.strings.ui.copy)}</span></button></div>`
        return `<div class="code-block">${head}${highlight(text.replace(/\n$/, ''), l)}</div>\n`
      },
      image({ href, title, text }) {
        if (href.startsWith('shot:')) {
          const name = href.slice(5)
          const file = shotFile(name, ctx.lang)
          if (!file) ctx.errors.push(`${ctx.file}: unknown screenshot ${name}`)
          const src = `${BASE}${file ?? `screenshots/en/${name}.jpg`}`
          return `<figure class="shot"><button type="button" class="shot-zoom" data-zoom="${esc(src)}" aria-label="${esc(ctx.strings.ui.zoom)}"><img src="${esc(src)}" alt="${esc(text)}" loading="lazy" decoding="async" width="1440" height="900"></button>${title ? `<figcaption>${m.parseInline(title)}</figcaption>` : ''}</figure>`
        }
        const src = href.startsWith('/') ? `${BASE}${href.slice(1)}` : href
        return `<figure class="image"><img src="${esc(src)}" alt="${esc(text)}" loading="lazy">${title ? `<figcaption>${m.parseInline(title)}</figcaption>` : ''}</figure>`
      },
      link({ href, title, tokens }) {
        const html = this.parser.parseInline(tokens)
        const out = resolveLink(href, ctx)
        const ext = /^https?:\/\//.test(href)
        return `<a href="${esc(out)}"${title ? ` title="${esc(title)}"` : ''}${ext ? ' rel="noopener" target="_blank"' : ''}>${html}</a>`
      },
      table(token) {
        const html = this.constructor.prototype.table.call(this, token)
        return `<div class="table-wrap">${html}</div>`
      },
    },
  })
  ctx.marked = m
  return m
}

// ── Screenshots ───────────────────────────────────────────────────────────────
const shotIndex = new Map()
async function indexShots() {
  shotIndex.clear()
  for (const { code } of LANGS) {
    const dir = join(ROOT, 'public', 'screenshots', code)
    if (!existsSync(dir)) continue
    for (const f of await readdir(dir)) shotIndex.set(`${code}/${f.replace(/\.[a-z]+$/, '')}`, `screenshots/${code}/${f}`)
  }
}
export function shotFile(name, lang) { return shotIndex.get(`${lang}/${name}`) ?? shotIndex.get(`en/${name}`) ?? null }
export const shotUrl = (name, lang) => { const f = shotFile(name, lang); return f ? `${BASE}${f}` : null }

// ── Content loading ───────────────────────────────────────────────────────────
async function loadLang(lang) {
  const nav = await readJSON(join(CONTENT, lang.code, 'nav.json'), null) ?? await readJSON(join(CONTENT, 'en', 'nav.json'))
  const enStrings = await readJSON(join(CONTENT, 'en', 'strings.json'))
  const strings = deepMerge(enStrings, await readJSON(join(CONTENT, lang.code, 'strings.json'), {}))
  const sections = []
  for (const sec of nav) {
    const pages = []
    for (const slug of sec.pages) {
      const rel = join('docs', sec.section, `${slug}.md`)
      let file = join(CONTENT, lang.code, rel), translated = true
      if (!existsSync(file)) { file = join(CONTENT, 'en', rel); translated = false }
      if (!existsSync(file)) { console.warn(`  · missing page ${sec.section}/${slug}`); continue }
      const src = await readFile(file, 'utf8')
      const { data, body } = frontmatter(src, relative(ROOT, file))
      pages.push({ section: sec.section, slug, key: `${sec.section}/${slug}`, title: data.title, description: data.description, body, src, file: relative(ROOT, file), translated })
    }
    sections.push({ section: sec.section, title: sec.title, pages })
  }
  return { ...lang, strings, sections }
}

function deepMerge(a, b) {
  if (Array.isArray(a) || typeof a !== 'object' || a === null) return b ?? a
  const out = { ...a }
  for (const k of Object.keys(b ?? {})) out[k] = k in a ? deepMerge(a[k], b[k]) : b[k]
  return out
}

// ── Build ─────────────────────────────────────────────────────────────────────
async function build() {
  const t0 = Date.now()
  await rm(DIST, { recursive: true, force: true })
  await mkdir(DIST, { recursive: true })
  await cp(join(ROOT, 'public'), DIST, { recursive: true })
  await mkdir(join(DIST, 'assets'), { recursive: true })
  for (const f of await readdir(join(ROOT, 'src'))) if (/\.(css|js)$/.test(f)) await cp(join(ROOT, 'src', f), join(DIST, 'assets', f))
  await indexShots()
  const credits = Object.values(await readJSON(join(ROOT, 'tools', 'screenshots', 'media', 'credits.json'), {}))

  const langs = await Promise.all(LANGS.map(loadLang))
  const errors = []
  const sitemap = []
  const site = { base: BASE, siteUrl: SITE_URL, repo: REPO, langs: LANGS, credits, highlight, shotUrl }

  for (const L of langs) {
    const known = new Set(L.sections.flatMap((s) => s.pages.map((p) => p.key)))
    const flat = L.sections.flatMap((s) => s.pages.map((p) => ({ ...p, sectionTitle: s.title })))
    const search = []
    const llmIndex = []
    const llmFull = []
    const anchors = [], idsByPage = new Map()

    for (const [i, p] of flat.entries()) {
      const ctx = { lang: L.code, prefix: L.prefix, strings: L.strings, pages: known, file: p.file, key: p.key, headings: [], ids: new Set(), errors, anchors, tabGroups: 0 }
      const html = renderMarkdown(p.body, ctx)
      idsByPage.set(p.key, ctx.ids)
      const url = `${BASE}${L.prefix}docs/${p.key}/`
      const mdUrl = `${BASE}${L.prefix}docs/${p.key}.md`
      const page = { ...p, html, headings: ctx.headings, url, mdUrl, prev: flat[i - 1], next: flat[i + 1] }
      const out = docPage({ site, L, page, sections: L.sections, alternates: altUrls(langs, `docs/${p.key}/`) })
      await writeOut(join(L.prefix, 'docs', p.section, p.slug, 'index.html'), out)
      const md = llmMarkdown(p, L, url)
      await writeOut(join(L.prefix, 'docs', p.section, `${p.slug}.md`), md)
      search.push({ t: p.title, d: p.description, s: p.sectionTitle, u: url, h: ctx.headings.filter((h) => h.level <= 3).map((h) => [h.text, h.id]), x: stripTags(html).replace(/\s+/g, ' ').slice(0, 4000) })
      llmIndex.push({ section: p.sectionTitle, title: p.title, description: p.description, url: `${SITE_URL}${mdUrl}` })
      llmFull.push(md)
      sitemap.push(`${SITE_URL}${url}`)
    }

    for (const a of anchors) if (!idsByPage.get(a.key)?.has(a.hash)) errors.push(`${a.file}: link to missing anchor /docs/${a.key}#${a.hash}`)
    await writeOut(join(L.prefix, 'docs', 'index.html'), docsHome({ site, L, sections: L.sections, alternates: altUrls(langs, 'docs/') }))
    await writeOut(join(L.prefix, 'index.html'), landingPage({ site, L, alternates: altUrls(langs, '') }))
    await writeOut(join(L.prefix, 'credits', 'index.html'), creditsPage({ site, L, credits, alternates: altUrls(langs, 'credits/') }))
    await writeOut(join(L.prefix, 'search-index.json'), JSON.stringify(search))
    await writeOut(join(L.prefix, 'llms.txt'), llmsTxt(L, llmIndex))
    await writeOut(join(L.prefix, 'llms-full.txt'), `# Jellystics documentation (${L.label})\n\nSource: ${SITE_URL}${BASE}${L.prefix}docs/\n\n` + llmFull.join('\n\n---\n\n'))
    sitemap.push(`${SITE_URL}${BASE}${L.prefix}`, `${SITE_URL}${BASE}${L.prefix}docs/`)
  }
  await writeOut('404.html', notFoundPage({ site, L: langs[0] }))
  await writeOut('sitemap.xml', `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${sitemap.map((u) => `  <url><loc>${esc(u)}</loc></url>`).join('\n')}\n</urlset>\n`)
  await writeOut('robots.txt', `User-agent: *\nAllow: /\nSitemap: ${SITE_URL}${BASE}sitemap.xml\n`)
  await writeOut('.nojekyll', '')

  if (errors.length) {
    console.error(errors.map((e) => `  ✗ ${e}`).join('\n'))
    if (!watching && !process.env.SITE_LAX) process.exit(1)
  }
  console.log(`built ${sitemap.length} pages in ${Date.now() - t0} ms → ${relative(process.cwd(), DIST) || 'dist'}`)
}

function altUrls(langs, path) { return langs.map((l) => ({ code: l.code, label: l.label, url: `${BASE}${l.prefix}${path}` })) }

/** The Markdown served to LLMs: title, description and source URL on top; internal links made absolute. */
function llmMarkdown(p, L, url) {
  const body = p.body
    .replace(/!\[([^\]]*)\]\(shot:([\w-]+)(?:\s+"([^"]*)")?\)/g, (_, alt, name, cap) => `![${alt}](${SITE_URL}${shotUrl(name, L.code) ?? ''})${cap ? `\n*${cap}*` : ''}`)
    .replace(/\]\((\/docs\/[^)\s]*)\)/g, (_, href) => { const [path, hash] = href.split('#'); return `](${SITE_URL}${BASE}${L.prefix}${path.slice(1).replace(/\/$/, '')}.md${hash ? `#${hash}` : ''})` })
    .replace(/^::: (tip|note|warning|danger)[ \t]*(.*)\n([\s\S]*?)\n:::[ \t]*$/gm, (_, k, t, inner) => `> **${t || L.strings.ui.callouts[k]}**\n>\n${inner.split('\n').map((l) => (l ? `> ${l}` : '>')).join('\n')}`)
    .replace(/^::: (steps|tabs|cards)\s*$/gm, '')
    .replace(/^@tab (.+)$/gm, '#### $1')
    .replace(/^:::\s*$/gm, '')
    .replace(/\n{3,}/g, '\n\n')
  return `# ${p.title}\n\n> ${p.description}\n\nSource: ${SITE_URL}${url}\n\n${body.trim()}\n`
}

function llmsTxt(L, items) {
  const bySection = new Map()
  for (const it of items) { if (!bySection.has(it.section)) bySection.set(it.section, []); bySection.get(it.section).push(it) }
  return `# Jellystics\n\n> ${L.strings.meta.description}\n\n${L.strings.llm.intro}\n\n- [${L.strings.llm.full}](${SITE_URL}${BASE}${L.prefix}llms-full.txt)\n\n` +
    [...bySection].map(([s, list]) => `## ${s}\n\n${list.map((i) => `- [${i.title}](${i.url}): ${i.description}`).join('\n')}`).join('\n\n') + '\n'
}

async function writeOut(rel, content) {
  const file = join(DIST, rel)
  await mkdir(dirname(file), { recursive: true })
  await writeFile(file, content)
}

// ── Dev ───────────────────────────────────────────────────────────────────────
const watching = process.argv.includes('--watch')
try { await build() } catch (e) { console.error(e.message); if (!watching) process.exit(1) }

if (watching) {
  let timer
  for (const dir of ['content', 'src', 'public']) {
    watch(join(ROOT, dir), { recursive: true }, () => {
      clearTimeout(timer)
      timer = setTimeout(async () => {
        try { await build() } catch (e) { console.error(e.message) }
      }, 150)
    })
  }
  console.log('watching content/, src/ and public/ (restart to reload src/templates.mjs)')
}

if (process.argv.includes('--serve')) {
  const TYPES = { '.html': 'text/html; charset=utf-8', '.css': 'text/css', '.js': 'text/javascript', '.json': 'application/json', '.svg': 'image/svg+xml', '.png': 'image/png', '.jpg': 'image/jpeg', '.webp': 'image/webp', '.md': 'text/markdown; charset=utf-8', '.txt': 'text/plain; charset=utf-8', '.xml': 'application/xml' }
  createServer(async (req, res) => {
    let path = decodeURIComponent(new URL(req.url, 'http://x').pathname)
    if (!path.startsWith(BASE)) { res.writeHead(302, { Location: BASE }); return res.end() }
    path = join(DIST, path.slice(BASE.length))
    try {
      if ((await stat(path)).isDirectory()) path = join(path, 'index.html')
      res.writeHead(200, { 'Content-Type': TYPES[extname(path)] ?? 'application/octet-stream' })
      res.end(await readFile(path))
    } catch {
      res.writeHead(404, { 'Content-Type': TYPES['.html'] })
      res.end(await readFile(join(DIST, '404.html')).catch(() => 'not found'))
    }
  }).listen(4173, () => console.log(`serving http://localhost:4173${BASE}`))
}
