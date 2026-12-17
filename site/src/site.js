// Jellystics website: theme, menus, search, copy buttons, tabs, lightbox, table of contents.
(() => {
  const $ = (s, r = document) => r.querySelector(s)
  const $$ = (s, r = document) => [...r.querySelectorAll(s)]
  const body = document.body
  const base = body.dataset.base, prefix = body.dataset.prefix
  const i18n = JSON.parse($('#i18n')?.textContent || '{}')

  // ── Toast ──────────────────────────────────────────────────────────────────
  const toastEl = $('.toast')
  let toastTimer
  const toast = (msg) => { if (!toastEl) return; toastEl.textContent = msg; toastEl.hidden = false; clearTimeout(toastTimer); toastTimer = setTimeout(() => { toastEl.hidden = true }, 1800) }
  async function copyText(text) {
    try { await navigator.clipboard.writeText(text) } catch {
      const ta = Object.assign(document.createElement('textarea'), { value: text }); ta.style.position = 'fixed'; ta.style.opacity = '0'
      document.body.appendChild(ta); ta.select(); document.execCommand('copy'); ta.remove()
    }
  }

  // ── Theme ──────────────────────────────────────────────────────────────────
  $$('[data-theme-toggle]').forEach((b) => b.addEventListener('click', () => {
    const next = document.documentElement.dataset.theme === 'light' ? 'dark' : 'light'
    document.documentElement.dataset.theme = next
    try { localStorage.setItem('jellystics-site-theme', next) } catch {}
  }))

  // ── Menus (language, LLM) ──────────────────────────────────────────────────
  const closeMenus = (except) => $$('[data-menu]').forEach((b) => { if (b === except) return; b.setAttribute('aria-expanded', 'false'); const p = $(`[data-menu-panel="${b.dataset.menu}"]`, b.closest('.menu-wrap')); if (p) p.hidden = true })
  $$('[data-menu]').forEach((btn) => btn.addEventListener('click', (e) => {
    e.stopPropagation()
    const panel = $(`[data-menu-panel="${btn.dataset.menu}"]`, btn.closest('.menu-wrap'))
    const open = panel.hidden
    closeMenus(btn)
    panel.hidden = !open
    btn.setAttribute('aria-expanded', String(open))
    if (open) panel.querySelector('a, button')?.focus()
  }))
  document.addEventListener('click', (e) => { if (!e.target.closest('.menu')) closeMenus() })
  document.addEventListener('keydown', (e) => { if (e.key === 'Escape') closeMenus() })

  // ── Mobile navigation ──────────────────────────────────────────────────────
  $$('[data-nav-toggle]').forEach((b) => b.addEventListener('click', () => {
    const open = !body.classList.contains('nav-open')
    body.classList.toggle('nav-open', open)
    b.setAttribute('aria-expanded', String(open))
  }))
  $$('.sidebar a').forEach((a) => a.addEventListener('click', () => body.classList.remove('nav-open')))
  $('.sidebar a.active')?.scrollIntoView({ block: 'center' })

  // ── Copy buttons ───────────────────────────────────────────────────────────
  $$('.copy-code').forEach((btn) => btn.addEventListener('click', async () => {
    const code = btn.closest('.code-block').querySelector('pre').innerText.replace(/\n$/, '')
    await copyText(code)
    const label = btn.querySelector('span'); const old = label.textContent
    btn.classList.add('done'); label.textContent = i18n.copied
    setTimeout(() => { btn.classList.remove('done'); label.textContent = old }, 1600)
  }))
  $$('[data-copy-url]').forEach((btn) => btn.addEventListener('click', async () => {
    closeMenus()
    try {
      const res = await fetch(btn.dataset.copyUrl)
      if (!res.ok) throw new Error(res.status)
      // Safari needs the clipboard write in the gesture: ClipboardItem with a promise when available.
      await copyText(await res.text())
      toast(i18n.copied)
    } catch { window.open(btn.dataset.copyUrl, '_blank') }
  }))

  // ── Tabs ───────────────────────────────────────────────────────────────────
  $$('[data-tabs]').forEach((group) => {
    const tabs = $$(':scope > .tab-list > .tab', group)
    const select = (t) => {
      tabs.forEach((x) => { const on = x === t; x.setAttribute('aria-selected', String(on)); x.tabIndex = on ? 0 : -1; $('#' + x.getAttribute('aria-controls')).hidden = !on })
    }
    tabs.forEach((t, i) => {
      t.addEventListener('click', () => select(t))
      t.addEventListener('keydown', (e) => {
        const d = e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0
        if (!d) return
        const n = tabs[(i + d + tabs.length) % tabs.length]; select(n); n.focus()
      })
    })
  })

  // ── Lightbox ───────────────────────────────────────────────────────────────
  const lb = $('.lightbox')
  if (lb) {
    const img = $('img', lb)
    const close = () => { lb.hidden = true; img.src = '' }
    $$('[data-zoom]').forEach((b) => b.addEventListener('click', () => { img.src = b.dataset.zoom; img.alt = b.querySelector('img')?.alt || ''; lb.hidden = false; $('.lightbox-close', lb).focus() }))
    lb.addEventListener('click', close)
    document.addEventListener('keydown', (e) => { if (e.key === 'Escape' && !lb.hidden) close() })
  }

  // ── Table of contents: highlight the section in view ───────────────────────
  const tocLinks = $$('.toc a')
  if (tocLinks.length && 'IntersectionObserver' in window) {
    const targets = tocLinks.map((a) => document.getElementById(decodeURIComponent(a.hash.slice(1)))).filter(Boolean)
    const visible = new Set()
    const io = new IntersectionObserver((entries) => {
      entries.forEach((e) => e.isIntersecting ? visible.add(e.target.id) : visible.delete(e.target.id))
      const first = targets.find((t) => visible.has(t.id))
      if (first) tocLinks.forEach((a) => a.classList.toggle('active', a.hash === '#' + first.id))
    }, { rootMargin: '-70px 0px -65% 0px' })
    targets.forEach((t) => io.observe(t))
  }

  // ── Search ─────────────────────────────────────────────────────────────────
  const dlg = $('.search-dialog')
  if (dlg) {
    const input = $('input', dlg), list = $('.search-results', dlg)
    let index = null, active = 0, results = []
    const norm = (s) => s.toLowerCase().normalize('NFD').replace(/[\u0300-\u036f]/g, '')
    const escH = (s) => s.replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' })[c])
    const load = async () => { if (!index) index = await fetch(`${base}${prefix}search-index.json`).then((r) => r.json()).catch(() => []) ; return index }
    const highlight = (text, terms) => {
      let out = escH(text)
      terms.forEach((t) => { if (t.length > 1) out = out.replace(new RegExp(`(${t.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')})`, 'gi'), '<mark>$1</mark>') })
      return out
    }
    const snippet = (text, terms) => {
      const n = norm(text); let at = -1
      for (const t of terms) { at = n.indexOf(t); if (at >= 0) break }
      if (at < 0) return text.slice(0, 140)
      const start = Math.max(0, at - 50)
      return (start ? '…' : '') + text.slice(start, start + 160) + '…'
    }
    const run = async () => {
      const q = norm(input.value.trim())
      if (!q) { list.innerHTML = `<li class="r-empty">${escH(i18n.searchEmpty || '')}</li>`; results = []; return }
      const terms = q.split(/\s+/).filter(Boolean)
      const idx = await load()
      results = []
      for (const p of idx) {
        const t = norm(p.t), d = norm(p.d), x = norm(p.x)
        if (!terms.every((w) => t.includes(w) || d.includes(w) || x.includes(w) || p.h.some(([h]) => norm(h).includes(w)))) continue
        let score = 0
        for (const w of terms) { if (t.includes(w)) score += 10; if (t.startsWith(w)) score += 5; if (d.includes(w)) score += 4; if (x.includes(w)) score += 1 }
        const head = p.h.find(([h]) => terms.every((w) => norm(h).includes(w)))
        if (head) score += 6
        results.push({ p, score, head })
      }
      results.sort((a, b) => b.score - a.score)
      results = results.slice(0, 12)
      active = 0
      list.innerHTML = results.length
        ? results.map((r, i) => `<li><a href="${r.p.u}${r.head ? '#' + r.head[1] : ''}" aria-selected="${i === 0}"><span class="r-section">${escH(r.p.s)}${r.head ? ' · ' + highlight(r.head[0], terms) : ''}</span><span class="r-title">${highlight(r.p.t, terms)}</span><span class="r-snippet">${highlight(snippet(r.p.x, terms), terms)}</span></a></li>`).join('')
        : `<li class="r-empty">${escH(i18n.noResults || '')} « ${escH(input.value)} »</li>`
    }
    const open = () => { if (!dlg.open) { dlg.showModal(); input.select(); run(); load() } }
    $$('[data-search-open]').forEach((b) => b.addEventListener('click', open))
    document.addEventListener('keydown', (e) => {
      if ((e.key === 'k' && (e.metaKey || e.ctrlKey)) || (e.key === '/' && !/input|textarea/i.test(document.activeElement.tagName))) { e.preventDefault(); open() }
    })
    input.addEventListener('input', run)
    input.addEventListener('keydown', (e) => {
      const links = $$('a', list)
      if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
        e.preventDefault(); if (!links.length) return
        active = (active + (e.key === 'ArrowDown' ? 1 : -1) + links.length) % links.length
        links.forEach((a, i) => a.setAttribute('aria-selected', String(i === active)))
        links[active].scrollIntoView({ block: 'nearest' })
      } else if (e.key === 'Enter' && links[active]) { e.preventDefault(); location.href = links[active].href }
    })
    dlg.addEventListener('click', (e) => { if (e.target === dlg) dlg.close() })
    list.addEventListener('click', (e) => { if (e.target.closest('a')) dlg.close() })
  }
})()
