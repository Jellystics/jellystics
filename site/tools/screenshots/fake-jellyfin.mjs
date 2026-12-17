#!/usr/bin/env node
// A fake Jellyfin server with the Jellystics plugin, for the screenshots. It answers what the Jellystics backend
// calls: users, libraries and items (full sync), sessions (Live page), images, and the plugin API (plays, library
// events, user data, logins, « Mes statistiques » link). It also serves the « Mes statistiques » page under
// /Jellystics/Me/ like the plugin does, relaying ./api/* to Jellystics /api/me/* with the shared secret.
//
//   node fake-jellyfin.mjs   (env: JF_PORT=8096 DEMO_NOW=<iso> DEMO_TZ=<iana> WEB_DIR=<frontend build> WORK_DIR=.work)
import { createHash } from 'node:crypto'
import { createReadStream, existsSync, statSync } from 'node:fs'
import { createServer } from 'node:http'
import { extname, join, normalize } from 'node:path'
import { API_KEY, buildCatalog, dashed, JF_VERSION, publicItem, ROOT, SERVER_ID, SERVER_NAME, users } from './lib/catalog.mjs'
import { generate } from './lib/generate.mjs'
import { imagePath } from './lib/images.mjs'

const PORT = Number(process.env.JF_PORT || 8096)
const NOW = process.env.DEMO_NOW ? new Date(process.env.DEMO_NOW) : new Date()
const TZ = process.env.DEMO_TZ || 'Europe/Paris'
const WORK = process.env.WORK_DIR || join(ROOT, '.work')
const WEB = process.env.WEB_DIR || join(WORK, 'web')
const PLUGIN_VERSION = '1.7.0.0'

const cat = buildCatalog(NOW)
const data = generate(cat, { now: NOW, tz: TZ })
const tables = { Plays: data.plays, LibraryEvents: data.libraryEvents, UserDataEvents: data.userData, Logins: data.logins }
const maxVersion = Math.max(...Object.values(tables).flatMap((t) => t.map((r) => r.version)))
const norm = (id) => String(id ?? '').replace(/-/g, '').toLowerCase()
const userById = new Map(users.map((u) => [u.id, u]))
const tokens = new Map() // token -> user
let link = null // { url, secret } pushed by Jellystics (POST /Jellystics/Link)
let linkReachable = null

console.log(`[fake-jellyfin] ${cat.items.length} items, ${data.plays.length} plays, ${data.sessions.length} live sessions, tz ${TZ}, now ${NOW.toISOString()}`)

const lastPlay = new Map()
for (const p of data.plays) lastPlay.set(norm(p.userId), p.endedAt)
const lastLogin = new Map()
for (const l of data.logins) if (l.success) lastLogin.set(norm(l.userId), l.at)

function jfUser(u) {
  return {
    Name: u.name, ServerId: SERVER_ID, Id: u.id, HasPassword: true, HasConfiguredPassword: true, HasConfiguredEasyPassword: false, EnableAutoLogin: false,
    LastLoginDate: lastLogin.get(u.id) ?? null, LastActivityDate: lastPlay.get(u.id) ?? null,
    Configuration: { PlayDefaultAudioTrack: true, SubtitleMode: 'Default' },
    Policy: { IsAdministrator: !!u.admin, IsHidden: false, IsDisabled: false, EnableRemoteAccess: true, EnableMediaPlayback: true, AuthenticationProviderId: 'Jellyfin.Server.Implementations.Users.DefaultAuthenticationProvider' },
  }
}

function libraryView(l) {
  return { Name: l.name, ServerId: SERVER_ID, Id: l.id, Etag: l.id.slice(0, 8), DateCreated: '2024-11-02T18:00:00.0000000Z', CanDelete: false, CanDownload: false, SortName: l.name.toLowerCase(), IsFolder: true, Type: 'CollectionFolder', CollectionType: l.type, ImageTags: { Primary: l.id.slice(0, 16) }, LocationType: 'FileSystem' }
}

const send = (res, status, body, headers = {}) => {
  const json = body === undefined ? '' : JSON.stringify(body)
  res.writeHead(status, { 'Content-Type': 'application/json; charset=utf-8', ...headers })
  res.end(json)
}
const TYPES = { '.html': 'text/html; charset=utf-8', '.js': 'text/javascript', '.css': 'text/css', '.json': 'application/json', '.png': 'image/png', '.svg': 'image/svg+xml', '.jpg': 'image/jpeg', '.woff2': 'font/woff2', '.webmanifest': 'application/manifest+json' }
function sendFile(res, path, headers = {}) {
  if (!existsSync(path) || !statSync(path).isFile()) return send(res, 404, { error: 'not found' })
  res.writeHead(200, { 'Content-Type': TYPES[extname(path)] ?? 'application/octet-stream', 'Cache-Control': 'public, max-age=3600', ...headers })
  createReadStream(path).pipe(res)
}
const readBody = (req) => new Promise((ok) => { let b = ''; req.on('data', (c) => (b += c)); req.on('end', () => { try { ok(b ? JSON.parse(b) : {}) } catch { ok({}) } }) })

/** Token of the request (Authorization: MediaBrowser Token="…", X-Emby-Token, api_key). */
function tokenOf(req, url) {
  const auth = req.headers.authorization || req.headers['x-emby-authorization'] || ''
  const m = /Token="([^"]+)"/i.exec(auth)
  return m?.[1] || req.headers['x-emby-token'] || req.headers['x-mediabrowser-token'] || url.searchParams.get('api_key') || ''
}

function imageFor(id, kind) {
  const it = cat.byId.get(id)
  if (it) {
    if (it._kind === 'episode' || kind === 'Thumb') return imagePath(WORK, 'thumbs', it._series?._key ?? it._key)
    if (it._kind === 'season') return imagePath(WORK, 'posters', it._series._key)
    return imagePath(WORK, it._image.dir, it._image.key)
  }
  const lib = cat.libraries.find((l) => l.id === id)
  if (lib) return join(WORK, 'images', 'libraries', `${lib.key}.jpg`)
  return null
}

function itemsQuery(q) {
  let list = cat.items
  const ids = q.get('Ids') || q.get('ids')
  if (ids) {
    const want = new Set(ids.split(',').map(norm))
    list = list.filter((i) => want.has(i.Id))
  } else {
    const parent = norm(q.get('ParentId') || q.get('parentId'))
    if (parent) {
      const lib = cat.libraries.find((l) => l.id === parent)
      list = lib ? list.filter((i) => i._library === lib.key) : list.filter((i) => i.ParentId === parent || i.SeriesId === parent || i.AlbumId === parent)
    }
    const types = (q.get('IncludeItemTypes') || q.get('includeItemTypes') || '').split(',').filter(Boolean)
    if (types.length) list = list.filter((i) => types.includes(i.Type))
  }
  const start = Number(q.get('StartIndex') || 0)
  const limit = Number(q.get('Limit') || 1000)
  return { Items: list.slice(start, start + limit).map(publicItem), TotalRecordCount: list.length, StartIndex: start }
}

function pluginInfo() {
  const counts = { plays: data.plays.length, libraryEvents: data.libraryEvents.length, userDataEvents: data.userData.length, logins: data.logins.length }
  return {
    pluginVersion: PLUGIN_VERSION, schemaVersion: 1, cursor: maxVersion, databaseId: 'b1c4e0f2-7d4a-4c1e-9a55-2f7e1d0c9a31',
    firstPlayAt: data.plays[0]?.startedAt ?? null, serverTimeZone: TZ,
    meLinked: !!link, meReachable: link ? linkReachable : null,
    meSecretFingerprint: link ? createHash('sha256').update(link.secret).digest('hex').slice(0, 16) : null,
    meLinkedUrl: link?.url ?? null, meError: link && linkReachable === false ? 'unreachable' : null,
    counts,
  }
}

async function relayMe(req, res, url, rest) {
  if (!link) return send(res, 503, { error: 'notLinked' })
  const user = tokens.get(tokenOf(req, url))
  if (!user) return send(res, 401, undefined)
  try {
    const r = await fetch(`${link.url}/api/me/${rest}${url.search}`, { headers: { 'X-Jellystics-Secret': link.secret, 'X-Jellystics-User': user.id, Accept: 'application/json' } })
    const body = Buffer.from(await r.arrayBuffer())
    res.writeHead(r.status, { 'Content-Type': r.headers.get('content-type') ?? 'application/json' })
    res.end(body)
  } catch {
    send(res, 502, { error: 'unreachable' })
  }
}

const server = createServer(async (req, res) => {
  const url = new URL(req.url, `http://${req.headers.host || 'localhost'}`)
  const path = url.pathname.replace(/\/+$/, '') || '/'
  const lower = path.toLowerCase()
  const method = req.method
  if (process.env.JF_DEBUG) console.log(method, url.pathname + url.search)
  let m

  // --- system / auth --------------------------------------------------------------------------------------------
  if (lower === '/system/info/public' || lower === '/system/info') {
    return send(res, 200, { LocalAddress: `http://127.0.0.1:${PORT}`, ServerName: SERVER_NAME, Version: JF_VERSION, ProductName: 'Jellyfin Server', OperatingSystem: 'Linux', OperatingSystemDisplayName: 'Linux', Id: SERVER_ID, StartupWizardCompleted: true, HasPendingRestart: false, IsShuttingDown: false, CanSelfRestart: true, EncoderLocation: 'System', SystemArchitecture: 'X64', WebSocketPortNumber: PORT })
  }
  if (lower === '/users/authenticatebyname' && method === 'POST') {
    const body = await readBody(req)
    const u = users.find((x) => x.name.toLowerCase() === String(body.Username ?? '').toLowerCase())
    if (!u) return send(res, 401, undefined)
    const token = createHash('sha1').update(`tok:${u.key}:${req.headers.authorization ?? ''}`).digest('hex')
    tokens.set(token, u)
    return send(res, 200, { User: jfUser(u), AccessToken: token, ServerId: SERVER_ID, SessionInfo: { Id: token.slice(0, 32), UserId: u.id, UserName: u.name } })
  }
  if (lower === '/sessions/logout' && method === 'POST') return send(res, 204, undefined)
  if (lower === '/users/me') {
    const u = tokens.get(tokenOf(req, url))
    return u ? send(res, 200, jfUser(u)) : send(res, 401, undefined)
  }
  if (lower === '/users') return send(res, 200, users.map(jfUser))
  if ((m = /^\/users\/([0-9a-f-]{32,36})\/views$/i.exec(path))) return send(res, 200, { Items: cat.libraries.map(libraryView), TotalRecordCount: cat.libraries.length, StartIndex: 0 })
  if ((m = /^\/users\/([0-9a-f-]{32,36})\/items\/latest$/i.exec(path))) {
    const parent = norm(url.searchParams.get('ParentId'))
    const lib = cat.libraries.find((l) => l.id === parent)
    const types = lib?.type === 'tvshows' ? ['Episode'] : lib?.type === 'music' ? ['MusicAlbum'] : ['Movie', 'Episode', 'MusicAlbum']
    const list = cat.items.filter((i) => types.includes(i.Type) && (!lib || i._library === lib.key)).sort((a, b) => b.DateCreated.localeCompare(a.DateCreated))
    return send(res, 200, list.slice(0, Number(url.searchParams.get('Limit') || 20)).map(publicItem))
  }
  if ((m = /^\/users\/([0-9a-f-]{32,36})$/i.exec(path))) {
    const u = userById.get(norm(m[1]))
    return u ? send(res, 200, jfUser(u)) : send(res, 404, undefined)
  }
  if ((m = /^\/users\/([0-9a-f-]{32,36})\/images\/(\w+)/i.exec(path))) return send(res, 404, undefined)

  // --- items / images -----------------------------------------------------------------------------------------
  if ((m = /^\/items\/([0-9a-f-]{32,36})\/images\/(\w+)/i.exec(path))) {
    const file = imageFor(norm(m[1]), m[2])
    return file && existsSync(file) ? sendFile(res, file) : send(res, 404, undefined)
  }
  if ((m = /^\/(?:users\/[0-9a-f-]+\/)?items\/([0-9a-f-]{32,36})$/i.exec(path))) {
    const it = cat.byId.get(norm(m[1]))
    if (!it) return send(res, 404, undefined)
    return send(res, 200, { ...publicItem(it), UserData: { PlaybackPositionTicks: 0, PlayCount: 1, IsFavorite: false, Played: true, Key: it.Id } })
  }
  if (lower === '/items') return send(res, 200, itemsQuery(url.searchParams))
  if (lower === '/sessions') {
    const idle = users.filter((u) => !data.sessions.some((s) => s.UserId === u.id)).slice(0, 2).map((u, i) => ({ Id: `idle${i}${u.id.slice(0, 26)}`, UserId: u.id, UserName: u.name, Client: 'Jellyfin Web', DeviceName: 'Firefox', DeviceId: `idle-${u.key}`, ApplicationVersion: JF_VERSION, IsActive: true, LastActivityDate: new Date(Date.now() - 600_000).toISOString(), PlayState: { IsPaused: false, CanSeek: false }, ServerId: SERVER_ID }))
    // Positions advance with the wall clock, like Jellyfin's extrapolation.
    const elapsed = Date.now() - startedAt
    const live = data.sessions.map(({ _user, _elapsedMs, ...s }) => {
      if (s.PlayState.IsPaused) return s
      const pos = Math.min(s.NowPlayingItem.RunTimeTicks, s.PlayState.PositionTicks + elapsed * 10_000)
      const now = new Date().toISOString()
      return { ...s, LastActivityDate: now, LastPlaybackCheckIn: now, PlayState: { ...s.PlayState, PositionTicks: pos } }
    })
    return send(res, 200, [...live, ...idle])
  }
  if (lower === '/plugins') {
    return send(res, 200, [
      { Name: 'Jellystics', Version: PLUGIN_VERSION, ConfigurationFileName: 'Jellyfin.Plugin.Jellystics.xml', Description: 'Precise playback statistics for Jellystics', Id: 'f2c3a9d1b6e84a5f9c0d7e1a2b3c4d5e', CanUninstall: true, HasImage: false, Status: 'Active' },
      { Name: 'TMDb', Version: JF_VERSION + '.0', ConfigurationFileName: 'Jellyfin.Plugin.Tmdb.xml', Id: 'b8715ed16c4745289ad3f72deb539cd4', CanUninstall: false, Status: 'Active' },
      { Name: 'Intro Skipper', Version: '1.10.11.4', ConfigurationFileName: 'ConfusedPolarBear.Plugin.IntroSkipper.xml', Id: 'c83d86bb2a1c4b0f8b3f2a4a8b3c1d0e', CanUninstall: true, Status: 'Active' },
    ])
  }

  // --- Jellystics plugin ---------------------------------------------------------------------------------------
  if (lower === '/jellystics/info') return send(res, 200, pluginInfo())
  if ((m = /^\/jellystics\/(plays|libraryevents|userdataevents|logins)$/i.exec(path))) {
    const table = Object.keys(tables).find((k) => k.toLowerCase() === m[1].toLowerCase())
    const since = Number(url.searchParams.get('since') || 0)
    const limit = Math.min(1000, Number(url.searchParams.get('limit') || 500))
    const rows = tables[table].filter((r) => r.version > since)
    const page = rows.slice(0, limit)
    return send(res, 200, { items: page, next: page.length ? page[page.length - 1].version : since, hasMore: rows.length > limit })
  }
  if (lower === '/jellystics/link' && method === 'POST') {
    const body = await readBody(req)
    link = { url: String(body.url ?? '').replace(/\/+$/, ''), secret: String(body.secret ?? '') }
    try {
      const r = await fetch(`${link.url}/api/me/health`, { headers: { 'X-Jellystics-Secret': link.secret } })
      linkReachable = r.ok
    } catch { linkReachable = false }
    console.log(`[fake-jellyfin] linked to ${link.url} (reachable: ${linkReachable})`)
    return send(res, 200, { linked: true, reachable: linkReachable })
  }
  if (lower === '/jellystics/import/plays' && method === 'POST') {
    const body = await readBody(req)
    const n = Array.isArray(body.items) ? body.items.length : 0
    return send(res, 200, { received: n, imported: 0, skipped: n, rejected: 0 })
  }
  // « Mes statistiques »: the page (frontend me build) and its API relay.
  if (lower === '/jellystics/me' && !url.pathname.endsWith('/')) { res.writeHead(302, { Location: '/Jellystics/Me/' }); return res.end() }
  if ((m = /^\/jellystics\/me\/api\/(.+)$/i.exec(url.pathname))) return relayMe(req, res, url, m[1])
  if ((m = /^\/jellystics\/me(\/.*)?$/i.exec(url.pathname))) {
    const rest = (m[1] || '/').replace(/^\/+/, '')
    const file = normalize(join(WEB, rest || 'me.html'))
    if (!file.startsWith(WEB)) return send(res, 404, undefined)
    if (existsSync(file) && statSync(file).isFile()) return sendFile(res, file, extname(file) === '.html' ? { 'Cache-Control': 'no-cache' } : {})
    return extname(rest) ? send(res, 404, undefined) : sendFile(res, join(WEB, 'me.html'), { 'Cache-Control': 'no-cache' })
  }
  if (lower === '/web' || lower.startsWith('/web/') || lower === '/') {
    res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' })
    return res.end(`<!doctype html><html><head><meta charset="utf-8"><title>Jellyfin</title></head><body style="background:#101010;color:#ddd;font-family:sans-serif"><p>Jellyfin (demo)</p></body></html>`)
  }
  if (lower.startsWith('/user_usage_stats')) return send(res, 404, undefined)
  if (process.env.JF_DEBUG) console.log('[fake-jellyfin] 404', method, url.pathname)
  return send(res, 404, undefined)
})

const startedAt = Date.now()
server.listen(PORT, '0.0.0.0', () => console.log(`[fake-jellyfin] listening on http://127.0.0.1:${PORT} (API key ${API_KEY})`))
export { data, cat }
