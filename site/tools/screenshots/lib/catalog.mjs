// Demo catalogue: media.json + users + devices, turned into Jellyfin-shaped items with deterministic ids.
// Shared by the fake Jellyfin server (what it serves) and the history generator (what gets played).
import { createHash } from 'node:crypto'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

export const ROOT = fileURLToPath(new URL('..', import.meta.url))
export const media = JSON.parse(readFileSync(new URL('../media.json', import.meta.url), 'utf8'))

/** Deterministic Jellyfin id (32 lowercase hex) of a demo key. */
export const jid = (key) => createHash('md5').update(`jellystics-demo:${key}`).digest('hex')
export const dashed = (id) => `${id.slice(0, 8)}-${id.slice(8, 12)}-${id.slice(12, 16)}-${id.slice(16, 20)}-${id.slice(20)}`

export const SERVER_ID = jid('server')
export const SERVER_NAME = 'Maison'
export const JF_VERSION = '10.11.5'
export const TICKS = 10_000_000
export const API_KEY = 'd3m0a91k3y5c4b7e8f90a1b2c3d4e5f6'

/**
 * Users of the demo server. `remote`: where they watch from when not at home (ip_geo_cache rows).
 * Profiles drive the history generator (see generate.mjs).
 */
export const users = [
  { key: 'alice', name: 'Alice', admin: true },
  { key: 'marc', name: 'Marc' },
  { key: 'lea', name: 'Léa' },
  { key: 'tom', name: 'Tom' },
  { key: 'sofia', name: 'Sofia' },
  { key: 'hugo', name: 'Hugo' },
  { key: 'ines', name: 'Inès' },
  { key: 'jean', name: 'Jean' },
].map((u) => ({ ...u, id: jid(`user:${u.key}`) }))
export const userByKey = Object.fromEntries(users.map((u) => [u.key, u]))

/** Client capabilities: what plays directly. */
export const clients = {
  webos: { client: 'Jellyfin for webOS', version: '1.2.2', hevc: true, hdr: true, audio: ['aac', 'ac3', 'eac3', 'flac', 'opus', 'mp3', 'truehd'], container: true },
  androidtv: { client: 'Jellyfin Android TV', version: '0.18.11', hevc: true, hdr: true, audio: ['aac', 'ac3', 'eac3', 'dts', 'truehd', 'flac', 'opus', 'mp3'], container: true },
  web: { client: 'Jellyfin Web', version: JF_VERSION, hevc: false, hdr: false, audio: ['aac', 'flac', 'opus', 'mp3'], container: false },
  swiftfin: { client: 'Swiftfin iOS', version: '1.3.0', hevc: true, hdr: true, audio: ['aac', 'ac3', 'eac3', 'flac', 'opus', 'mp3', 'dts'], container: true },
  findroid: { client: 'Findroid', version: '0.15.3', hevc: true, hdr: false, audio: ['aac', 'ac3', 'eac3', 'dts', 'flac', 'opus', 'mp3'], container: true },
  infuse: { client: 'Infuse-Direct', version: '8.2.1', hevc: true, hdr: true, audio: ['aac', 'ac3', 'eac3', 'dts', 'truehd', 'flac', 'opus', 'mp3'], container: true },
  jmp: { client: 'Jellyfin Media Player', version: '1.12.0', hevc: true, hdr: false, audio: ['aac', 'ac3', 'eac3', 'dts', 'truehd', 'flac', 'opus', 'mp3'], container: true },
  kodi: { client: 'Kodi', version: '21.2 (JellyCon 0.9.7)', hevc: true, hdr: false, audio: ['aac', 'ac3', 'eac3', 'dts', 'truehd', 'flac', 'opus', 'mp3'], container: true },
  roku: { client: 'Jellyfin Roku', version: '2.2.5', hevc: false, hdr: false, audio: ['aac', 'ac3', 'mp3', 'flac'], container: false, pgs: false },
  ios: { client: 'Jellyfin iOS', version: '1.6.3', hevc: true, hdr: true, audio: ['aac', 'ac3', 'eac3', 'flac', 'mp3'], container: false },
  finamp: { client: 'Finamp', version: '0.9.14', music: true, audio: ['aac', 'flac', 'mp3', 'opus'] },
  feishin: { client: 'Feishin', version: '0.12.6', music: true, audio: ['aac', 'flac', 'mp3', 'opus'] },
}

/** Devices per user: client, device name, LAN address, phone = can be away from home. */
export const devices = {
  alice: [
    { key: 'tv', client: 'webos', name: 'LG OLED C3', ip: '192.168.1.40' },
    { key: 'laptop', client: 'web', name: 'Firefox', ip: '192.168.1.23' },
    { key: 'phone', client: 'swiftfin', name: 'iPhone 15', ip: '192.168.1.31', phone: true },
  ],
  marc: [
    { key: 'shield', client: 'androidtv', name: 'SHIELD Android TV', ip: '192.168.1.41' },
    { key: 'phone', client: 'findroid', name: 'Pixel 8', ip: '192.168.1.52', phone: true },
  ],
  lea: [
    { key: 'laptop', client: 'web', name: 'Chrome', ip: '198.51.100.23', remote: true },
    { key: 'phone', client: 'findroid', name: 'Galaxy S23', ip: '198.51.100.23', remote: true },
    { key: 'music', client: 'finamp', name: 'Galaxy S23', ip: '198.51.100.23', remote: true },
  ],
  tom: [
    { key: 'tv', client: 'androidtv', name: 'Chromecast with Google TV', ip: '192.168.1.44' },
    { key: 'tablet', client: 'web', name: 'Chrome', ip: '192.168.1.60' },
  ],
  sofia: [
    { key: 'desktop', client: 'feishin', name: 'Windows desktop', ip: '192.168.1.27' },
    { key: 'phone', client: 'finamp', name: 'iPhone 13', ip: '192.168.1.33', phone: true },
    { key: 'pc', client: 'jmp', name: 'Windows desktop', ip: '192.168.1.27' },
  ],
  hugo: [
    { key: 'appletv', client: 'infuse', name: 'Apple TV 4K', ip: '192.168.1.45' },
    { key: 'kodi', client: 'kodi', name: 'Raspberry Pi 5', ip: '192.168.1.46' },
  ],
  ines: [
    { key: 'ipad', client: 'swiftfin', name: 'iPad Air', ip: '192.168.1.62', phone: true },
    { key: 'iphone', client: 'ios', name: 'iPhone 14', ip: '192.168.1.63', phone: true },
  ],
  jean: [
    { key: 'roku', client: 'roku', name: 'Roku Express', ip: '203.0.113.87', remote: true },
  ],
}
for (const [u, list] of Object.entries(devices)) for (const d of list) d.id = jid(`device:${u}:${d.key}`).slice(0, 16)

/** Remote addresses (documentation ranges) and where they geolocate (ip_geo_cache). */
export const places = [
  { ip: '198.51.100.23', country: 'FR', city: 'Lyon' },
  { ip: '203.0.113.87', country: 'FR', city: 'Bordeaux' },
  { ip: '198.51.100.140', country: 'FR', city: 'Paris' },
  { ip: '192.0.2.61', country: 'ES', city: 'Barcelona' },
  { ip: '203.0.113.15', country: 'FR', city: 'Nantes' },
  { ip: '198.51.100.77', country: 'BE', city: 'Brussels' },
]
/** Mobile / travel addresses of phones away from home. */
export const awayIps = { alice: ['198.51.100.140', '198.51.100.77'], marc: ['198.51.100.140', '203.0.113.15'], sofia: ['198.51.100.140'], ines: ['192.0.2.61', '198.51.100.140'] }

const lib = Object.fromEntries(media.libraries.map((l) => [l.key, { ...l, id: jid(`library:${l.key}`) }]))
export const libraries = Object.values(lib)

const hash = (s) => parseInt(createHash('md5').update(s).digest('hex').slice(0, 8), 16)
/** Deterministic pseudo random in [0,1) from a string. */
export const h01 = (s) => hash(s) / 0x100000000
const tag = (key) => jid(`tag:${key}`)
const mmss = (s) => { const [m, x] = s.split(':').map(Number); return m * 60 + x }

/** Video / audio technical profile of a film or episode source file. */
function videoProfile(entry, kind) {
  const r = h01(`video:${entry.key}`)
  if (entry.uhd) return { codec: 'hevc', width: 3840, height: 2160, range: entry.hdr ? 'HDR' : 'SDR', rangeType: entry.hdr ?? 'SDR', bitrate: 28_000_000 + Math.round(r * 18e6), audio: r < 0.5 ? 'eac3' : 'truehd', channels: 6, container: 'mkv' }
  if (kind === 'episode') {
    const sd = ['sherlock-holmes-1954', 'one-step-beyond', 'flash-gordon-1954'].includes(entry.key)
    if (sd) return { codec: 'h264', width: entry.key === 'flash-gordon-1954' ? 640 : 720, height: 480, range: 'SDR', rangeType: 'SDR', bitrate: 1_800_000 + Math.round(r * 9e5), audio: 'aac', channels: 2, container: 'mkv' }
    return { codec: 'h264', width: 1920, height: 1080, range: 'SDR', rangeType: 'SDR', bitrate: 6_000_000 + Math.round(r * 3e6), audio: entry.key === 'beverly-hillbillies' ? 'ac3' : 'aac', channels: 2, container: 'mkv' }
  }
  const width = 1920 // silent films too: pillarboxed 1080p restorations
  if (entry.year >= 1959 && r < 0.6) return { codec: 'hevc', width: 1920, height: 1080, range: 'SDR', rangeType: 'SDR', bitrate: 14_000_000 + Math.round(r * 1e7), audio: r < 0.3 ? 'dts' : 'ac3', channels: 6, container: 'mkv' }
  if (entry.library === 'animation') return { codec: 'h264', width: 1920, height: 1080, range: 'SDR', rangeType: 'SDR', bitrate: 8_000_000 + Math.round(r * 4e6), audio: 'ac3', channels: 6, container: 'mkv' }
  if (r < 0.15) return { codec: 'h264', width: 1280, height: 720, range: 'SDR', rangeType: 'SDR', bitrate: 3_500_000 + Math.round(r * 2e6), audio: 'aac', channels: 2, container: 'mp4' }
  return { codec: r < 0.35 ? 'hevc' : 'h264', width, height: 1080, range: 'SDR', rangeType: 'SDR', bitrate: 9_000_000 + Math.round(r * 9e6), audio: r < 0.5 ? 'flac' : r < 0.75 ? 'ac3' : 'dts', channels: r < 0.5 ? 2 : 6, container: 'mkv' }
}

/** Audio / subtitle tracks: original language first, then dubs; subtitles in fr / en / es. */
function streamsOf(entry, v, kind) {
  const silent = entry.year < 1929
  const lang = silent ? 'zxx' : 'eng'
  const s = [{ Index: 0, Type: 'Video', Codec: v.codec, Width: v.width, Height: v.height, BitRate: Math.round(v.bitrate * 0.9), IsDefault: true, IsExternal: false, VideoRange: v.range, VideoRangeType: v.rangeType, DisplayTitle: `${v.height >= 2160 ? '4K' : v.height >= 1080 ? '1080p' : v.height >= 720 ? '720p' : '480p'} ${v.codec.toUpperCase()} ${v.rangeType}` }]
  const audio = [{ lang, codec: v.audio, ch: v.channels }]
  if (!silent && (kind === 'episode' ? h01(`dub:${entry.key}`) < 0.5 : h01(`dub:${entry.key}`) < 0.55)) audio.push({ lang: 'fre', codec: v.audio === 'truehd' ? 'ac3' : v.audio, ch: v.channels })
  if (!silent && h01(`dub-es:${entry.key}`) < 0.2) audio.push({ lang: 'spa', codec: 'ac3', ch: 6 })
  audio.forEach((a, i) => s.push({ Index: s.length, Type: 'Audio', Codec: a.codec, Language: a.lang, IsDefault: i === 0, IsExternal: false, BitRate: a.codec === 'aac' ? 192000 : a.codec === 'flac' ? 900000 : 640000, DisplayTitle: `${a.lang} ${a.codec.toUpperCase()} ${a.ch === 6 ? '5.1' : 'Stereo'}` }))
  const pgs = v.width >= 1920 && h01(`pgs:${entry.key}`) < 0.35
  for (const l of ['fre', 'eng', 'spa']) if (l !== 'spa' || h01(`subs:${entry.key}`) < 0.6) s.push({ Index: s.length, Type: 'Subtitle', Codec: pgs && l !== 'spa' ? 'PGSSUB' : 'subrip', Language: l, IsDefault: false, IsExternal: false, DisplayTitle: `${l} ${pgs ? 'PGS' : 'SRT'}` })
  return s
}

const iso = (d) => d.toISOString().replace(/\.\d{3}Z$/, '.0000000Z')

/**
 * Builds the catalogue. `now` anchors DateCreated: the server was set up two years ago, a few titles were
 * added in the last weeks (recently added, library events).
 */
export function buildCatalog(now = new Date()) {
  const items = [] // every Jellyfin item, flat
  const day = 86400_000
  // 75 % of the library predates the history (server set up ~2 years ago), the rest arrived during the year,
  // `recentShare` of it in the last six weeks (recently added, library events).
  const added = (key, recentShare = 0.1) => {
    const r = h01(`added:${key}`)
    const ago = r < recentShare ? 2 + (r / recentShare) * 40 : r < recentShare + 0.18 ? 45 + ((r - recentShare) / 0.18) * 340 : 410 + ((r - recentShare - 0.18) / (0.82 - recentShare)) * 330
    return new Date(now.getTime() - Math.round(ago) * day - Math.round(h01(`added-h:${key}`) * 20) * 3600_000)
  }
  const movies = media.movies.map((m) => {
    const id = jid(`movie:${m.key}`)
    const v = videoProfile(m, 'movie')
    const runtime = Math.round(m.runtime * 60 + h01(`rt:${m.key}`) * 50) * TICKS
    const size = Math.round((v.bitrate / 8) * (runtime / TICKS))
    const streams = streamsOf(m, v, 'movie')
    const it = {
      Id: id, Name: m.title, ServerId: SERVER_ID, Type: 'Movie', IsFolder: false, ParentId: lib[m.library].id,
      PremiereDate: `${m.year}-01-01T00:00:00.0000000Z`, ProductionYear: m.year, DateCreated: iso(added(m.key)),
      RunTimeTicks: runtime, CommunityRating: m.rating, OfficialRating: m.year < 1968 ? 'Approved' : 'NR', Genres: m.genres, Overview: m.overview,
      ImageTags: { Primary: tag(m.key) }, BackdropImageTags: [], Path: `/media/${m.library}/${m.title} (${m.year})/${m.title} (${m.year}).${v.container}`,
      MediaSources: [{ Id: id, Path: `/media/${m.library}/${m.title} (${m.year}).${v.container}`, Size: size, Bitrate: v.bitrate, Container: v.container, MediaStreams: streams }],
      MediaStreams: streams,
      _key: m.key, _kind: 'movie', _library: m.library, _never: !!m.neverWatched, _image: { dir: 'posters', key: m.key }, _video: v, _entry: m,
    }
    items.push(it)
    return it
  })

  const series = []
  const seasons = []
  const episodes = []
  for (const s of media.series) {
    const sid = jid(`series:${s.key}`)
    const v = videoProfile(s, 'episode')
    const seriesAdded = added(s.key, 0.05)
    const it = {
      Id: sid, Name: s.title, ServerId: SERVER_ID, Type: 'Series', IsFolder: true, ParentId: lib[s.library].id,
      PremiereDate: `${s.year}-01-01T00:00:00.0000000Z`, ProductionYear: s.year, DateCreated: iso(seriesAdded), Status: 'Ended',
      RunTimeTicks: s.runtime * 60 * TICKS, CommunityRating: s.rating, Genres: s.genres, Overview: s.overview,
      ImageTags: { Primary: tag(s.key) }, BackdropImageTags: [],
      _key: s.key, _kind: 'series', _library: s.library, _image: { dir: 'posters', key: s.key }, _entry: s, _seasons: [],
    }
    items.push(it); series.push(it)
    for (const se of s.seasons) {
      const seId = jid(`season:${s.key}:${se.number}`)
      const season = {
        Id: seId, Name: `Season ${se.number}`, ServerId: SERVER_ID, Type: 'Season', IsFolder: true, ParentId: sid, IndexNumber: se.number,
        SeriesId: sid, SeriesName: s.title, SeriesPrimaryImageTag: tag(s.key), ParentBackdropItemId: sid, ParentBackdropImageTags: [], ParentLogoItemId: sid,
        ImageTags: { Primary: tag(`${s.key}:${se.number}`) }, DateCreated: iso(seriesAdded), ProductionYear: s.year + se.number - 1,
        _key: `${s.key}:${se.number}`, _kind: 'season', _library: s.library, _image: { dir: 'posters', key: s.key }, _series: it, _episodes: [],
      }
      items.push(season); seasons.push(season); it._seasons.push(season)
      se.episodes.forEach((name, i) => {
        const key = `${s.key}:${se.number}:${i + 1}`
        const eid = jid(`episode:${key}`)
        const runtime = Math.round(s.runtime * 60 * (0.92 + h01(`rt:${key}`) * 0.14)) * TICKS
        const streams = streamsOf(s, v, 'episode')
        const year = s.year + se.number - 1
        const premiere = new Date(Date.UTC(year, Math.min(11, Math.floor(i / 3) + 8), 1 + ((i * 7) % 28), 20))
        const ep = {
          Id: eid, Name: name, ServerId: SERVER_ID, Type: 'Episode', IsFolder: false, ParentId: seId,
          SeriesId: sid, SeriesName: s.title, SeasonId: seId, SeasonName: season.Name, IndexNumber: i + 1, ParentIndexNumber: se.number,
          PremiereDate: iso(premiere), ProductionYear: year, DateCreated: iso(new Date(seriesAdded.getTime() + i * 60_000)), RunTimeTicks: runtime,
          CommunityRating: Math.round((s.rating - 0.4 + h01(`rating:${key}`) * 0.9) * 10) / 10, OfficialRating: 'TV-G',
          ParentBackdropItemId: sid, ParentBackdropImageTags: [], ParentLogoItemId: sid, SeriesPrimaryImageTag: tag(s.key),
          ImageTags: { Primary: tag(key) }, Path: `/media/shows/${s.title}/Season ${se.number}/${s.title} - S${String(se.number).padStart(2, '0')}E${String(i + 1).padStart(2, '0')}.${v.container}`,
          MediaSources: [{ Id: eid, Path: `/media/shows/${s.title}/S${se.number}E${i + 1}.${v.container}`, Size: Math.round((v.bitrate / 8) * (runtime / TICKS)), Bitrate: v.bitrate, Container: v.container, MediaStreams: streams }],
          MediaStreams: streams,
          _key: key, _kind: 'episode', _library: s.library, _image: { dir: 'thumbs', key: s.key }, _series: it, _season: season, _video: v,
        }
        items.push(ep); episodes.push(ep); season._episodes.push(ep)
      })
    }
  }

  const artists = media.artists.map((a) => {
    const it = {
      Id: jid(`artist:${a.key}`), Name: a.name, ServerId: SERVER_ID, Type: 'MusicArtist', IsFolder: true, ParentId: lib.music.id,
      Genres: a.genres, Overview: a.overview, ImageTags: { Primary: tag(a.key) }, DateCreated: iso(added(a.key, 0)),
      _key: a.key, _kind: 'artist', _library: 'music', _image: { dir: 'artists', key: a.key }, _albums: [],
    }
    items.push(it)
    return it
  })
  const artistByKey = Object.fromEntries(artists.map((a) => [a._key, a]))
  const albums = []
  const tracks = []
  for (const al of media.albums) {
    const artist = artistByKey[al.artist]
    const aid = jid(`album:${al.key}`)
    const recYear = 1990 + Math.floor(h01(`rec:${al.key}`) * 34)
    const alAdded = added(al.key, 0.08)
    const runtime = al.tracks.reduce((a, t) => a + mmss(t[1]), 0) * TICKS
    const it = {
      Id: aid, Name: al.title, ServerId: SERVER_ID, Type: 'MusicAlbum', IsFolder: true, ParentId: lib.music.id,
      ProductionYear: recYear, PremiereDate: `${recYear}-01-01T00:00:00.0000000Z`, DateCreated: iso(alAdded), RunTimeTicks: runtime, Genres: al.genres,
      AlbumArtist: artist.Name, AlbumArtists: [{ Id: artist.Id, Name: artist.Name }], ArtistItems: [{ Id: artist.Id, Name: artist.Name }],
      ImageTags: { Primary: tag(al.key) },
      _key: al.key, _kind: 'album', _library: 'music', _image: { dir: 'albums', key: al.key }, _artist: artist, _tracks: [],
    }
    items.push(it); albums.push(it); artist._albums.push(it)
    al.tracks.forEach(([name, dur], i) => {
      const key = `${al.key}:${i + 1}`
      const tid = jid(`track:${key}`)
      const secs = mmss(dur)
      const flac = h01(`flac:${al.key}`) < 0.7
      const streams = [{ Index: 0, Type: 'Audio', Codec: flac ? 'flac' : 'mp3', BitRate: flac ? 920_000 : 320_000, IsDefault: true, IsExternal: false, DisplayTitle: flac ? 'FLAC - Stereo' : 'MP3 - Stereo' }]
      const t = {
        Id: tid, Name: name, ServerId: SERVER_ID, Type: 'Audio', IsFolder: false, ParentId: aid,
        Album: al.title, AlbumId: aid, AlbumArtist: artist.Name, AlbumArtists: [{ Id: artist.Id, Name: artist.Name }], ArtistItems: [{ Id: artist.Id, Name: artist.Name }],
        IndexNumber: i + 1, ParentIndexNumber: 1, RunTimeTicks: secs * TICKS, ProductionYear: recYear, DateCreated: iso(alAdded), Genres: al.genres,
        ImageTags: { Primary: tag(al.key) }, Path: `/media/music/${artist.Name}/${al.title}/${String(i + 1).padStart(2, '0')} - ${name}.${flac ? 'flac' : 'mp3'}`,
        MediaSources: [{ Id: tid, Path: `/media/music/${artist.Name}/${al.title}/${i + 1}.${flac ? 'flac' : 'mp3'}`, Size: Math.round(secs * (flac ? 115_000 : 40_000)), Bitrate: flac ? 920_000 : 320_000, Container: flac ? 'flac' : 'mp3', MediaStreams: streams }],
        MediaStreams: streams,
        _key: key, _kind: 'track', _library: 'music', _image: { dir: 'albums', key: al.key }, _album: it, _artist: artist, _flac: flac,
      }
      items.push(t); tracks.push(t); it._tracks.push(t)
    })
  }

  const byId = new Map(items.map((i) => [i.Id, i]))
  return { libraries, items, byId, movies, series, seasons, episodes, artists, albums, tracks, artistByKey }
}

/** Public Jellyfin JSON of an item (internal `_` fields removed). */
export function publicItem(it) {
  const out = {}
  for (const [k, v] of Object.entries(it)) if (!k.startsWith('_')) out[k] = v
  return out
}
