#!/usr/bin/env node
// Downloads the artwork of the demo catalogue from Wikimedia Commons, keeping only files whose licence allows
// publishing them (public domain, CC0, CC BY, CC BY-SA), and writes the attribution of each one.
//
//   node fetch-media.mjs              fetch what is missing
//   node fetch-media.mjs --force      fetch everything again
//   node fetch-media.mjs --only=metropolis,sintel
//   node fetch-media.mjs --dry        show the chosen files, download nothing
//   node fetch-media.mjs --credits    only rewrite CREDITS.md from media/credits.json (offline)
//
// For every entry of media.json: image.file (a reviewed Commons file) or else the image.query search; the
// candidates' licence, author and size are read from the Commons API (extmetadata), the image is scaled by Commons
// (thumb.php) and cropped with image.crop / image.position / image.fit. Output:
//   media/<posters|artists|albums>/<key>.jpg   resized (posters 400×600, covers and portraits 400×400)
//   media/thumbs/<key>.jpg                      series: 16:9 episode thumbnail (480×270) from the same original
//   media/credits.json                          file, author, licence and source of each image
//   CREDITS.md                                  the same, for humans (the website shows these credits)
import { spawnSync } from 'node:child_process'
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import sharp from 'sharp'
import { media, ROOT } from './lib/catalog.mjs'
import { SIZES } from './lib/images.mjs'

// Node's fetch only honours HTTPS_PROXY with NODE_USE_ENV_PROXY=1 (Node >= 22.21): re-run with it behind a proxy.
if ((process.env.HTTPS_PROXY || process.env.https_proxy) && !process.env.NODE_USE_ENV_PROXY) {
  const r = spawnSync(process.execPath, process.argv.slice(1), { stdio: 'inherit', env: { ...process.env, NODE_USE_ENV_PROXY: '1', NODE_NO_WARNINGS: '1' } })
  process.exit(r.status ?? 1)
}

const API = 'https://commons.wikimedia.org/w/api.php'
const UA = 'JellysticsWebsiteScreenshots/1.0 (screenshot tooling; https://github.com/Jellystics/Jellystics)'
const args = Object.fromEntries(process.argv.slice(2).map((a) => { const [k, v] = a.replace(/^--/, '').split('='); return [k, v ?? true] }))
const only = args.only ? new Set(String(args.only).split(',')) : null
const MEDIA = join(ROOT, 'media')
const CREDITS_JSON = join(MEDIA, 'credits.json')
const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

const entries = [
  ...media.movies.map((m) => ({ key: m.key, dir: 'posters', kind: 'movie', title: `${m.title} (${m.year})`, rights: m.rights, image: m.image })),
  ...media.series.map((s) => ({ key: s.key, dir: 'posters', kind: 'series', title: `${s.title} (${s.year})`, rights: s.rights, image: s.image })),
  ...media.artists.map((a) => ({ key: a.key, dir: 'artists', kind: 'artist', title: a.name, rights: 'composer (portrait)', image: a.image })),
  ...media.albums.map((a) => ({ key: a.key, dir: 'albums', kind: 'album', title: a.title, rights: 'public-domain composition', image: a.image })),
]

/** Commons templates sometimes render their text twice ("Unknown authorUnknown author"). */
const undouble = (s) => s.match(/^(.{6,}?)\s*\1$/)?.[1] ?? s

/** Licences we may publish: public domain, CC0, CC BY, CC BY-SA (any version). Never NC / ND / fair use. */
function acceptable(meta) {
  const v = (k) => String(meta?.[k]?.value ?? '').replace(/<[^>]+>/g, '').trim()
  if (/true/i.test(v('NonFree'))) return null
  const short = v('LicenseShortName'), code = v('License').toLowerCase(), url = v('LicenseUrl')
  const all = `${short} ${code}`
  if (/\bnc\b|non-?commercial|\bnd\b|noderiv|fair use/i.test(all)) return null
  let license = null
  if (/^pd|public domain/i.test(short) || /^pd/.test(code)) license = 'Public domain'
  else if (/cc0/i.test(all)) license = 'CC0 1.0'
  else if (/^cc-by-sa-/.test(code) || /cc by-sa/i.test(short)) license = short || code.toUpperCase()
  else if (/^cc-by-/.test(code) || /cc by \d/i.test(short)) license = short || code.toUpperCase()
  if (!license) return null
  // Commons gives no licence URL for public-domain files: point to the Public Domain Mark, which states the same.
  const licenseUrl = url || (license === 'Public domain' ? 'https://creativecommons.org/publicdomain/mark/1.0/' : null)
  return { license, licenseUrl, author: undouble(v('Artist')) || null, credit: v('Credit') || null, date: v('DateTimeOriginal') || null }
}

/** Waits as long as a 429 response asks (Retry-After, in seconds), at most 10 minutes. */
const retryAfter = (r, attempt) => Math.min(600, Number(r.headers.get('retry-after')) || 5 * (attempt + 1)) * 1000 + 1000

async function api(params) {
  const url = `${API}?${new URLSearchParams({ format: 'json', formatversion: '2', origin: '*', ...params })}`
  for (let attempt = 0; ; attempt++) {
    const r = await fetch(url, { headers: { 'User-Agent': UA, 'Api-User-Agent': UA } })
    if (r.status === 429 && attempt < 15) { await sleep(retryAfter(r, attempt)); continue }
    if (!r.ok) throw new Error(`Commons API ${r.status}`)
    return r.json()
  }
}

/** Downloads a file, waiting when Wikimedia rate-limits us. */
async function download(url) {
  for (let attempt = 0; ; attempt++) {
    const r = await fetch(url, { headers: { 'User-Agent': UA }, redirect: 'manual' })
    if (r.status === 429 && attempt < 15) { await sleep(retryAfter(r, attempt)); continue }
    if (r.status >= 300 && r.status < 400) {
      // thumb.php redirects to the canonical thumbnail (thumb.wikimedia.org) when the name is a file redirect: ask
      // thumb.php again with the target name, and follow any other redirect on the allowed hosts.
      const to = new URL(r.headers.get('location'), url)
      const m = to.hostname === 'thumb.wikimedia.org' && to.pathname.match(/\/thumb\/[0-9a-f]\/[0-9a-f]{2}\/([^/]+)\/(\d+)px-/)
      if (m && attempt < 15) { url = `https://commons.wikimedia.org/w/thumb.php?${new URLSearchParams({ f: decodeURIComponent(m[1]), w: m[2] })}`; continue }
      if (/^(commons|upload)\.wikimedia\.org$/.test(to.hostname) && attempt < 15) { url = to.href; continue }
      throw new Error(`download: redirected to ${to.hostname}`)
    }
    if (!r.ok || !/^image\//.test(r.headers.get('content-type') ?? '')) throw new Error(`download ${r.status}`)
    return Buffer.from(await r.arrayBuffer())
  }
}

const II = { action: 'query', prop: 'imageinfo', iiprop: 'url|size|mime|extmetadata', iiextmetadatafilter: 'LicenseShortName|License|LicenseUrl|NonFree|Artist|Credit|DateTimeOriginal' }
const infoCache = new Map()

/** imageinfo of the pinned files (image.file), 40 per request instead of one request per entry. */
async function prefetch(list) {
  const titles = [...new Set(list.filter((e) => e.image.file).map((e) => `File:${e.image.file.replace(/^File:/, '')}`))]
  for (let i = 0; i < titles.length; i += 40) {
    const res = await api({ ...II, titles: titles.slice(i, i + 40).join('|') })
    const norm = new Map((res.query?.normalized ?? []).map((n) => [n.to, n.from]))
    for (const p of res.query?.pages ?? []) { infoCache.set(p.title, p); if (norm.has(p.title)) infoCache.set(norm.get(p.title), p) }
    await sleep(1000)
  }
}

/** Candidate files with their licence, best first. */
async function candidates(e) {
  let titles
  if (e.image.file) titles = [`File:${e.image.file.replace(/^File:/, '')}`]
  else {
    const res = await api({ action: 'query', list: 'search', srnamespace: '6', srsearch: e.image.query, srlimit: '20' })
    titles = (res.query?.search ?? []).map((s) => s.title)
  }
  if (!titles.length) return []
  const pages = titles.every((t) => infoCache.has(t)) ? titles.map((t) => infoCache.get(t)) : (await api({ ...II, iiurlwidth: '900', titles: titles.join('|') })).query?.pages ?? []
  const order = new Map(titles.map((t, i) => [t, i]))
  const out = []
  for (const p of pages) {
    const ii = p.imageinfo?.[0]
    if (!ii || !/^image\/(jpeg|png|tiff|webp)$/.test(ii.mime)) continue
    if (ii.width < 300 || ii.height < 300) continue
    const lic = acceptable(ii.extmetadata)
    if (!lic) continue
    const ratio = ii.height / ii.width
    const [w, h] = SIZES[e.dir]
    const want = h / w
    let score = -(order.get(p.title) ?? 20) // search rank first
    score -= Math.abs(Math.log(ratio / want)) * 6 // shape close to the target (less cropping)
    if (e.dir === 'posters' && /poster|affiche|plakat|lobby card/i.test(p.title)) score += 4
    if (/logo|icon|signature|map|diagram/i.test(p.title)) score -= 10
    if (/\bAI\b|generated|amazon|netflix|prime video|\bdvd\b|blu-?ray|fan ?art|collage/i.test(p.title)) score -= 50 // never an AI picture, a streaming banner or a box
    out.push({ title: p.title, file: p.title.replace(/^File:/, ''), page: ii.descriptionurl, thumb: ii.thumburl || ii.url, url: ii.url, width: ii.width, height: ii.height, score, ...lic })
  }
  return out.sort((a, b) => b.score - a.score)
}

const strip = (s) => (s ?? '').replace(/\s+/g, ' ').trim()

function writeCredits(credits) {
  mkdirSync(MEDIA, { recursive: true })
  const used = new Set(entries.map((e) => `${e.dir}/${e.key}`))
  for (const id of Object.keys(credits)) if (!used.has(id)) delete credits[id] // titles removed from media.json
  writeFileSync(CREDITS_JSON, JSON.stringify(credits, null, 2) + '\n')
  const cell = (s) => strip(s).replace(/\|/g, '\\|')
  const kinds = { movie: 'Film', series: 'Series', artist: 'Composer portrait', album: 'Album cover' }
  const rows = entries.map((e) => {
    const c = credits[`${e.dir}/${e.key}`]
    const img = c ? `[${cell(c.file)}](${c.page})` : '_generated placeholder (not downloaded yet)_'
    const lic = c ? (c.licenseUrl ? `[${cell(c.license)}](${c.licenseUrl})` : cell(c.license)) : ''
    return `| ${cell(e.title)} | ${kinds[e.kind]} | ${cell(e.rights ?? '')} | ${img} | ${c ? cell(c.author) || 'unknown' : ''} | ${lic} |`
  })
  const md = [
    '# Credits of the demo artwork',
    '',
    'The screenshots of the Jellystics website show a demo server whose catalogue only holds works that can be',
    'published: public-domain films, series and recordings, public-domain paintings as album covers, and the',
    'Creative Commons open movies of the Blender Foundation (© Blender Foundation, studio.blender.org, CC BY).',
    'Titles, years and runtimes are real; users and their viewing history are made up.',
    '',
    'Every image comes from Wikimedia Commons. Its licence and author are read from the Commons file page by',
    '`fetch-media.mjs`, which writes this file (do not edit it by hand: run `node fetch-media.mjs` again).',
    '',
    `${Object.keys(credits).length} of ${entries.length} images downloaded.`,
    '',
    '| Work | Used as | Rights of the work | Image (Wikimedia Commons) | Author | Image licence |',
    '| --- | --- | --- | --- | --- | --- |',
    ...rows,
    '',
  ].join('\n')
  writeFileSync(join(ROOT, 'CREDITS.md'), md)
}

/**
 * A scaled copy rendered by Commons (thumb.php on commons.wikimedia.org), just large enough for the crop: much
 * lighter than the original (posters of the open movies are 25 MB PNGs), and upload.wikimedia.org rate-limits
 * shared addresses hard. The original is the fallback.
 */
function thumbUrl(best, e) {
  const [w, h] = SIZES[e.dir]
  const [cw, ch] = e.image.crop ? [e.image.crop[2], e.image.crop[3]] : [1, 1]
  const ratio = (best.width * cw) / (best.height * ch) / (w / h) // > 1: the source is wider than the target
  const width = Math.min(best.width - 1, Math.max(960, Math.ceil((1.5 * w * Math.max(1, ratio)) / cw)))
  return `https://commons.wikimedia.org/w/thumb.php?${new URLSearchParams({ f: best.file, w: String(width) })}`
}

/**
 * Crops and resizes to the target size. image.crop = [left, top, width, height] (fractions of the original) keeps
 * only that part first; image.position (sharp gravity: top, north, centre, attention…) chooses the cover crop;
 * image.fit = 'contain' keeps the whole picture (a landscape title card) on a blurred copy of itself.
 */
async function resizeTo(buf, w, h, e) {
  let img = sharp(buf, { limitInputPixels: false }).rotate()
  if (e.image.crop) {
    const { width, height } = await sharp(buf, { limitInputPixels: false }).rotate().toBuffer({ resolveWithObject: true }).then((r) => r.info)
    const [l, t, cw, ch] = e.image.crop
    img = sharp(await img.extract({ left: Math.round(l * width), top: Math.round(t * height), width: Math.round(cw * width), height: Math.round(ch * height) }).toBuffer())
  }
  if (e.image.fit === 'contain') {
    // A landscape title card on a portrait poster: the whole card, on a dark blurred copy of itself.
    const src = await img.toBuffer()
    const back = await sharp(src).resize(w, h, { fit: 'cover' }).blur(24).modulate({ brightness: 0.45 }).toBuffer()
    const front = await sharp(src).resize(w, h, { fit: 'inside' }).toBuffer({ resolveWithObject: true })
    return sharp(back).composite([{ input: front.data, left: Math.round((w - front.info.width) / 2), top: Math.round((h - front.info.height) * 0.42) }])
  }
  const position = e.image.position ?? (e.dir === 'artists' ? 'north' : 'attention')
  return img.resize(w, h, { fit: 'cover', position })
}

async function main() {
  if (args.credits) { writeCredits(existsSync(CREDITS_JSON) ? JSON.parse(readFileSync(CREDITS_JSON, 'utf8')) : {}); return }
  try {
    await api({ action: 'query', meta: 'siteinfo' })
  } catch (e) {
    console.error(`Wikimedia Commons is not reachable (${e.cause?.message ?? e.message}). Allow commons.wikimedia.org and upload.wikimedia.org, then run again. The screenshots use generated placeholders meanwhile.`)
    process.exit(2)
  }
  const credits = existsSync(CREDITS_JSON) ? JSON.parse(readFileSync(CREDITS_JSON, 'utf8')) : {}
  let ok = 0, missing = []
  await prefetch(entries.filter((e) => (!only || only.has(e.key)) && (args.force || args.dry || !existsSync(join(MEDIA, e.dir, `${e.key}.jpg`)) || !credits[`${e.dir}/${e.key}`])))
  for (const e of entries) {
    if (only && !only.has(e.key)) continue
    const out = join(MEDIA, e.dir, `${e.key}.jpg`)
    const id = `${e.dir}/${e.key}`
    if (!args.force && existsSync(out) && credits[id]) { ok++; continue }
    let list
    try { list = await candidates(e) } catch (err) { console.warn(`${e.key}: ${err.message}`); missing.push(e.key); continue }
    const best = list[0]
    if (!best) { console.warn(`${e.key}: no usable file for "${e.image.file ?? e.image.query}"`); missing.push(e.key); continue }
    console.log(`${e.key}: ${best.file} — ${best.license}${best.author ? `, ${strip(best.author).slice(0, 60)}` : ''}`)
    if (args.dry) continue
    // Originals are kept in .work/commons (not committed), so that changing a crop does not download them again.
    const cached = join(ROOT, '.work', 'commons', best.file.replace(/[/\\]/g, '_'))
    const fromCache = existsSync(cached)
    let buf = fromCache ? readFileSync(cached) : null
    if (!buf) {
      try { buf = await download(thumbUrl(best, e)) } catch {
        try { buf = await download(best.url) } catch (err) { console.warn(`${e.key}: ${err.message}`); missing.push(e.key); continue }
      }
      mkdirSync(join(ROOT, '.work', 'commons'), { recursive: true })
      writeFileSync(cached, buf)
    }
    const [w, h] = SIZES[e.dir]
    mkdirSync(join(MEDIA, e.dir), { recursive: true })
    await resizeTo(buf, w, h, e).then((img) => img.jpeg({ quality: 84, mozjpeg: true }).toFile(out))
    if (e.kind === 'series') {
      // Episode thumbnails: a 16:9 crop of the original (image.thumb: crop / position), better than one of the poster.
      const [tw, th] = SIZES.thumbs
      mkdirSync(join(MEDIA, 'thumbs'), { recursive: true })
      await resizeTo(buf, tw, th, { ...e, image: { position: 'attention', ...e.image.thumb } }).then((img) => img.jpeg({ quality: 84, mozjpeg: true }).toFile(join(MEDIA, 'thumbs', `${e.key}.jpg`)))
    }
    credits[id] = { key: e.key, kind: e.kind, title: e.title, file: best.file, page: best.page, author: strip(best.author), license: best.license, licenseUrl: best.licenseUrl, credit: strip(best.credit), rights: e.rights ?? null }
    writeCredits(credits) // after every image, so that an interrupted run keeps what it downloaded
    ok++
    if (!fromCache) await sleep(1000)
  }
  if (!args.dry) writeCredits(credits)
  console.log(`${ok} image(s) ready${missing.length ? `, missing: ${missing.join(', ')}` : ''}`)
  if (missing.length) process.exitCode = 1
}

main()
