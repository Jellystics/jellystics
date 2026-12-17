// Takes the screenshots listed in shots.json from the running demo (started by run.mjs), for every language.
// Output: site/public/screenshots/<lang>/<name>.jpg (1440×900 at 1x, phone shots with an iPhone 14 profile).
import { mkdirSync, readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { join } from 'node:path'
import { jid, ROOT } from './lib/catalog.mjs'

// Playwright is installed globally (not a dependency of this folder): require() honours NODE_PATH.
const require = createRequire(import.meta.url)
const { chromium, devices } = require('playwright')

const OUT = process.env.SHOTS_OUT || join(ROOT, '..', '..', 'public', 'screenshots')
const SHOTS = JSON.parse(readFileSync(join(ROOT, 'shots.json'), 'utf8'))
const VIEWPORT = { width: 1440, height: 900 }
const QUALITY = 85

const id = {
  movie: jid('movie:metropolis'),
  library: jid('library:movies'),
  series: jid('series:sherlock-holmes-1954'),
  episode: jid('episode:sherlock-holmes-1954:1:10'),
  artist: jid('artist:beethoven'),
  album: jid('album:debussy-bergamasque'),
  track: jid('track:debussy-bergamasque:3'),
  user: jid('user:alice'),
  other: jid('user:marc'),
  meUser: jid('user:lea'),
}

const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

/** Waits for the page to be fully drawn: no request in flight, no skeleton, images loaded, charts animated. */
async function settle(page, extra = 700) {
  await page.waitForLoadState('networkidle', { timeout: 15_000 }).catch(() => {})
  await page.waitForFunction(() => !document.querySelector('[class*="_sk_"]'), null, { timeout: 15_000 }).catch(() => console.warn('  skeleton still visible'))
  await page.waitForFunction(() => [...document.images].every((i) => i.complete), null, { timeout: 10_000 }).catch(() => {})
  await page.evaluate(() => document.fonts.ready)
  await sleep(extra)
}

/**
 * The demo runs on loopback ports; a real install shows LAN addresses. Display-only rewrite of the page (text and
 * input values), right before the screenshot.
 */
const ADDRESSES = [['127.0.0.1:8096', '192.168.1.10:8096'], ['127.0.0.1:3300', '192.168.1.20:3000'], ['127.0.0.1:3301', '192.168.1.20:3000']]
async function lanAddresses(page) {
  await page.evaluate((pairs) => {
    const fix = (v) => pairs.reduce((a, [from, to]) => a.split(from).join(to), v)
    const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT)
    for (let n = walk.nextNode(); n; n = walk.nextNode()) if (n.nodeValue.includes('127.0.0.1')) n.nodeValue = fix(n.nodeValue)
    for (const i of document.querySelectorAll('input')) if (i.value.includes('127.0.0.1')) i.value = fix(i.value)
    for (const e of document.querySelectorAll('[title*="127.0.0.1"]')) e.title = fix(e.title)
  }, ADDRESSES)
}

async function shot(page, lang, name, opts = {}) {
  await lanAddresses(page)
  const dir = join(OUT, lang)
  mkdirSync(dir, { recursive: true })
  const file = join(dir, `${name}.jpg`)
  await page.screenshot({ path: file, type: 'jpeg', quality: QUALITY, ...opts })
  console.log(`  ${lang}/${name}.jpg`)
}

/** Dashboard routes and the UI state to open before the screenshot. */
const PAGES = {
  overview: { path: '/' },
  'overview-compare': { path: '/?compare=1' },
  'period-picker': { path: '/', open: async (p) => { await p.locator('header button:has(svg.lucide-calendar-days)').first().click(); await sleep(400) } },
  search: { path: '/', open: async (p) => { await p.keyboard.press('Control+k'); await sleep(300); await p.keyboard.type('sher', { delay: 60 }); await sleep(900) } },
  live: { path: '/live', wait: 1500 },
  history: { path: '/history' },
  'history-calendar': { path: '/history?view=calendar' },
  libraries: { path: '/libraries' },
  library: { path: `/libraries/${id.library}` },
  'library-stats': { path: `/libraries/${id.library}?tab=stats&range=90d` },
  movie: { path: `/movies/${id.movie}?range=ytd` },
  series: { path: `/series/${id.series}?range=ytd` },
  episode: { path: `/series/${id.series}/episodes/${id.episode}?range=ytd` },
  artist: { path: `/artists/${id.artist}?range=90d` },
  album: { path: `/albums/${id.album}?range=90d` },
  'album-tracks': { path: `/albums/${id.album}?range=90d&track=${id.track}` },
  users: { path: '/users' },
  user: { path: `/users/${id.user}?range=90d` },
  'user-taste': { path: `/users/${id.user}?tab=taste&range=ytd` },
  'user-compare': { path: `/users/${id.user}?range=90d&vs=${id.other}`, open: async (p) => { await p.locator('[class*="compare"], h2:text-matches("compar", "i")').first().scrollIntoViewIfNeeded().catch(() => {}); await sleep(400) } },
  recap: { path: `/users/${id.user}/recap/${new Date().getFullYear()}` },
  insights: { path: '/insights?range=90d' },
  discover: { path: '/discover?range=90d' },
  playback: { path: '/playback?range=90d' },
  'settings-config': { path: '/settings/config' },
  // The plugin card: the one showing the plugin version (language independent).
  'settings-plugin': { path: '/settings/config', open: async (p) => {
    await p.getByText('1.7.0.0', { exact: true }).first().evaluate((el) => {
      let card = el
      while (card.parentElement && !/card/i.test(card.className)) card = card.parentElement
      card.scrollIntoView({ block: 'start' })
      const main = document.scrollingElement
      main.scrollTop -= 72
      for (let n = card.parentElement; n; n = n.parentElement) if (n.scrollHeight > n.clientHeight + 4 && getComputedStyle(n).overflowY !== 'visible') n.scrollTop -= 72
    })
    await sleep(400)
  } },
  'settings-tasks': { path: '/settings/tasks' },
  'settings-backup': { path: '/settings/backup' },
  'settings-logs': { path: '/settings/logs' },
  'settings-webhooks': { path: '/settings/webhooks' },
  'settings-notifications': { path: '/settings/notifications', standalone: true },
  'settings-apikeys': { path: '/settings/apikeys' },
  'settings-about': { path: '/settings/about' },
}

async function newContext(browser, { lang, tz, theme = 'dark', mobile = false }) {
  const base = mobile ? { ...devices['iPhone 14'] } : { viewport: VIEWPORT, deviceScaleFactor: 1 }
  const ctx = await browser.newContext({ ...base, locale: lang === 'en' ? 'en-US' : lang === 'fr' ? 'fr-FR' : 'es-ES', timezoneId: tz, colorScheme: theme })
  await ctx.addInitScript(([l, t]) => {
    try { localStorage.setItem('i18nextLng', l); localStorage.setItem('jellystics-theme-mode', t) } catch { /* ignore */ }
  }, [lang, theme])
  return ctx
}

async function login(ctx, app) {
  const page = await ctx.newPage()
  await page.goto(`${app}/login`)
  await page.locator('#jf-user').fill('Alice')
  await page.locator('#jf-pass').fill('demo')
  await page.locator('form button[type=submit]').click()
  await page.waitForURL((u) => !u.pathname.startsWith('/login'), { timeout: 15_000 })
  await settle(page)
  return page
}

export async function capture({ app, setup, jf, tz, only, langs }) {
  const want = (n) => !only || only.includes(n)
  const browser = await chromium.launch()
  const missing = Object.keys(SHOTS).filter((n) => !PAGES[n] && !['login', 'setup', 'me', 'me-mobile', 'overview-mobile', 'overview-light'].includes(n))
  if (missing.length) console.warn('no recipe for', missing.join(', '))
  try {
    for (const lang of langs) {
      console.log(`[capture] ${lang}`)
      // Signed-out screens.
      if (want('login') || want('setup')) {
        const ctx = await newContext(browser, { lang, tz })
        const page = await ctx.newPage()
        if (want('login')) {
          await page.goto(`${app}/login`); await page.locator('#jf-user').waitFor()
          await page.locator('#jf-user').fill('Alice'); await settle(page, 300)
          await shot(page, lang, 'login')
        }
        if (want('setup')) {
          await page.goto(`${setup}/login`); await page.locator('#jf-url').waitFor()
          await page.locator('#jf-url').fill('http://192.168.1.10:8096')
          await page.locator('#jf-key').fill('a3f0c9e1d2b84f6c9e7a1b2c3d4e5f60')
          await settle(page, 300)
          await shot(page, lang, 'setup')
        }
        await ctx.close()
      }
      // Dashboard, dark theme.
      const ctx = await newContext(browser, { lang, tz })
      await ctx.grantPermissions(['notifications'], { origin: app })
      const page = await login(ctx, app)
      for (const [name, def] of Object.entries(PAGES)) {
        if (!want(name) || !SHOTS[name]) continue
        if (def.standalone) {
          // Installed app (PWA): notifications are only offered there.
          await page.addInitScript(() => {
            Object.defineProperty(navigator, 'standalone', { get: () => true })
            // Headless Chromium reports notifications as denied: show the state of a device that has not chosen yet.
            if (window.Notification) Object.defineProperty(Notification, 'permission', { get: () => 'default' })
          })
        }
        await page.goto(`${app}${def.path}`)
        await settle(page, def.wait ?? 700)
        if (def.open) { await def.open(page); await settle(page, 400) }
        await shot(page, lang, name)
      }
      await ctx.close()
      if (want('overview-light')) {
        const c = await newContext(browser, { lang, tz, theme: 'light' })
        const p = await login(c, app)
        await p.goto(`${app}/`); await settle(p)
        await shot(p, lang, 'overview-light')
        await c.close()
      }
      if (want('overview-mobile')) {
        const c = await newContext(browser, { lang, tz, mobile: true })
        const p = await login(c, app)
        await p.goto(`${app}/`); await settle(p)
        await shot(p, lang, 'overview-mobile')
        await c.close()
      }
      // « Mes statistiques », on the Jellyfin origin (served by the plugin), signed in to Jellyfin as Léa.
      for (const [name, mobile] of [['me', false], ['me-mobile', true]]) {
        if (!want(name)) continue
        const r = await fetch(`${jf}/Users/AuthenticateByName`, { method: 'POST', headers: { 'Content-Type': 'application/json', Authorization: `MediaBrowser Client="Jellyfin Web", Device="Firefox", DeviceId="shots-${lang}-${name}", Version="10.11.5"` }, body: JSON.stringify({ Username: 'Léa', Pw: 'demo' }) })
        const auth = await r.json()
        const c = await newContext(browser, { lang, tz, mobile })
        await c.addInitScript(([origin, token, userId, l]) => {
          localStorage.setItem('jellyfin_credentials', JSON.stringify({ Servers: [{ Id: 'demo', Name: 'Maison', AccessToken: token, UserId: userId, ManualAddress: origin, DateLastAccessed: Date.now() }] }))
          localStorage.setItem(`${userId}-language`, l)
        }, [jf, auth.AccessToken, auth.User.Id, lang])
        const p = await c.newPage()
        await p.goto(`${jf}/Jellystics/Me/`)
        await settle(p, 900)
        await shot(p, lang, name)
        await c.close()
      }
    }
  } finally {
    await browser.close()
  }
}

// Standalone: node capture.mjs --app=http://127.0.0.1:3300 --setup=http://127.0.0.1:3301 --jf=http://127.0.0.1:8096 --tz=Europe/Paris [--only=a,b] [--lang=fr]
if (import.meta.url === `file://${process.argv[1]}`) {
  const a = Object.fromEntries(process.argv.slice(2).map((x) => { const [k, v] = x.replace(/^--/, '').split('='); return [k, v ?? true] }))
  await capture({
    app: a.app || 'http://127.0.0.1:3300', setup: a.setup || 'http://127.0.0.1:3301', jf: a.jf || 'http://127.0.0.1:8096', tz: a.tz || process.env.DEMO_TZ || 'Europe/Paris',
    only: a.only ? String(a.only).split(',') : null, langs: a.lang ? String(a.lang).split(',') : ['en', 'fr', 'es'],
  })
}
