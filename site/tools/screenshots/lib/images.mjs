// Artwork served by the fake Jellyfin: the real images downloaded by fetch-media.mjs (media/<dir>/<key>.jpg),
// else a generated placeholder (typographic poster). Also derived images: episode thumbnails (16:9 crop of the
// series poster) and library covers (a collage of the library's posters).
import { existsSync, mkdirSync } from 'node:fs'
import { join } from 'node:path'
import sharp from 'sharp'
import { h01, ROOT } from './catalog.mjs'

export const MEDIA_DIR = join(ROOT, 'media')
export const SIZES = { posters: [400, 600], artists: [400, 400], albums: [400, 400], thumbs: [480, 270], libraries: [640, 360] }

const esc = (s) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')

/** Splits a title into lines of at most `max` characters. */
function lines(title, max) {
  const out = []
  let cur = ''
  for (const w of title.split(/\s+/)) {
    if ((cur + ' ' + w).trim().length > max && cur) { out.push(cur); cur = w } else cur = (cur + ' ' + w).trim()
  }
  if (cur) out.push(cur)
  return out
}

/** Typographic placeholder: used only while the real artwork cannot be downloaded. */
export function placeholderSvg(dir, key, title, sub) {
  const [w, h] = SIZES[dir]
  const hue = Math.round(h01(`hue:${key}`) * 360)
  const hue2 = (hue + 40) % 360
  const square = dir !== 'posters'
  const max = square ? 16 : 13
  const ls = lines(title, max).slice(0, 4)
  const fs = square ? 38 : 46
  const y0 = h * (square ? 0.5 : 0.56) - ((ls.length - 1) * fs * 1.1) / 2
  const text = ls.map((l, i) => `<text x="${w / 2}" y="${y0 + i * fs * 1.12}" font-family="DejaVu Serif, serif" font-size="${fs}" font-weight="700" fill="#f4efe6" text-anchor="middle">${esc(l)}</text>`).join('')
  return `<svg xmlns="http://www.w3.org/2000/svg" width="${w}" height="${h}">
  <defs>
    <linearGradient id="g" x1="0" y1="0" x2="0.4" y2="1"><stop offset="0" stop-color="hsl(${hue},45%,30%)"/><stop offset="1" stop-color="hsl(${hue2},55%,9%)"/></linearGradient>
    <radialGradient id="r" cx="0.3" cy="0.2" r="0.9"><stop offset="0" stop-color="#fff" stop-opacity="0.18"/><stop offset="1" stop-color="#fff" stop-opacity="0"/></radialGradient>
  </defs>
  <rect width="100%" height="100%" fill="url(#g)"/><rect width="100%" height="100%" fill="url(#r)"/>
  <rect x="14" y="14" width="${w - 28}" height="${h - 28}" fill="none" stroke="#f4efe6" stroke-opacity="0.25" stroke-width="2"/>
  ${text}
  ${sub ? `<text x="${w / 2}" y="${h - 46}" font-family="DejaVu Sans, sans-serif" font-size="22" letter-spacing="4" fill="#f4efe6" fill-opacity="0.7" text-anchor="middle">${esc(sub)}</text>` : ''}
</svg>`
}

/** Path of the image to serve for (dir, key): real artwork when present, else the generated one. */
export function imagePath(workDir, dir, key) {
  const real = join(MEDIA_DIR, dir, `${key}.jpg`)
  if (existsSync(real)) return real
  return join(workDir, 'images', dir, `${key}.jpg`)
}

/**
 * Writes every derived / placeholder image into <workDir>/images. Returns counts { real, placeholder }.
 * entries: [{ dir, key, title, sub }]
 */
export async function prepareImages(workDir, cat) {
  const out = join(workDir, 'images')
  for (const d of Object.keys(SIZES)) mkdirSync(join(out, d), { recursive: true })
  const stats = { real: 0, placeholder: 0 }
  const want = []
  for (const m of cat.movies) want.push({ dir: 'posters', key: m._key, title: m.Name, sub: String(m.ProductionYear) })
  for (const s of cat.series) want.push({ dir: 'posters', key: s._key, title: s.Name, sub: String(s.ProductionYear) })
  for (const a of cat.artists) want.push({ dir: 'artists', key: a._key, title: a.Name })
  for (const a of cat.albums) want.push({ dir: 'albums', key: a._key, title: a.Name, sub: a.AlbumArtist.split(' ').pop().toUpperCase() })
  for (const w of want) {
    const real = join(MEDIA_DIR, w.dir, `${w.key}.jpg`)
    if (existsSync(real)) { stats.real++; continue }
    stats.placeholder++
    await sharp(Buffer.from(placeholderSvg(w.dir, w.key, w.title, w.sub))).jpeg({ quality: 88 }).toFile(join(out, w.dir, `${w.key}.jpg`))
  }
  // Episode thumbnails: the 16:9 crop of the original made by fetch-media.mjs (media/thumbs), else of the poster.
  for (const s of cat.series) {
    const [w, h] = SIZES.thumbs
    const real = join(MEDIA_DIR, 'thumbs', `${s._key}.jpg`)
    const src = existsSync(real) ? real : imagePath(workDir, 'posters', s._key)
    await sharp(src).resize(w, h, { fit: 'cover', position: 'attention' }).jpeg({ quality: 85 }).toFile(join(out, 'thumbs', `${s._key}.jpg`))
  }
  // Library covers: four posters side by side, darkened.
  for (const lib of cat.libraries) {
    const [W, H] = SIZES.libraries
    let tiles
    if (lib.type === 'music') tiles = cat.albums.slice(0, 4).map((a) => imagePath(workDir, 'albums', a._key))
    else if (lib.type === 'tvshows') tiles = cat.series.slice(0, 4).map((s) => imagePath(workDir, 'posters', s._key))
    else tiles = cat.movies.filter((m) => m._library === lib.key).slice(0, 4).map((m) => imagePath(workDir, 'posters', m._key))
    const tw = Math.ceil(W / tiles.length)
    const composites = await Promise.all(tiles.map(async (t, i) => ({ input: await sharp(t).resize(tw, H, { fit: 'cover' }).toBuffer(), left: i * tw, top: 0 })))
    await sharp({ create: { width: tw * tiles.length, height: H, channels: 3, background: '#111' } }).composite(composites).resize(W, H, { fit: 'cover' }).modulate({ brightness: 0.8 }).jpeg({ quality: 85 }).toFile(join(out, 'libraries', `${lib.key}.jpg`))
  }
  return stats
}
