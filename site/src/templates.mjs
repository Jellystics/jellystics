// HTML templates of the Jellystics website. Pure functions of (site, language, page).
const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c])

// Lucide-style icons (24×24, stroke = currentColor).
const P = {
  chart: '<path d="M3 3v18h18"/><path d="m7 15 4-4 3 3 5-6"/>',
  pointer: '<path d="M9 9 4 4"/><path d="m14 4 6 16-3-7-7-3Z" transform="translate(-2 0)"/>',
  live: '<circle cx="12" cy="12" r="2"/><path d="M16.2 7.8a6 6 0 0 1 0 8.4M7.8 16.2a6 6 0 0 1 0-8.4M19.1 4.9a10 10 0 0 1 0 14.2M4.9 19.1a10 10 0 0 1 0-14.2"/>',
  users: '<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M22 21v-2a4 4 0 0 0-3-3.9M16 3.1a4 4 0 0 1 0 7.8"/>',
  spark: '<path d="M12 3v4M12 17v4M3 12h4M17 12h4M5.6 5.6l2.8 2.8M15.6 15.6l2.8 2.8M5.6 18.4l2.8-2.8M15.6 8.4l2.8-2.8"/>',
  gauge: '<path d="m12 14 4-4"/><path d="M3.3 19a10 10 0 1 1 17.4 0"/>',
  bell: '<path d="M6 8a6 6 0 0 1 12 0c0 7 3 9 3 9H3s3-2 3-9"/><path d="M10.3 21a1.9 1.9 0 0 0 3.4 0"/>',
  shield: '<path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10Z"/><path d="m9 12 2 2 4-4"/>',
  flame: '<path d="M8.5 14.5A2.5 2.5 0 0 0 11 12c0-1.4-.5-2-1-3-1-2.1-.2-4.1 2-6 .5 2.5 2 4.9 4 6.5 2 1.6 3 3.5 3 5.5a7 7 0 1 1-14 0c0-1.2.4-2.3 1-3.3.3 1.3 1 2.8 2.5 2.8Z"/>',
  grid: '<rect x="3" y="3" width="7" height="9" rx="1"/><rect x="14" y="3" width="7" height="5" rx="1"/><rect x="14" y="12" width="7" height="9" rx="1"/><rect x="3" y="16" width="7" height="5" rx="1"/>',
  message: '<path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2Z"/>',
  phone: '<rect x="5" y="2" width="14" height="20" rx="2"/><path d="M12 18h.01"/>',
  import: '<path d="M12 3v12M7 10l5 5 5-5"/><path d="M5 21h14"/>',
  archive: '<rect x="2" y="3" width="20" height="5" rx="1"/><path d="M4 8v11a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8M10 12h4"/>',
  github: '<path d="M15 22v-4a4.8 4.8 0 0 0-1-3.5c3 0 6-2 6-5.5.1-1.2-.3-2.4-1-3.5.3-1.1.3-2.3 0-3.5 0 0-1 0-3 1.5a10.3 10.3 0 0 0-5.5 0C7.5 2 6.5 2 6.5 2c-.3 1.2-.3 2.4 0 3.5A5.4 5.4 0 0 0 5.5 9c0 3.5 3 5.5 6 5.5-.4.4-.7.9-.9 1.5-.2.6-.2 1.3-.1 2v4"/><path d="M9 18c-4.5 2-5-2-7-2"/>',
  search: '<circle cx="11" cy="11" r="7"/><path d="m21 21-4.3-4.3"/>',
  sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/>',
  moon: '<path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/>',
  globe: '<circle cx="12" cy="12" r="10"/><path d="M2 12h20M12 2a15 15 0 0 1 0 20 15 15 0 0 1 0-20"/>',
  menu: '<path d="M4 6h16M4 12h16M4 18h16"/>',
  x: '<path d="M18 6 6 18M6 6l12 12"/>',
  arrow: '<path d="M5 12h14M13 6l6 6-6 6"/>',
  left: '<path d="M19 12H5M11 18l-6-6 6-6"/>',
  copy: '<rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>',
  file: '<path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8Z"/><path d="M14 2v6h6M8 13h8M8 17h5"/>',
  external: '<path d="M15 3h6v6M10 14 21 3M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/>',
  bot: '<rect x="3" y="8" width="18" height="12" rx="2"/><path d="M12 8V4M8 4h8M9 13v2M15 13v2"/>',
  chevron: '<path d="m6 9 6 6 6-6"/>',
  check: '<path d="M20 6 9 17l-5-5"/>',
  book: '<path d="M4 19.5v-15A2.5 2.5 0 0 1 6.5 2H20v20H6.5a2.5 2.5 0 0 1 0-5H20"/>',
  rocket: '<path d="M4.5 16.5c-1.5 1.3-2 5-2 5s3.7-.5 5-2c.7-.8.7-2.1-.1-2.9a2.2 2.2 0 0 0-2.9-.1Z"/><path d="m12 15-3-3a22 22 0 0 1 2-4A12.9 12.9 0 0 1 22 2c0 2.7-.8 7.5-6 11a22.4 22.4 0 0 1-4 2Z"/><path d="M9 12H4s.6-3 2-4c1.6-1.1 5 0 5 0M12 15v5s3-.6 4-2c1.1-1.6 0-5 0-5"/>',
  puzzle: '<path d="M19.4 14.5a2.5 2.5 0 1 0 0-5H18V6a2 2 0 0 0-2-2h-3.5v1.4a2.5 2.5 0 1 1-5 0V4H4v4.5h1.4a2.5 2.5 0 1 1 0 5H4V20h3.5v-1.4a2.5 2.5 0 1 1 5 0V20H16a2 2 0 0 0 2-2v-3.5Z"/>',
  plug: '<path d="M12 22v-5M9 8V2M15 8V2M18 8v5a4 4 0 0 1-4 4h-4a4 4 0 0 1-4-4V8Z"/>',
  cog: '<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 0 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 0 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 0 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 0 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1Z"/>',
  help: '<circle cx="12" cy="12" r="10"/><path d="M9.1 9a3 3 0 0 1 5.8 1c0 2-3 3-3 3M12 17h.01"/>',
  code: '<path d="m16 18 6-6-6-6M8 6l-6 6 6 6"/>',
  layout: '<rect x="3" y="3" width="18" height="18" rx="2"/><path d="M3 9h18M9 21V9"/>',
}
export const icon = (name, cls = 'icon') => `<svg class="${cls}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${P[name] ?? ''}</svg>`

const SECTION_ICONS = { 'getting-started': 'rocket', dashboard: 'layout', plugin: 'puzzle', integrations: 'plug', administration: 'cog', help: 'help', reference: 'code' }

// ── Shell ─────────────────────────────────────────────────────────────────────
function layout({ site, L, title, description, body, alternates, bodyClass = '', path = '', ogImage }) {
  const s = L.strings
  const fullTitle = title ? `${title} · Jellystics` : s.meta.title
  const canonical = `${site.siteUrl}${site.base}${L.prefix}${path}`
  const og = ogImage ?? site.shotUrl('overview', L.code)
  return `<!doctype html>
<html lang="${L.code}" data-theme="dark">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>${esc(fullTitle)}</title>
<meta name="description" content="${esc(description ?? s.meta.description)}">
<link rel="canonical" href="${esc(canonical)}">
${(alternates ?? []).map((a) => `<link rel="alternate" hreflang="${a.code}" href="${esc(site.siteUrl + a.url)}">`).join('\n')}
<meta name="theme-color" content="#0d0d0d">
<meta property="og:type" content="website">
<meta property="og:title" content="${esc(fullTitle)}">
<meta property="og:description" content="${esc(description ?? s.meta.description)}">
${og ? `<meta property="og:image" content="${esc(site.siteUrl + og)}">\n<meta name="twitter:card" content="summary_large_image">` : ''}
<link rel="icon" type="image/png" href="${site.base}logo.png">
<link rel="apple-touch-icon" href="${site.base}logo.png">
<link rel="alternate" type="text/plain" title="llms.txt" href="${site.base}${L.prefix}llms.txt">
<script>try{var t=localStorage.getItem('jellystics-site-theme');if(t)document.documentElement.dataset.theme=t}catch(e){}</script>
<link rel="stylesheet" href="${site.base}assets/site.css">
<script defer src="${site.base}assets/site.js"></script>
</head>
<body class="${bodyClass}" data-base="${site.base}" data-prefix="${L.prefix}" data-lang="${L.code}">
<a class="skip" href="#main">${esc(s.nav.skip)}</a>
${header(site, L, alternates)}
<main id="main">
${body}
</main>
${footer(site, L)}
${searchDialog(L)}
<div class="lightbox" hidden><button type="button" class="lightbox-close" aria-label="${esc(s.ui.close)}">${icon('x')}</button><img alt=""></div>
<div class="toast" role="status" aria-live="polite" hidden></div>
<script type="application/json" id="i18n">${JSON.stringify({ copied: s.ui.copied, copy: s.ui.copy, noResults: s.ui.noResults, searchEmpty: s.ui.searchEmpty }).replace(/</g, '\\u003c')}</script>
</body>
</html>
`
}

function header(site, L, alternates) {
  const s = L.strings
  const home = `${site.base}${L.prefix}`
  return `<header class="topbar">
  <div class="topbar-inner">
    <a class="brand" href="${home}"><img src="${site.base}logo.png" alt="" width="28" height="28"><span>Jellystics</span></a>
    <nav class="topnav" aria-label="Main">
      <a href="${home}#features">${esc(s.nav.features)}</a>
      <a href="${home}docs/plugin/overview/">${esc(s.nav.plugin)}</a>
      <a href="${home}docs/">${esc(s.nav.docs)}</a>
    </nav>
    <div class="topbar-actions">
      <button type="button" class="search-trigger" data-search-open aria-label="${esc(s.nav.searchDocs)}">${icon('search')}<span>${esc(s.nav.search)}</span><kbd>Ctrl K</kbd></button>
      <div class="menu-wrap">
        <button type="button" class="icon-btn" data-menu="lang" aria-haspopup="true" aria-expanded="false" aria-label="${esc(s.nav.language)}">${icon('globe')}<span class="lang-code">${L.code.toUpperCase()}</span></button>
        <div class="menu" data-menu-panel="lang" hidden>
          ${(alternates ?? site.langs.map((l) => ({ ...l, url: `${site.base}${l.prefix}` }))).map((a) => `<a href="${esc(a.url)}" hreflang="${a.code}" lang="${a.code}"${a.code === L.code ? ' aria-current="true"' : ''}>${esc(a.label)}${a.code === L.code ? icon('check') : ''}</a>`).join('')}
        </div>
      </div>
      <button type="button" class="icon-btn" data-theme-toggle aria-label="${esc(s.nav.theme)}">${icon('sun', 'icon only-dark')}${icon('moon', 'icon only-light')}</button>
      <a class="icon-btn github-link" href="${site.repo}" rel="noopener" aria-label="GitHub">${icon('github')}</a>
      <button type="button" class="icon-btn menu-toggle" data-nav-toggle aria-label="${esc(s.nav.menu)}" aria-expanded="false">${icon('menu')}</button>
    </div>
  </div>
</header>`
}

function footer(site, L) {
  const s = L.strings, f = s.footer
  const d = (p) => `${site.base}${L.prefix}docs/${p}/`
  return `<footer class="footer">
  <div class="footer-inner">
    <div class="footer-brand">
      <a class="brand" href="${site.base}${L.prefix}"><img src="${site.base}logo.png" alt="" width="28" height="28"><span>Jellystics</span></a>
      <p>${esc(f.tagline)}</p>
    </div>
    <div class="footer-col"><h2>${esc(f.product)}</h2>
      <a href="${site.base}${L.prefix}#features">${esc(s.nav.features)}</a>
      <a href="${site.repo}/releases" rel="noopener">${esc(f.releases)}</a>
      <a href="${site.base}${L.prefix}llms.txt">llms.txt</a>
    </div>
    <div class="footer-col"><h2>${esc(f.docs)}</h2>
      <a href="${d('getting-started/introduction')}">${esc(f.links.start)}</a>
      <a href="${d('plugin/overview')}">${esc(f.links.plugin)}</a>
      <a href="${d('integrations/prometheus')}">${esc(f.links.integrations)}</a>
      <a href="${d('help/troubleshooting')}">${esc(f.links.help)}</a>
    </div>
    <div class="footer-col"><h2>${esc(f.project)}</h2>
      <a href="${site.repo}" rel="noopener">GitHub</a>
      <a href="https://github.com/Jellystics/jellystics-plugin-playbackreporting" rel="noopener">${esc(f.pluginRepo)}</a>
      <a href="https://github.com/Jellystics/Jellystics-Grafana" rel="noopener">${esc(f.grafana)}</a>
      <a href="${site.base}${L.prefix}credits/">${esc(f.credits)}</a>
    </div>
  </div>
  <p class="footer-legal">${esc(f.license)}</p>
</footer>`
}

function searchDialog(L) {
  const s = L.strings
  return `<dialog class="search-dialog" aria-label="${esc(s.nav.searchDocs)}">
  <div class="search-box">${icon('search')}<input type="search" placeholder="${esc(s.ui.searchPlaceholder)}" autocomplete="off" spellcheck="false" aria-label="${esc(s.nav.searchDocs)}"><kbd>Esc</kbd></div>
  <ul class="search-results" role="listbox"></ul>
</dialog>`
}

// ── Landing ───────────────────────────────────────────────────────────────────
const COMPOSE = `services:
  jellystics-db:
    image: postgres:18.7
    shm_size: '1gb'
    container_name: jellystics-db
    restart: unless-stopped
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: mypassword
      POSTGRES_DB: jellystics
    volumes:
      - postgres-data:/var/lib/postgresql
    healthcheck:
      test: ["CMD-SHELL", "pg_isready --dbname=postgres --username=postgres"]
      interval: 10s
      timeout: 5s
      retries: 5

  jellystics:
    image: ghcr.io/jellystics/jellystics:latest
    container_name: jellystics
    restart: unless-stopped
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: mypassword
      POSTGRES_IP: jellystics-db
      POSTGRES_PORT: 5432
      JWT_SECRET: "change-me-to-a-random-secret"
      TZ: Europe/Paris
    volumes:
      - jellystics-backup-data:/app/data
    ports:
      - "3000:3000"
    depends_on:
      jellystics-db:
        condition: service_healthy

volumes:
  postgres-data:
  jellystics-backup-data:`

const shot = (site, L, name, alt, cls = 'shot-img') => {
  const src = site.shotUrl(name, L.code)
  return src ? `<img class="${cls}" src="${esc(src)}" alt="${esc(alt)}" loading="lazy" decoding="async" width="1440" height="900">` : `<div class="${cls} shot-missing">${esc(name)}</div>`
}
const frame = (inner, cls = '') => `<div class="frame ${cls}">${inner}</div>`
const label = (n, t) => `<p class="label"><span>${n}</span>${esc(t)}</p>`

export function landingPage({ site, L, alternates }) {
  const s = L.strings, l = s.landing
  const docs = (p) => `${site.base}${L.prefix}docs/${p}/`
  const body = `
<section class="hero wrap">
  <p class="hero-meta">${esc(l.hero.eyebrow)}</p>
  <h1>${esc(l.hero.title)} ${esc(l.hero.titleAccent)}</h1>
  <div class="hero-row">
    <p class="lead">${esc(l.hero.lead)}</p>
    <div class="hero-actions">
      <a class="btn btn-primary" href="${docs('getting-started/install')}">${esc(l.hero.primary)}</a>
      <a class="text-link" href="${site.repo}" rel="noopener">${esc(l.hero.secondary)} ${icon('arrow')}</a>
    </div>
  </div>
</section>
<section class="wrap hero-shot">${frame(shot(site, L, 'overview', l.tour.items[0].label).replace('loading="lazy"', 'fetchpriority="high"'))}</section>

<section class="block wrap">
  ${label('01', l.precision.kicker)}
  <div class="block-grid">
    <h2>${esc(l.precision.title)}</h2>
    <p class="block-text">${esc(l.precision.text)}</p>
  </div>
  <dl class="numbers">${l.precision.stats.map((st) => `<div><dt>${esc(st.value)}</dt><dd>${esc(st.label)}</dd></div>`).join('')}</dl>
</section>

<section class="block wrap" id="features">
  ${label('02', l.features.kicker)}
  <div class="block-grid"><h2>${esc(l.features.title)}</h2></div>
  <dl class="spec">${l.features.items.map((f) => `<div><dt>${esc(f.title)}</dt><dd>${esc(f.text)}</dd></div>`).join('')}</dl>
</section>

<section class="block wrap">
  ${label('03', l.tour.kicker)}
  <div class="block-grid"><h2>${esc(l.tour.title)}</h2></div>
  <div class="tour" data-tabs>
    <div class="tab-list tour-list" role="tablist">${l.tour.items.map((t, n) => `<button type="button" role="tab" class="tab" id="tour-t${n}" aria-controls="tour-p${n}" aria-selected="${n === 0}" tabindex="${n === 0 ? 0 : -1}">${esc(t.label)}</button>`).join('')}</div>
    ${l.tour.items.map((t, n) => `<div role="tabpanel" class="tab-panel" id="tour-p${n}" aria-labelledby="tour-t${n}"${n === 0 ? '' : ' hidden'}>${frame(shot(site, L, t.shot, t.label))}<p class="caption">${esc(t.text)}</p></div>`).join('')}
  </div>
</section>

<section class="block wrap">
  ${label('04', l.how.kicker)}
  <div class="block-grid">
    <h2>${esc(l.how.title)}</h2>
    <p class="block-text">${esc(l.how.text)}</p>
  </div>
  <ol class="pipeline">
    <li><span class="pipe-k">${esc(l.how.jellyfin)}</span><strong>${esc(l.how.plugin)}</strong><span>${esc(l.how.pluginSub)}</span></li>
    <li><span class="pipe-k">${esc(l.how.core)}</span><strong>${esc(l.how.coreSub)}</strong><span>${esc(l.how.coreText)}</span></li>
    <li><span class="pipe-k">${esc(l.how.outputsLabel)}</span><strong>${esc(l.how.outputs[0])}</strong><span>${esc(l.how.outputs.slice(1).join(' · '))}</span></li>
  </ol>
  <p class="note">${esc(l.how.fallback)}</p>
</section>

<section class="block wrap">
  ${label('05', l.plugin.kicker)}
  <div class="side">
    <div>
      <h2>${esc(l.plugin.title)}</h2>
      <p class="block-text">${esc(l.plugin.text)}</p>
      <ul class="plain-list">${l.plugin.points.map((p) => `<li>${esc(p)}</li>`).join('')}</ul>
      <a class="text-link" href="${docs('plugin/install')}">${esc(l.plugin.cta)} ${icon('arrow')}</a>
    </div>
    ${frame(shot(site, L, 'settings-plugin', l.plugin.title))}
  </div>
</section>

<section class="block wrap">
  ${label('06', l.me.kicker)}
  <div class="side">
    <div>
      <h2>${esc(l.me.title)}</h2>
      <p class="block-text">${esc(l.me.text)}</p>
      <a class="text-link" href="${docs('plugin/my-statistics')}">${esc(l.me.cta)} ${icon('arrow')}</a>
    </div>
    <div class="me-pair">${frame(shot(site, L, 'me', l.me.title))}${frame(shot(site, L, 'me-mobile', l.me.title, 'shot-img shot-phone'), 'frame-phone')}</div>
  </div>
</section>

<section class="block wrap">
  ${label('07', l.integrations.kicker)}
  <div class="block-grid"><h2>${esc(l.integrations.title)}</h2></div>
  <dl class="spec spec-3">${l.integrations.items.map((f) => `<div><dt>${esc(f.title)}</dt><dd>${esc(f.text)}</dd></div>`).join('')}</dl>
</section>

<section class="block wrap">
  ${label('08', l.start.kicker)}
  <div class="side side-code">
    <div>
      <h2>${esc(l.start.title)}</h2>
      <ol class="plain-steps">${l.start.steps.map((t) => `<li>${esc(t)}</li>`).join('')}</ol>
      <a class="btn btn-primary" href="${docs('getting-started/install')}">${esc(l.start.cta)}</a>
    </div>
    <div class="code-block"><div class="code-head"><span class="code-title">docker-compose.yml</span><button type="button" class="copy-code" aria-label="${esc(s.ui.copy)}">${icon('copy')}<span>${esc(s.ui.copy)}</span></button></div>${site.highlight(COMPOSE, 'yaml')}</div>
  </div>
</section>

<section class="block wrap">
  ${label('09', l.llm.kicker)}
  <div class="block-grid">
    <h2>${esc(l.llm.title)}</h2>
    <div>
      <p class="block-text">${esc(l.llm.text)}</p>
      <p class="link-row"><button type="button" class="text-link" data-copy-url="${site.base}${L.prefix}llms-full.txt">${esc(l.llm.copyAll)} ${icon('copy')}</button><a class="text-link" href="${site.base}${L.prefix}llms.txt">llms.txt ${icon('arrow')}</a></p>
    </div>
  </div>
</section>

<section class="block wrap">
  ${label('10', l.faq.title)}
  <div class="faq">${l.faq.items.map((f) => `<details><summary>${esc(f.q)}<span class="plus" aria-hidden="true"></span></summary><p>${esc(f.a)}</p></details>`).join('')}</div>
</section>

<section class="closing wrap">
  <h2>${esc(l.final.title)}</h2>
  <div class="hero-actions">
    <a class="btn btn-primary" href="${site.base}${L.prefix}docs/">${esc(l.final.primary)}</a>
    <a class="text-link" href="${site.repo}" rel="noopener">${esc(l.final.secondary)} ${icon('arrow')}</a>
  </div>
</section>`
  return layout({ site, L, title: null, description: s.meta.description, body, alternates, bodyClass: 'page-landing' })
}

// ── Documentation ─────────────────────────────────────────────────────────────
function sidebar(site, L, sections, current) {
  return `<nav class="sidebar" aria-label="${esc(L.strings.nav.docs)}">
  <a class="sidebar-home${current ? '' : ' active'}" href="${site.base}${L.prefix}docs/">${esc(L.strings.docsHome.title)}</a>
  ${sections.map((sec) => `<div class="sidebar-group">
    <p class="sidebar-title">${esc(sec.title)}</p>
    <ul>${sec.pages.map((p) => `<li><a href="${site.base}${L.prefix}docs/${p.key}/"${current === p.key ? ' aria-current="page" class="active"' : ''}>${esc(p.title)}</a></li>`).join('')}</ul>
  </div>`).join('')}
</nav>`
}

function llmMenu(site, L, page) {
  const s = L.strings.llm
  const absMd = `${site.siteUrl}${page.mdUrl}`
  const prompt = encodeURIComponent(`${s.prompt.replace('{url}', absMd)} `)
  return `<div class="llm-menu menu-wrap">
  <div class="split-btn">
    <button type="button" class="btn btn-small" data-copy-url="${esc(page.mdUrl)}" title="${esc(s.copyPageHint)}">${icon('copy')}<span>${esc(s.copyPage)}</span></button>
    <button type="button" class="btn btn-small btn-caret" data-menu="llm" aria-haspopup="true" aria-expanded="false" aria-label="${esc(s.menu)}">${icon('chevron')}</button>
  </div>
  <div class="menu menu-right" data-menu-panel="llm" hidden>
    <a href="${esc(page.mdUrl)}">${icon('file')}<span><strong>${esc(s.viewMd)}</strong><small>${esc(page.key)}.md</small></span></a>
    <a href="https://chatgpt.com/?hints=search&q=${prompt}" rel="noopener" target="_blank">${icon('bot')}<span><strong>${esc(s.openChatGPT)}</strong></span>${icon('external', 'icon ext')}</a>
    <a href="https://claude.ai/new?q=${prompt}" rel="noopener" target="_blank">${icon('bot')}<span><strong>${esc(s.openClaude)}</strong></span>${icon('external', 'icon ext')}</a>
    <hr>
    <button type="button" data-copy-url="${site.base}${L.prefix}llms-full.txt">${icon('copy')}<span><strong>${esc(s.copyAll)}</strong><small>llms-full.txt</small></span></button>
    <a href="${site.base}${L.prefix}llms.txt">${icon('file')}<span><strong>${esc(s.llmsTxt)}</strong></span></a>
  </div>
</div>`
}

export function docPage({ site, L, page, sections, alternates }) {
  const s = L.strings
  const toc = page.headings.filter((h) => h.level === 2 || h.level === 3)
  const pn = (p, dir) => p ? `<a class="pager-${dir}" href="${site.base}${L.prefix}docs/${p.key}/"><small>${esc(dir === 'prev' ? s.ui.prev : s.ui.next)}</small><span>${esc(p.title)}</span></a>` : '<span></span>'
  const body = `<div class="docs">
  ${sidebar(site, L, sections, page.key)}
  <article class="doc">
    <header class="doc-head">
      <p class="crumbs"><a href="${site.base}${L.prefix}docs/">${esc(s.docsHome.title)}</a><span>/</span>${esc(page.sectionTitle)}</p>
      <div class="doc-title-row"><h1>${esc(page.title)}</h1>${llmMenu(site, L, page)}</div>
      <p class="doc-lead">${esc(page.description)}</p>
      ${page.translated ? '' : `<p class="untranslated">${icon('globe')}${esc(s.ui.notTranslated)}</p>`}
    </header>
    <div class="prose">${page.html}</div>
    <footer class="doc-foot">
      <a class="edit-link" href="${site.repo}/edit/main/site/${esc(page.file)}" rel="noopener">${icon('github')}${esc(s.ui.edit)}</a>
      <nav class="pager">${pn(page.prev, 'prev')}${pn(page.next, 'next')}</nav>
    </footer>
  </article>
  <aside class="toc" aria-label="${esc(s.ui.onThisPage)}">
    ${toc.length ? `<p class="toc-title">${esc(s.ui.onThisPage)}</p><ul>${toc.map((h) => `<li class="toc-l${h.level}"><a href="#${h.id}">${esc(h.text)}</a></li>`).join('')}</ul>` : ''}
  </aside>
</div>`
  return layout({ site, L, title: page.title, description: page.description, body, alternates, bodyClass: 'page-doc', path: `docs/${page.key}/` })
}

export function docsHome({ site, L, sections, alternates }) {
  const s = L.strings, d = s.docsHome
  const body = `<div class="docs">
  ${sidebar(site, L, sections, null)}
  <article class="doc doc-home">
    <header class="doc-head"><h1>${esc(d.title)}</h1><p class="doc-lead">${esc(d.lead)}</p>
      <p class="link-row">
        <a class="btn btn-primary" href="${site.base}${L.prefix}docs/getting-started/install/">${esc(d.startCta)}</a>
        <a class="text-link" href="${site.base}${L.prefix}docs/plugin/install/">${esc(d.pluginCta)} ${icon('arrow')}</a>
        <button type="button" class="text-link" data-copy-url="${site.base}${L.prefix}llms-full.txt">${esc(s.llm.copyAll)} ${icon('copy')}</button>
      </p>
    </header>
    ${sections.map((sec, i) => `<section class="index-section">
      <h2><span>${String(i + 1).padStart(2, '0')}</span>${esc(sec.title)}</h2>
      <ul>${sec.pages.map((p) => `<li><a href="${site.base}${L.prefix}docs/${p.key}/"><strong>${esc(p.title)}</strong><span>${esc(p.description)}</span></a></li>`).join('')}</ul>
    </section>`).join('')}
  </article>
</div>`
  return layout({ site, L, title: d.title, description: d.lead, body, alternates, bodyClass: 'page-doc page-docs-home', path: 'docs/' })
}

export function creditsPage({ site, L, credits, alternates }) {
  const c = L.strings.credits
  const rows = credits.filter((m) => m.license)
  const body = `<div class="wrap narrow simple-page">
  <h1>${esc(c.title)}</h1>
  <p class="doc-lead">${esc(c.lead)}</p>
  ${rows.length ? `<div class="table-wrap"><table><thead><tr><th>${esc(c.work)}</th><th>${esc(c.author)}</th><th>${esc(c.license)}</th><th>${esc(c.source)}</th></tr></thead><tbody>
  ${rows.map((m) => `<tr><td>${esc(m.title)}${m.year ? ` (${esc(m.year)})` : ''}</td><td>${esc(m.author ?? '')}</td><td>${m.licenseUrl ? `<a href="${esc(m.licenseUrl)}" rel="noopener">${esc(m.license)}</a>` : esc(m.license)}</td><td>${m.page ? `<a href="${esc(m.page)}" rel="noopener">Wikimedia Commons</a>` : ''}</td></tr>`).join('')}
  </tbody></table></div>` : `<p>${esc(c.empty)}</p>`}
</div>`
  return layout({ site, L, title: c.title, description: c.lead, body, alternates, bodyClass: 'page-simple', path: 'credits/' })
}

export function notFoundPage({ site, L }) {
  const s = L.strings
  const body = `<div class="wrap narrow simple-page not-found">
  <img src="${site.base}logo.png" alt="" width="96" height="96">
  <h1>${esc(s.ui.notFoundTitle)}</h1>
  <p class="doc-lead">${esc(s.ui.notFoundText)}</p>
  <div class="cta-row"><a class="btn btn-primary" href="${site.base}">${icon('left')}${esc(s.ui.backHome)}</a><a class="btn btn-ghost" href="${site.base}docs/">${esc(s.nav.docs)}</a></div>
</div>`
  return layout({ site, L, title: s.ui.notFoundTitle, body, bodyClass: 'page-simple' })
}
