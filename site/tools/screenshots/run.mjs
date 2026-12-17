#!/usr/bin/env node
// End-to-end screenshot pipeline: build the real app, start it on a fresh database with the fake Jellyfin, let
// it sync the demo catalogue and ingest the demo history through its plugin sync, add the bits a long-running
// server has (task history, backups, webhooks, API keys, geolocation cache), then take every screenshot.
//
//   node run.mjs                 build + seed + capture (all languages)
//   node run.mjs --serve         build + seed, then keep everything running (http://127.0.0.1:3300, login "Alice")
//   node run.mjs --no-build      reuse .work/web and .work/jellystics
//   node run.mjs --only=overview,live --lang=fr
//
// Env: PGHOST (localhost) PGPORT (55432) PGUSER (postgres) PGPASSWORD, DEMO_TZ (default: a zone where it is
// evening now, so the Live page shows a busy evening), APP_PORT (3300), JF_PORT (8096).
import { execFileSync, spawn } from 'node:child_process'
import { cpSync, existsSync, mkdirSync, rmSync, writeFileSync, utimesSync, readdirSync, renameSync } from 'node:fs'
import { join } from 'node:path'
import pg from 'pg'
import { API_KEY, buildCatalog, places, ROOT, users } from './lib/catalog.mjs'
import { prepareImages } from './lib/images.mjs'
import { eveningZone, localParts, localToUtc } from './lib/time.mjs'

const args = Object.fromEntries(process.argv.slice(2).map((a) => { const [k, v] = a.replace(/^--/, '').split('='); return [k, v ?? true] }))
const REPO = join(ROOT, '..', '..', '..')
const WORK = join(ROOT, '.work')
const WEB = join(WORK, 'web')
const BIN = join(WORK, 'jellystics')
const APP_PORT = Number(process.env.APP_PORT || 3300)
const JF_PORT = Number(process.env.JF_PORT || 8096)
const PG = { host: process.env.PGHOST || 'localhost', port: Number(process.env.PGPORT || 55432), user: process.env.PGUSER || 'postgres', password: process.env.PGPASSWORD || '' }
const DB = 'jellystics_demo'
const DB_SETUP = 'jellystics_demo_setup'
const VERSION = args.version || '1.7.0'
const NOW = new Date()
const TZ = process.env.DEMO_TZ || eveningZone(NOW)
const log = (...a) => console.log('[shots]', ...a)
const sleep = (ms) => new Promise((r) => setTimeout(r, ms))
mkdirSync(join(WORK, 'logs'), { recursive: true })

// --- build --------------------------------------------------------------------------------------------------------
function build() {
  log('building the frontend (dashboard + « Mes statistiques »)…')
  const fe = join(REPO, 'frontend')
  execFileSync('pnpm', ['exec', 'vite', 'build', '--outDir', WEB, '--emptyOutDir'], { cwd: fe, stdio: ['ignore', 'ignore', 'inherit'] })
  execFileSync('pnpm', ['exec', 'vite', 'build', '--mode', 'me', '--outDir', WEB], { cwd: fe, stdio: ['ignore', 'ignore', 'inherit'] })
  log('building the backend with the frontend embedded (in a copy of backend/)…')
  const src = join(WORK, 'backend-src')
  rmSync(src, { recursive: true, force: true })
  cpSync(join(REPO, 'backend'), src, { recursive: true, filter: (p) => !p.includes(`${join('backend', 'data')}`) })
  rmSync(join(src, 'internal', 'assets', 'web'), { recursive: true, force: true })
  cpSync(WEB, join(src, 'internal', 'assets', 'web'), { recursive: true })
  execFileSync('go', ['build', '-ldflags', `-X 'github.com/Jellystics/Jellystics/internal/handler.currentAppVersion=${VERSION}'`, '-o', BIN, './cmd/server'], { cwd: src, stdio: 'inherit', env: { ...process.env, CGO_ENABLED: '0' } })
}

// --- processes ------------------------------------------------------------------------------------------------------
const children = []
function start(name, cmd, argv, env, cwd = ROOT) {
  const out = join(WORK, 'logs', `${name}.log`)
  writeFileSync(out, '')
  const child = spawn(cmd, argv, { cwd, env: { ...process.env, ...env }, stdio: ['ignore', 'pipe', 'pipe'] })
  const append = (d) => { try { writeFileSync(out, d, { flag: 'a' }) } catch { /* ignore */ } }
  child.stdout.on('data', append); child.stderr.on('data', append)
  child.on('exit', (code) => { if (code && !stopping) log(`${name} exited with ${code}, see ${out}`) })
  children.push(child)
  return child
}
let stopping = false
function stopAll() { stopping = true; for (const c of children) c.kill('SIGTERM') }
for (const sig of ['SIGINT', 'SIGTERM']) process.on(sig, () => { stopAll(); process.exit(130) })

async function waitFor(url, what, timeout = 60_000) {
  const t0 = Date.now()
  while (Date.now() - t0 < timeout) {
    try { const r = await fetch(url); if (r.status < 500) return } catch { /* not yet */ }
    await sleep(300)
  }
  throw new Error(`${what} did not start (${url})`)
}

async function resetDb(name) {
  const c = new pg.Client({ ...PG, database: 'postgres' })
  await c.connect()
  await c.query(`DROP DATABASE IF EXISTS ${name} WITH (FORCE)`)
  await c.query(`CREATE DATABASE ${name}`)
  await c.end()
}

function backendEnv(db, port, jf = true) {
  return {
    JWT_SECRET: 'jellystics-screenshots-not-a-secret', PORT: String(port), TZ,
    // DATABASE_URL rather than POSTGRES_*: an empty POSTGRES_PASSWORD breaks the key=value DSN.
    DATABASE_URL: `postgres://${encodeURIComponent(PG.user)}${PG.password ? ':' + encodeURIComponent(PG.password) : ''}@${PG.host}:${PG.port}/${db}?sslmode=disable&TimeZone=UTC`,
    ...(jf ? { JF_HOST: `http://127.0.0.1:${JF_PORT}`, JF_API_KEY: API_KEY } : {}),
    GIN_MODE: 'release',
  }
}

async function api(path, { method = 'GET', body, token } = {}) {
  const r = await fetch(`http://127.0.0.1:${APP_PORT}${path}`, { method, headers: { 'Content-Type': 'application/json', ...(token ? { Authorization: `Bearer ${token}` } : {}) }, body: body ? JSON.stringify(body) : undefined })
  const text = await r.text()
  if (!r.ok) throw new Error(`${method} ${path}: ${r.status} ${text.slice(0, 200)}`)
  try { return JSON.parse(text) } catch { return text }
}

// --- a server that has been running for a year ----------------------------------------------------------------------
async function seedExtras(db, token) {
  // Geolocation cache (the GeoLite lookup is not configured here).
  for (const p of places) await db.query(`INSERT INTO ip_geo_cache (ip, country, city, updated_at) VALUES ($1, $2, $3, now()) ON CONFLICT (ip) DO UPDATE SET country = EXCLUDED.country, city = EXCLUDED.city`, [p.ip, p.country, p.city])

  // API keys (Settings → API keys), created over the year.
  const keyAges = { 'Home Assistant': 212, Grafana: 97, 'Homepage dashboard': 23 }
  for (const name of Object.keys(keyAges)) await api('/api/keys', { method: 'POST', body: { name }, token }).catch((e) => log('api key:', e.message))
  const { rows: [cfg] } = await db.query('SELECT api_keys FROM app_config WHERE "ID" = 1')
  const keys = (cfg.api_keys ?? []).map((k) => ({ ...k, createdAt: keyAges[k.name] ? at(keyAges[k.name], 18.6 + (keyAges[k.name] % 5) / 3) : k.createdAt }))
  await db.query('UPDATE app_config SET api_keys = $1 WHERE "ID" = 1', [JSON.stringify(keys)])

  // Task schedules (Settings → Tasks).
  for (const [taskname, cronExpression, enabled] of [['Full Jellyfin Sync', '0 3 * * *', true], ['Recently Added Sync', '0 * * * *', true], ['Backup', '30 4 * * 1', true], ['Jellyfin Playback Reporting Plugin Sync', '0 2 * * *', false]]) {
    await api('/api/setTaskSettings', { method: 'POST', body: { taskname, cronExpression, enabled }, token }).catch((e) => log('task settings:', e.message))
  }

  // Webhooks (Discord).
  const hooks = [
    { name: 'Movie night', url: 'https://discord.com/api/webhooks/1186034412398874624/demo', trigger_type: 'event', event_type: 'playback_started' },
    { name: 'New in the library', url: 'https://discord.com/api/webhooks/1186034412398874625/demo', trigger_type: 'event', event_type: 'media_recently_added' },
    { name: 'Monthly recap', url: 'https://discord.com/api/webhooks/1186034412398874626/demo', trigger_type: 'scheduled', schedule: '0 10 1 * *' },
    { name: 'Admin alerts', url: 'https://discord.com/api/webhooks/1186034412398874627/demo', trigger_type: 'event', event_type: 'playback_ended' },
  ]
  for (const h of hooks) await api('/webhooks/', { method: 'POST', body: { method: 'POST', enabled: true, headers: {}, payload: {}, ...h }, token }).catch((e) => log('webhook:', e.message))
  await db.query(`UPDATE webhooks SET enabled = false WHERE name = 'Admin alerts'`)
  await db.query(`UPDATE webhooks SET last_triggered = CASE name WHEN 'Movie night' THEN now() - interval '38 minutes' WHEN 'New in the library' THEN now() - interval '2 days 3 hours' WHEN 'Monthly recap' THEN date_trunc('month', now()) + interval '10 hours' ELSE now() - interval '24 days' END`)

  // Task history (Settings → Logs): what a year-old server shows, the real runs of today on top.
  await db.query(`UPDATE jf_logging SET "TimeRun" = $1 WHERE "Name" = 'Create API Key' AND "Log" LIKE '%Home Assistant%'`, [at(keyAges['Home Assistant'], 18.7)])
  await db.query(`UPDATE jf_logging SET "TimeRun" = $1 WHERE "Name" = 'Create API Key' AND "Log" LIKE '%Grafana%'`, [at(keyAges.Grafana, 19.1)])
  await db.query(`UPDATE jf_logging SET "TimeRun" = $1 WHERE "Name" = 'Create API Key' AND "Log" LIKE '%Homepage%'`, [at(keyAges['Homepage dashboard'], 20.2)])
  const runs = []
  const ok = (ms) => `[{"color":"lawngreen","Message":"Task completed in ${ms}ms"}]`
  let seed = 7
  const rnd = () => ((seed = (seed * 16807) % 2147483647) / 2147483647)
  for (let d = 1; d <= 30; d++) {
    const ms = Math.round(4200 + rnd() * 6800)
    if (d === 12) runs.push(['Full Jellyfin Sync', 'Automatic', 30018, at(d, 3), '[{"color":"red","Message":"Task failed after 30018ms: sync users: GET /Users: dial tcp 192.168.1.10:8096: i/o timeout"}]', 'failed'])
    else runs.push(['Full Jellyfin Sync', 'Automatic', ms, at(d, 3), ok(ms), 'success'])
    if (d % 7 === 3) { const b = Math.round(1100 + rnd() * 1300); runs.push(['Backup', 'Automatic', b, at(d, 4.5), ok(b), 'success']) }
  }
  for (let h = 1; h <= 14; h++) { const r = Math.round(260 + rnd() * 700); runs.push(['Recently Added Sync', 'Automatic', r, new Date(Math.floor(NOW.getTime() / 3600_000) * 3600_000 - (h - 1) * 3600_000 + Math.round(rnd() * 900)).toISOString(), ok(r), 'success']) }
  for (const [i, [name, type, dur, time, logText, result]] of runs.entries()) {
    await db.query(`INSERT INTO jf_logging ("Id", "Name", "Type", "ExecutionType", "Duration", "TimeRun", "Log", "Result") VALUES ($1, $2, 'Task', $3, $4, $5, $6, $7)`, [`demo-run-${i}`, name, type, dur, time, logText, result])
  }
  log(`task history: ${runs.length} runs`)
}

/** ISO time `days` days ago at a local hour of the demo zone. */
function at(days, hour) {
  const p = localParts(new Date(NOW.getTime() - days * 86400_000), TZ)
  return localToUtc(p.y, p.m, p.d, hour * 60, TZ).toISOString()
}

async function main() {
  if (!args['no-build'] || !existsSync(BIN)) build()
  log(`time zone ${TZ} (local time ${NOW.toLocaleTimeString('en-GB', { timeZone: TZ })}), now ${NOW.toISOString()}`)

  const cat = buildCatalog(NOW)
  const img = await prepareImages(WORK, cat)
  log(`artwork: ${img.real} real, ${img.placeholder} placeholders${img.placeholder ? ' (run fetch-media.mjs to download the real artwork)' : ''}`)

  await resetDb(DB)
  await resetDb(DB_SETUP)
  const demoEnv = { DEMO_NOW: NOW.toISOString(), DEMO_TZ: TZ, WEB_DIR: WEB, WORK_DIR: WORK, JF_PORT: String(JF_PORT) }
  start('fake-jellyfin', process.execPath, [join(ROOT, 'fake-jellyfin.mjs')], demoEnv)
  await waitFor(`http://127.0.0.1:${JF_PORT}/System/Info/Public`, 'fake Jellyfin')

  const runDir = join(WORK, 'run')
  rmSync(runDir, { recursive: true, force: true }); mkdirSync(runDir, { recursive: true })
  start('backend', BIN, [], backendEnv(DB, APP_PORT), runDir)
  await waitFor(`http://127.0.0.1:${APP_PORT}/auth/isConfigured`, 'Jellystics')
  // A second, unconfigured instance for the first-run setup screenshot.
  const setupDir = join(WORK, 'run-setup')
  rmSync(setupDir, { recursive: true, force: true }); mkdirSync(setupDir, { recursive: true })
  start('backend-setup', BIN, [], backendEnv(DB_SETUP, APP_PORT + 1, false), setupDir)

  const { token } = await api('/auth/jellyfin-login', { method: 'POST', body: { username: 'Alice', password: 'demo', deviceId: 'screenshots-setup', deviceName: 'Screenshots' } })
  log('full sync…')
  await api('/api/runTask/JellyfinSync', { method: 'POST', token })
  const db = new pg.Client({ ...PG, database: DB })
  await db.connect()
  const t0 = Date.now()
  for (;;) {
    const { rows } = await db.query(`SELECT (SELECT count(*) FROM jf_playback_activity)::int AS plays, (SELECT cursor_plays FROM plugin_sync_state) AS cursor, (SELECT me_linked FROM plugin_sync_state) AS linked,
      (SELECT count(*) FROM jf_logging WHERE "Name" = 'Full Jellyfin Sync' AND "Result" <> 'Running')::int AS synced, (SELECT count(*) FROM jf_library_items)::int AS items`)
    const r = rows[0]
    if (r.synced > 0 && r.linked && r.plays > 0 && Number(r.cursor) > 0) {
      const info = await (await fetch(`http://127.0.0.1:${JF_PORT}/Jellystics/Info`)).json()
      if (info.counts.plays <= r.plays) { log(`ingested ${r.plays} plays, ${r.items} library items`); break }
    }
    if (Date.now() - t0 > 240_000) throw new Error(`timeout waiting for the sync: ${JSON.stringify(r)}`)
    await sleep(2000)
  }
  // Backups (Settings → Backups): two real ones, the older one dated last week.
  for (let i = 0; i < 2; i++) { await api('/api/runTask/BackupTask', { method: 'POST', token }); await sleep(4000) }
  const bdir = join(runDir, 'data', 'backups')
  if (existsSync(bdir)) {
    const files = readdirSync(bdir).sort()
    files.slice(0, -1).forEach((f, i) => { const t = new Date(NOW.getTime() - (7 * (files.length - 1 - i)) * 86400_000); utimesSync(join(bdir, f), t, t) })
  }
  await seedExtras(db, token)
  // Statistics views after the plugin ingestion (a full sync refreshes them too).
  await api('/api/runTask/JellyfinSync', { method: 'POST', token })
  await sleep(4000)
  await db.query('CALL ju_update_library_stats_data()')
  // Today's real runs took milliseconds against the fake Jellyfin: give them the durations of a real server.
  const { rows: today } = await db.query(`SELECT "Id", "Name" FROM jf_logging WHERE "Id" NOT LIKE 'demo-%' AND "Name" IN ('Full Jellyfin Sync', 'Backup') AND "Result" = 'success'`)
  for (const [i, r] of today.entries()) {
    const ms = r.Name === 'Backup' ? 1400 + i * 137 : 5200 + i * 611
    await db.query(`UPDATE jf_logging SET "Duration" = $2, "Log" = $3 WHERE "Id" = $1`, [r.Id, ms, `[{"color":"lawngreen","Message":"Task completed in ${ms}ms"}]`])
  }
  await db.end()

  if (args.serve) {
    log(`ready: http://127.0.0.1:${APP_PORT} (log in as Alice, any password), me page: http://127.0.0.1:${JF_PORT}/Jellystics/Me/ — Ctrl-C to stop`)
    return
  }
  const { capture } = await import('./capture.mjs')
  await capture({ app: `http://127.0.0.1:${APP_PORT}`, setup: `http://127.0.0.1:${APP_PORT + 1}`, jf: `http://127.0.0.1:${JF_PORT}`, tz: TZ, only: args.only ? String(args.only).split(',') : null, langs: args.lang ? String(args.lang).split(',') : ['en', 'fr', 'es'], users })
  stopAll()
}

main().catch((e) => { console.error(e); stopAll(); process.exit(1) })
