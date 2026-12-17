// Deterministic, realistic viewing history of the demo server, in the shape of the Jellystics plugin API
// (GET /Jellystics/Plays, LibraryEvents, UserDataEvents, Logins): the real backend ingests it through its plugin
// sync, exactly as on a real server. Also the live sessions (GET /Sessions) and the geolocation cache rows.
//
// Realism: per-user rhythms (evenings, weekends, kids after school, music while working), seasons (more in
// winter, less in summer, holidays, trips), series binges with resume points, abandoned films, rewatches,
// pauses, intro skips, music skips, a mix of clients with direct play / remux / transcode decided from the
// client capabilities and the source file (codec, HDR, audio, PGS subtitles, remote bitrate limit).
import { awayIps, clients, devices, dashed, h01, jid, JF_VERSION, places, SERVER_ID, TICKS, userByKey, users } from './catalog.mjs'
import { localParts, localToUtc } from './time.mjs'

const MIN = 60_000, HOUR = 3_600_000, DAY = 86_400_000

function mulberry32(seed) {
  return () => {
    seed |= 0; seed = (seed + 0x6d2b79f5) | 0
    let t = Math.imul(seed ^ (seed >>> 15), 1 | seed)
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296
  }
}

/**
 * Viewing profiles. Hours are local; slots are [from, to, weight] (to may pass midnight: 25 = 1 am).
 * activity = chance of at least one session that day (weekday / weekend), mix = what a session is.
 */
const profiles = {
  alice: {
    activity: { wd: 0.72, we: 0.85 }, extra: 0.4,
    slots: { wd: [[20.4, 21.6, 6], [21.6, 23, 2.5], [12.4, 13.4, 0.6]], we: [[10, 12, 1], [15, 18, 2], [20.3, 22.5, 5]] },
    mix: { series: 0.48, movie: 0.44, music: 0.08 },
    series: ['sherlock-holmes-1954', 'one-step-beyond', 'felix-the-cat', 'flash-gordon-1954'],
    genres: { Drama: 1.3, Mystery: 1.7, 'Science Fiction': 1.4, Comedy: 1.2, Romance: 1.1, Thriller: 1.3, Horror: 0.6, Animation: 0.8, Fantasy: 1.1 },
    artists: { debussy: 3, satie: 2, chopin: 2, bach: 1, holst: 1 },
    binge: [2, 2, 3, 3, 3, 4, 5], abandon: 0.07, split: 0.1, skipIntro: 0.6, audio: 'original', subs: 'fre',
    device: { video: [['tv', 8], ['laptop', 2], ['phone', 1]], late: [['phone', 3], ['tv', 2]], music: [['laptop', 3], ['phone', 1]] },
    away: 0.03, trips: [{ month: 7, day: 3, days: 10, ip: '198.51.100.77', activity: 0.35 }],
  },
  marc: {
    activity: { wd: 0.74, we: 0.78 }, extra: 0.3,
    slots: { wd: [[21.3, 23, 6], [23, 24.6, 2], [7.6, 8.4, 0.8], [18.2, 19, 0.6]], we: [[14, 17, 1.5], [21, 24.5, 5]] },
    mix: { series: 0.78, movie: 0.22, music: 0 },
    series: ['flash-gordon-1954', 'beverly-hillbillies', 'one-step-beyond', 'sherlock-holmes-1954', 'felix-the-cat'],
    genres: { 'Science Fiction': 1.8, Action: 1.6, Adventure: 1.5, Horror: 1.2, Comedy: 1, Thriller: 1.2, Drama: 0.6, Romance: 0.4 },
    binge: [2, 3, 3, 4, 4, 5, 6], abandon: 0.1, split: 0.05, skipIntro: 0.85, audio: 'original', subs: 'fre',
    device: { video: [['shield', 9], ['phone', 1]], late: [['shield', 4], ['phone', 2]], commute: [['phone', 1]] },
    away: 0.4, trips: [{ month: 3, day: 18, days: 6, ip: '203.0.113.15', activity: 0.5 }],
  },
  lea: {
    activity: { wd: 0.66, we: 0.74 }, extra: 0.45,
    slots: { wd: [[22, 24.8, 5], [24.8, 26, 1.5], [13, 14, 0.6], [17.5, 19, 0.8]], we: [[15, 18, 2], [21.5, 25, 4]] },
    mix: { series: 0.36, movie: 0.34, music: 0.3 },
    series: ['beverly-hillbillies', 'one-step-beyond', 'popeye'],
    genres: { Comedy: 1.6, Romance: 1.8, Horror: 1.4, Drama: 1, Mystery: 1.2, Animation: 1.1, 'Science Fiction': 0.8 },
    artists: { satie: 3, chopin: 2, joplin: 2, debussy: 2, mozart: 1 },
    binge: [1, 2, 2, 3, 3, 4], abandon: 0.13, split: 0.12, skipIntro: 0.5, audio: 'original', subs: 'fre',
    device: { video: [['laptop', 6], ['phone', 2]], late: [['phone', 3], ['laptop', 2]], music: [['music', 1]] },
    summerBoost: true,
  },
  tom: {
    activity: { wd: 0.56, we: 0.85, wed: 0.9 }, extra: 0.35,
    slots: { wd: [[16.8, 18.8, 5], [7.4, 7.9, 0.6]], wed: [[13.8, 17, 5]], we: [[8, 11, 4], [15, 18, 3]] },
    mix: { kids: 1 },
    series: ['felix-the-cat', 'popeye'],
    genres: { Animation: 2, Family: 1.8, Comedy: 1.4, Adventure: 1.2, Fantasy: 1.2, Action: 1.3 },
    favourites: ['big-buck-bunny', 'sprite-fright', 'gertie', 'daily-dweebs', 'caminandes-3', 'gullivers-travels'],
    binge: [2, 3, 3, 4, 5], abandon: 0.16, split: 0.05, skipIntro: 0.3, audio: 'fre', subs: null,
    device: { video: [['tv', 7], ['tablet', 2]] },
    holidayBoost: true,
  },
  sofia: {
    activity: { wd: 0.84, we: 0.5 }, extra: 0.7,
    slots: { wd: [[9.2, 12.2, 5], [13.8, 17.6, 5], [20.8, 22.4, 1.2]], we: [[10.5, 12.5, 2], [16, 19, 1.5], [20.5, 22.5, 2]] },
    mix: { music: 0.82, movie: 0.18 }, weekendMix: { music: 0.45, movie: 0.55 },
    genres: { Romance: 1.8, Drama: 1.6, Comedy: 1.4, History: 1.2, Mystery: 1, Horror: 0.3 },
    artists: { vivaldi: 3, mozart: 3, bach: 2, beethoven: 2, tchaikovsky: 2, chopin: 1, debussy: 1, holst: 1 },
    abandon: 0.1, split: 0.1, audio: 'original', subs: 'spa',
    device: { music: [['desktop', 6], ['phone', 2]], video: [['pc', 1]], commute: [['phone', 1]] },
    away: 0.25,
  },
  hugo: {
    activity: { wd: 0.55, we: 0.78 }, extra: 0.3,
    slots: { wd: [[20.8, 22.2, 5], [22.2, 23.5, 2]], we: [[14, 17, 2.5], [20.5, 22.5, 4]] },
    mix: { movie: 0.86, series: 0.08, music: 0.06 },
    series: ['one-step-beyond', 'sherlock-holmes-1954'],
    genres: { Drama: 1.6, Crime: 1.8, Thriller: 1.5, Comedy: 1.4, Horror: 1.3, History: 1.4, 'Science Fiction': 1.4, Documentary: 1.2, Mystery: 1.5, Romance: 1, Animation: 0.9 },
    favourites: ['metropolis', 'sunrise', 'the-general', 'nosferatu'],
    artists: { holst: 2, beethoven: 2, bach: 1 },
    binge: [1, 2], abandon: 0.04, split: 0.12, skipIntro: 0.2, audio: 'original', subs: 'fre',
    device: { video: [['appletv', 7], ['kodi', 2]], late: [['kodi', 3]], music: [['kodi', 1]] },
    trips: [{ month: 7, day: 10, days: 16, ip: null, activity: 0 }],
  },
  ines: {
    activity: { wd: 0.5, we: 0.66 }, extra: 0.2, since: 205,
    slots: { wd: [[21.5, 23.8, 5], [23.8, 25, 1.5]], we: [[16, 19, 1.5], [21, 24.5, 4]] },
    mix: { movie: 0.68, series: 0.32 },
    series: ['one-step-beyond', 'flash-gordon-1954'],
    genres: { Horror: 2.6, Thriller: 1.6, Mystery: 1.5, 'Science Fiction': 1.1, Comedy: 0.7, Drama: 0.6, Romance: 0.5 },
    binge: [1, 2, 3], abandon: 0.24, split: 0.08, skipIntro: 0.7, audio: 'original', subs: 'fre',
    device: { video: [['ipad', 5], ['iphone', 2]], late: [['iphone', 3], ['ipad', 2]] },
    away: 0.12, trips: [{ month: 9, day: 24, days: 5, ip: '192.0.2.61', activity: 0.7 }],
  },
  jean: {
    activity: { wd: 0.66, we: 0.5 }, extra: 0.3, since: 128,
    slots: { wd: [[14.2, 16.8, 5], [18.4, 19.6, 1], [20.8, 22, 1.5]], we: [[14.5, 17, 3], [20.8, 22, 1]] },
    mix: { series: 0.6, movie: 0.4 },
    series: ['beverly-hillbillies', 'sherlock-holmes-1954'],
    genres: { Comedy: 1.8, Romance: 1.2, Adventure: 1.4, Action: 1.2, Drama: 1, Crime: 1, Horror: 0.2, 'Science Fiction': 0.5 },
    favourites: ['his-girl-friday', 'the-general', 'charade'],
    binge: [1, 2, 2, 3], abandon: 0.06, split: 0.15, skipIntro: 0.05, audio: 'fre', subs: 'fre',
    device: { video: [['roku', 1]] },
  },
}

/** Today's sessions: [hours before now, kind]. Users with a live session stop before it starts. */
const TODAY = {
  sofia: [[11.6, 'music'], [7.1, 'music']],
  jean: [[6.4, 'series'], [2.6, 'series']],
  lea: [[6.0, 'music']],
  tom: [[4.3, 'kids']],
  alice: [[2.9, 'movie']],
  hugo: [[2.6, 'movie']],
  marc: [[1.9, 'series']],
  ines: [[3.6, 'series']],
}

const SEASON = [1.16, 1.1, 1.0, 0.96, 0.9, 0.84, 0.76, 0.74, 0.95, 1.02, 1.12, 1.18]
const REMOTE_LIMIT = { lea: 10_000_000, jean: 4_000_000 }
const AWAY_LIMIT = 8_000_000

const pick = (rng, list) => list[Math.floor(rng() * list.length)]
function weighted(rng, pairs) {
  const total = pairs.reduce((a, p) => a + p[1], 0)
  let r = rng() * total
  for (const p of pairs) { if ((r -= p[1]) <= 0) return p[0] }
  return pairs[pairs.length - 1][0]
}
const between = (rng, a, b) => a + rng() * (b - a)
const iso = (ms) => new Date(ms).toISOString()

/**
 * @param cat   buildCatalog() result
 * @param opts  { now: Date, tz: string, days: number }
 */
export function generate(cat, { now = new Date(), tz = 'Europe/Paris', days = 400 } = {}) {
  const rng = mulberry32(20261217)
  const nowMs = now.getTime()
  const startMs = nowMs - days * DAY
  const plays = [], logins = [], userData = []
  let version = 0
  const lib = Object.fromEntries(cat.libraries.map((l) => [l.key, l]))
  const addedAt = (it) => Date.parse(it.DateCreated)
  const available = (it, t) => addedAt(it) < t

  // Live sessions (now): these users are busy since a while, keep their history clear of that window.
  const live = liveSessions(cat, nowMs)
  const busyFrom = Object.fromEntries(live.map((s) => [s._user, nowMs - s._elapsedMs - 4 * MIN]))

  // Per-user state
  const state = Object.fromEntries(users.map((u) => [u.key, {
    seriesProgress: {}, // series key -> { season index, episode index, resumeSec }
    currentSeries: null,
    pendingMovie: null, // { item, resumeSec } split sitting
    watched: new Map(), // item id -> count
    lastLoginAt: {}, // device key -> ms
    busyUntil: 0,
  }]))

  const genreScore = (p, it) => {
    const g = it.Genres || []
    if (!g.length) return 1
    return g.reduce((a, x) => a * (p.genres?.[x] ?? 0.8), 1) ** (1 / Math.sqrt(g.length))
  }

  function chooseDevice(uKey, p, kind, hour, weekend, trip) {
    const list = devices[uKey]
    let pairs
    if (kind === 'music') pairs = p.device.music ?? [[list[0].key, 1]]
    else if (hour >= 23 && p.device.late) pairs = p.device.late
    else if (!weekend && p.device.commute && ((hour >= 7 && hour < 9) || (hour >= 17.9 && hour < 19.2))) pairs = p.device.commute
    else pairs = p.device.video ?? [[list[0].key, 1]]
    if (trip) {
      const phones = pairs.filter(([k]) => list.find((d) => d.key === k)?.phone)
      if (phones.length) pairs = phones
      else pairs = list.filter((d) => d.phone).map((d) => [d.key, 1])
      if (!pairs.length) return null
    }
    const dk = weighted(rng, pairs)
    const dev = list.find((d) => d.key === dk)
    if (!dev) throw new Error(`no device ${dk} for ${uKey}: ${JSON.stringify(pairs)}`)
    let ip = dev.ip, remote = !!dev.remote
    if (trip?.ip) { ip = trip.ip; remote = true } else if (dev.phone && !dev.remote && rng() < (p.away ?? 0) * ((hour >= 7 && hour < 9) || (hour >= 17.9 && hour < 19.2) ? 3 : 1)) {
      ip = pick(rng, awayIps[uKey] ?? ['198.51.100.140']); remote = true
    }
    return { dev, ip, remote }
  }

  /** Stream selection + play method, from the client capabilities and the source file. */
  function delivery(uKey, p, it, where) {
    const c = clients[where.dev.client]
    const streams = it.MediaStreams
    if (it.Type === 'Audio') {
      const src = streams[0]
      const transcode = where.remote && (src.Codec === 'flac') && c.client === 'Finamp'
      return {
        playMethod: transcode ? 'Transcode' : 'DirectPlay', audioStreamIndex: 0, audioCodec: src.Codec, audioCodecFrom: src.Codec, audioCodecTo: transcode ? 'aac' : null,
        isAudioDirect: transcode ? false : null, isVideoDirect: null, bitrate: transcode ? 256_000 : src.BitRate, transcodeReasons: transcode ? ['ContainerBitrateExceedsLimit'] : null,
      }
    }
    const v = it._video
    const audios = streams.filter((s) => s.Type === 'Audio')
    const subsList = streams.filter((s) => s.Type === 'Subtitle')
    let audio = audios[0]
    if (p.audio === 'fre') audio = audios.find((a) => a.Language === 'fre') ?? audios[0]
    else if (p.audio === 'original' && audios[0].Language === 'zxx') audio = audios[0]
    const needSubs = p.subs && (audio.Language === 'zxx' || audio.Language !== p.subs.slice(0, 3)) && !(p.subs === 'fre' && audio.Language === 'fre')
    let sub = needSubs ? subsList.find((s) => s.Language === p.subs) ?? null : null
    if (sub && rng() < 0.12) sub = null // watched without subtitles that time
    const reasons = []
    let videoDirect = true, audioDirect = true
    if (v.codec === 'hevc' && !c.hevc) { reasons.push('VideoCodecNotSupported'); videoDirect = false }
    if (v.rangeType !== 'SDR' && !c.hdr) { reasons.push('VideoRangeTypeNotSupported'); videoDirect = false }
    const limit = where.remote ? REMOTE_LIMIT[uKey] ?? AWAY_LIMIT : Infinity
    if (v.bitrate > limit) { reasons.push('ContainerBitrateExceedsLimit'); videoDirect = false }
    if (!c.audio.includes(audio.Codec)) { reasons.push('AudioCodecNotSupported'); audioDirect = false }
    if (sub && sub.Codec === 'PGSSUB' && ['web', 'roku', 'ios'].includes(where.dev.client)) { reasons.push('SubtitleCodecNotSupported'); videoDirect = false }
    let playMethod = 'DirectPlay'
    if (!videoDirect || !audioDirect) playMethod = 'Transcode'
    else if (!c.container && v.container === 'mkv') { playMethod = 'DirectStream'; reasons.push('ContainerNotSupported') }
    const out = { playMethod, audioStreamIndex: audio.Index, audioLanguage: audio.Language, audioCodec: audio.Codec, audioCodecFrom: audio.Codec, videoCodecFrom: v.codec, sourceWidth: v.width, sourceHeight: v.height, videoRange: v.range, videoRangeType: v.rangeType }
    out.subtitleStreamIndex = sub ? sub.Index : -1
    out.subtitleLanguage = sub ? sub.Language : null
    if (playMethod === 'DirectPlay') return { ...out, bitrate: v.bitrate, transcodeReasons: null }
    if (playMethod === 'DirectStream') return { ...out, isVideoDirect: true, isAudioDirect: true, videoCodecTo: v.codec, audioCodecTo: audio.Codec, bitrate: v.bitrate, transcodeReasons: reasons }
    out.isVideoDirect = videoDirect
    out.isAudioDirect = audioDirect
    out.videoCodecTo = videoDirect ? v.codec : 'h264'
    out.audioCodecTo = audioDirect ? audio.Codec : 'aac'
    if (!videoDirect) {
      const w = limit <= 4_000_000 ? 1280 : Math.min(1920, v.width)
      out.width = w
      out.height = Math.round((w * v.height) / v.width / 2) * 2
      out.bitrate = limit <= 4_000_000 ? 3_600_000 : limit < Infinity ? Math.min(v.bitrate, 7_800_000) : Math.min(v.bitrate, w >= 1920 ? 12_000_000 : 6_000_000)
      out.framerate = 23.976
      out.hwAccel = 'qsv'
    } else {
      out.bitrate = v.bitrate
    }
    out.transcodeReasons = reasons
    return out
  }

  function login(uKey, where, at) {
    const st = state[uKey]
    const last = st.lastLoginAt[where.dev.key] ?? 0
    if (at - last < 9 * DAY * (0.6 + rng())) return
    st.lastLoginAt[where.dev.key] = at
    const u = userByKey[uKey]
    const c = clients[where.dev.client]
    const fail = rng() < (uKey === 'jean' ? 0.25 : 0.03)
    const base = { UserName: u.name, DeviceId: where.dev.id, DeviceName: where.dev.name, Client: c.client, ApplicationVersion: c.version, RemoteEndPoint: where.ip }
    if (fail) logins.push({ id: dashed(jid(`login:${logins.length}`)), at: iso(at - 3 * MIN), userId: null, ...lower(base), success: false })
    logins.push({ id: dashed(jid(`login:${logins.length}`)), at: iso(at - 2 * MIN), userId: dashed(u.id), ...lower(base), success: true })
  }
  const lower = (o) => ({ userName: o.UserName, deviceId: o.DeviceId, deviceName: o.DeviceName, client: o.Client, applicationVersion: o.ApplicationVersion, remoteEndPoint: o.RemoteEndPoint })

  /**
   * Records one play. kind-specific behaviour: target end position, pauses, skips. Returns its end time (ms).
   * outcome: 'full' | 'abandon' | 'split' | 'skip' | 'partial' | 'asleep'
   */
  function record(uKey, it, at, where, { fromSec = 0, outcome = 'full' } = {}) {
    const p = profiles[uKey]
    const u = userByKey[uKey]
    const R = it.RunTimeTicks / TICKS
    let endSec
    if (it.Type === 'Audio') {
      endSec = outcome === 'skip' ? between(rng, 3, 26) : outcome === 'early' ? between(rng, 31, 75) : outcome === 'partial' ? between(rng, 32, R * 0.75) : R
    } else if (outcome === 'abandon') endSec = fromSec + Math.max(60, (R - fromSec) * between(rng, 0.03, 0.35) ** 1.3)
    else if (outcome === 'split') endSec = fromSec + (R - fromSec) * between(rng, 0.3, 0.7)
    else if (outcome === 'asleep') endSec = fromSec + (R - fromSec) * between(rng, 0.35, 0.85)
    else if (outcome === 'skip') endSec = fromSec + between(rng, 2, 25)
    else if (outcome === 'sample') endSec = fromSec + between(rng, 90, 600)
    else endSec = it.Type === 'Episode' ? R * between(rng, 0.94, 0.995) : R * between(rng, 0.955, 1)
    endSec = Math.min(R, endSec)
    let skipped = 0, seeks = 0
    if (it.Type === 'Episode' && fromSec === 0 && outcome !== 'skip' && rng() < (p.skipIntro ?? 0)) { skipped = between(rng, 42, 85); seeks = 1 }
    if (it.Type === 'Movie' && outcome === 'full' && rng() < 0.18) { skipped = between(rng, 20, 240); seeks = 1 + Math.floor(rng() * 3) }
    if (it.Type !== 'Audio' && rng() < 0.12) seeks += 1 // small rewind
    const watched = Math.max(1, endSec - fromSec - skipped)
    let pauses = 0, pausedMs = 0
    if (it.Type !== 'Audio' && outcome !== 'skip') {
      const expect = watched / 60 / (it.Type === 'Movie' ? 38 : 70)
      pauses = Math.floor(expect + rng() * (watched < 1200 ? 0.6 : 1.2))
      for (let i = 0; i < pauses; i++) pausedMs += between(rng, 10, 300) * 1000 * (rng() < 0.08 ? 4 : 1)
      pausedMs = Math.min(pausedMs, watched * 1000 * 0.3)
    } else if (it.Type === 'Audio' && rng() < 0.03) { pauses = 1; pausedMs = between(rng, 20, 300) * 1000 }
    const ended = at + watched * 1000 + pausedMs
    const d = delivery(uKey, p, it, where)
    const c = clients[where.dev.client]
    const completed = endSec >= R * 0.9
    const play = {
      id: dashed(jid(`play:${plays.length}`)),
      playSessionId: jid(`ps:${plays.length}`),
      userId: dashed(u.id), userName: u.name,
      itemId: dashed(it.Id), itemName: it.Name, itemType: it.Type,
      seriesId: it.SeriesId ? dashed(it.SeriesId) : null, seriesName: it.SeriesName ?? null, seasonId: it.SeasonId ? dashed(it.SeasonId) : null,
      albumId: it.AlbumId ? dashed(it.AlbumId) : null, albumName: it.Album ?? null,
      parentIndexNumber: it.ParentIndexNumber ?? null, indexNumber: it.IndexNumber ?? null,
      mediaSourceId: it.Id, libraryId: dashed(lib[it._library].id),
      startedAt: iso(at), endedAt: iso(ended), lastEventAt: iso(ended),
      watchedMs: Math.round(watched * 1000), pausedMs: Math.round(pausedMs), pauseCount: pauses, seekCount: seeks, skippedMs: Math.round(skipped * 1000),
      positionStartTicks: Math.round(fromSec * TICKS), positionEndTicks: Math.round(endSec * TICKS), runTimeTicks: it.RunTimeTicks,
      playedToCompletion: completed,
      deviceId: where.dev.id, deviceName: where.dev.name, client: c.client, applicationVersion: c.version,
      remoteEndPoint: where.ip, isRemote: where.remote,
      playMethod: d.playMethod,
      audioStreamIndex: d.audioStreamIndex ?? null, audioLanguage: d.audioLanguage ?? null, audioCodec: d.audioCodec ?? null,
      subtitleStreamIndex: d.subtitleStreamIndex ?? null, subtitleLanguage: d.subtitleLanguage ?? null, streamChanges: null,
      videoCodecFrom: d.videoCodecFrom ?? null, videoCodecTo: d.videoCodecTo ?? null, audioCodecFrom: d.audioCodecFrom ?? null, audioCodecTo: d.audioCodecTo ?? null,
      width: d.width ?? null, height: d.height ?? null, bitrate: d.bitrate ?? null, framerate: d.framerate ?? null, hwAccel: d.hwAccel ?? null,
      transcodeReasons: d.transcodeReasons ? JSON.stringify(d.transcodeReasons) : null,
      videoRange: d.videoRange ?? null, isVideoDirect: d.isVideoDirect ?? null, isAudioDirect: d.isAudioDirect ?? null,
      sourceWidth: d.sourceWidth ?? null, sourceHeight: d.sourceHeight ?? null, videoRangeType: d.videoRangeType ?? null,
      state: 'closed', source: 'plugin', version: 0,
    }
    plays.push(play)
    const st = state[uKey]
    if (watched >= 30) st.watched.set(it.Id, (st.watched.get(it.Id) ?? 0) + 1)
    if (completed && it.Type !== 'Audio') userData.push({ id: dashed(jid(`ud:${userData.length}`)), at: iso(ended), userId: dashed(u.id), itemId: dashed(it.Id), kind: 'played', reason: 'PlaybackFinished' })
    return ended
  }

  // --- sessions ---------------------------------------------------------------------------------------------
  function moviePool(uKey, p, t, kidsOnly) {
    const st = state[uKey]
    return cat.movies.filter((m) => available(m, t) && !m._never && (!kidsOnly || m._library === 'animation')).map((m) => {
      let w = genreScore(p, m) * (m.CommunityRating / 7) ** 2
      const age = (t - addedAt(m)) / DAY
      if (age < 21) w *= 3.5
      const seen = st.watched.get(m.Id) ?? 0
      if (p.favourites?.includes(m._key)) w *= seen ? 1.4 : 3
      else if (seen) w *= kidsOnly ? 0.6 : 0.12
      if (m._library === 'animation' && !kidsOnly) w *= 0.5
      return [m, w]
    })
  }

  function nextEpisode(uKey, p, seriesKey, t) {
    const st = state[uKey]
    const s = cat.series.find((x) => x._key === seriesKey)
    const prog = st.seriesProgress[seriesKey] ?? { si: 0, ei: 0, resume: 0 }
    st.seriesProgress[seriesKey] = prog
    if (prog.si >= s._seasons.length) return null
    const ep = s._seasons[prog.si]._episodes[prog.ei]
    return ep && available(ep, t) ? { s, ep, prog } : null
  }
  function advance(prog, s) {
    prog.resume = 0
    prog.ei++
    if (prog.ei >= s._seasons[prog.si]._episodes.length) { prog.si++; prog.ei = 0 }
  }

  function seriesSession(uKey, p, at, where, endBy) {
    const st = state[uKey]
    let key = st.currentSeries
    const finished = (k) => { const pr = st.seriesProgress[k]; const s = cat.series.find((x) => x._key === k); return pr && pr.si >= s._seasons.length }
    const ready = (k) => !finished(k) && nextEpisode(uKey, p, k, at)
    if (!key || !ready(key) || rng() < 0.12) {
      let options = p.series.filter(ready)
      if (!options.length) {
        // everything seen: start one again from the beginning (rewatch)
        const again = p.series.filter((k) => finished(k))
        if (!again.length) return movieSession(uKey, p, at, where, endBy)
        key = pick(rng, again)
        st.seriesProgress[key] = { si: 0, ei: 0, resume: 0 }
        options = [key]
      }
      key = weighted(rng, options.map((k) => [k, p.series.length - p.series.indexOf(k)]))
      st.currentSeries = key
    }
    let t = at
    const n = pick(rng, p.binge ?? [1, 2])
    for (let i = 0; i < n; i++) {
      const nx = nextEpisode(uKey, p, key, t)
      if (!nx) break
      const { s, ep, prog } = nx
      const R = ep.RunTimeTicks / TICKS
      if (t + (R - prog.resume) * 1000 > endBy) break
      const last = i === n - 1
      let outcome = 'full'
      if (rng() < 0.03) outcome = 'skip' // opened the wrong episode
      else if (last && n >= 2 && rng() < 0.3) outcome = 'asleep'
      else if (rng() < 0.09) outcome = 'abandon'
      const from = outcome === 'skip' ? 0 : prog.resume
      const end = record(uKey, ep, t, where, { fromSec: from, outcome })
      if (outcome === 'skip') { t = end + between(rng, 5, 20) * 1000; i--; if (rng() < 0.5) break; continue }
      if (outcome === 'asleep' || outcome === 'abandon') prog.resume = plays[plays.length - 1].positionEndTicks / TICKS
      else advance(prog, s)
      t = end + between(rng, 8, 90) * 1000
    }
    return t
  }

  function movieSession(uKey, p, at, where, endBy, kidsOnly = false) {
    const st = state[uKey]
    let movie, from = 0, outcome = 'full'
    if (st.pendingMovie && rng() < 0.85) {
      movie = st.pendingMovie.item; from = st.pendingMovie.resume; st.pendingMovie = null
    } else {
      const pool = moviePool(uKey, p, at, kidsOnly)
      if (!pool.length) return at
      movie = weighted(rng, pool)
      const R = movie.RunTimeTicks / TICKS
      const ab = 1.5 * (p.abandon ?? 0.08) * (movie.CommunityRating < 5 ? 3.5 : movie.CommunityRating < 6.5 ? 1.6 : 1)
      const r = rng()
      if (r < 0.04) outcome = 'skip'
      else if (r < 0.1) outcome = 'sample' // a few minutes to see what it is
      else if (r < 0.1 + ab) outcome = 'abandon'
      else if (R > 50 * 60 && r < 0.1 + ab + (p.split ?? 0.08)) outcome = 'split'
    }
    const R = movie.RunTimeTicks / TICKS
    if (at + (R - from) * 1000 > endBy && outcome === 'full') outcome = 'split'
    const end = record(uKey, movie, at, where, { fromSec: from, outcome })
    if (outcome === 'split') st.pendingMovie = { item: movie, resume: plays[plays.length - 1].positionEndTicks / TICKS }
    if (outcome === 'skip') return movieSession(uKey, p, end + between(rng, 10, 40) * 1000, where, endBy, kidsOnly)
    // double feature, or a few episodes after the film
    if (!kidsOnly && outcome === 'full' && rng() < 0.22) {
      const next = end + between(rng, 4, 25) * MIN
      return p.series && rng() < 0.5 ? seriesSession(uKey, p, next, where, endBy) : movieSession(uKey, p, next, where, endBy)
    }
    return end + between(rng, 30, 300) * 1000
  }

  function kidsSession(uKey, p, at, where, endBy, weekend) {
    let t = at
    const target = at + between(rng, 25, weekend ? 110 : 70) * MIN
    while (t < target && t < endBy) {
      const r = rng()
      if (r < 0.42) t = seriesSessionKids(uKey, p, t, where, endBy)
      else t = movieSession(uKey, p, t, where, endBy, true)
    }
    return t
  }
  function seriesSessionKids(uKey, p, at, where, endBy) {
    const key = pick(rng, p.series)
    const s = cat.series.find((x) => x._key === key)
    let t = at
    const n = pick(rng, p.binge)
    for (let i = 0; i < n; i++) {
      const eps = s._seasons.flatMap((x) => x._episodes).filter((e) => available(e, t))
      const ep = rng() < 0.6 ? pick(rng, eps.slice(0, 9)) : pick(rng, eps)
      if (!ep || t + ep.RunTimeTicks / 1e4 > endBy) break
      t = record(uKey, ep, t, where, { outcome: rng() < 0.08 ? 'skip' : rng() < 0.06 ? 'abandon' : 'full' }) + between(rng, 5, 40) * 1000
    }
    return t
  }

  function musicSession(uKey, p, at, where, endBy, minutes) {
    let t = at
    const end = Math.min(endBy, at + minutes * MIN)
    const artistKey = weighted(rng, Object.entries(p.artists ?? { bach: 1 }))
    const artist = cat.artistByKey[artistKey]
    let queue
    const albums = artist._albums.filter((a) => available(a, t))
    if (!albums.length) return t
    if (rng() < 0.6) queue = [...pick(rng, albums)._tracks]
    else queue = albums.flatMap((a) => a._tracks).sort(() => rng() - 0.5)
    // a long session moves on to other artists
    const others = Object.keys(p.artists ?? {}).filter((k) => k !== artistKey)
    while (t < end) {
      if (!queue.length) {
        if (!others.length) break
        const a = cat.artistByKey[pick(rng, others)]
        const al = a._albums.filter((x) => available(x, t))
        if (!al.length) break
        queue = [...pick(rng, al)._tracks]
      }
      const tr = queue.shift()
      const r = rng()
      const outcome = r < 0.12 ? 'skip' : r < 0.24 ? 'early' : r < 0.3 ? 'partial' : 'full'
      t = record(uKey, tr, t, where, { outcome }) + between(rng, 0.2, 2.5) * 1000
    }
    return t
  }

  // --- day loop ---------------------------------------------------------------------------------------------
  const lpNow = localParts(now, tz)
  const nowHour = lpNow.hour + lpNow.minute / 60
  const first = localParts(new Date(startMs), tz)
  for (let di = 0; ; di++) {
    const dayStart = localToUtc(first.y, first.m, first.d + di, 0, tz)
    if (dayStart.getTime() > nowMs) break
    const lp = localParts(new Date(dayStart.getTime() + 12 * HOUR), tz)
    const weekend = lp.dow === 0 || lp.dow === 6
    const wed = lp.dow === 3
    const xmas = (lp.m === 11 && lp.d >= 20) || (lp.m === 0 && lp.d <= 3)
    const schoolHoliday = xmas || lp.m === 6 || (lp.m === 7) || (lp.m === 1 && lp.d >= 10 && lp.d <= 24) || (lp.m === 3 && lp.d >= 12 && lp.d <= 27) || (lp.m === 9 && lp.d >= 20) || (lp.m === 10 && lp.d <= 2)
    const dayNoise = 0.75 + rng() * 0.5
    for (const u of users) {
      const p = profiles[u.key]
      if (p.since && dayStart.getTime() < nowMs - p.since * DAY) continue
      const trip = (p.trips ?? []).find((tr) => {
        const s = Date.UTC(lp.y, tr.month - 1, tr.day), e = s + tr.days * DAY
        const cur = Date.UTC(lp.y, lp.m, lp.d)
        return cur >= s && cur < e
      })
      let pAct = (wed && p.activity.wed) || (weekend ? p.activity.we : p.activity.wd)
      let season = SEASON[lp.m]
      if (p.summerBoost && (lp.m === 6 || lp.m === 7)) season = 1.15
      if (p.holidayBoost && schoolHoliday) pAct = Math.max(pAct, p.activity.we)
      if (xmas) season *= 1.12
      pAct = Math.min(0.97, pAct * season * dayNoise * (0.85 + rng() * 0.3))
      if (trip) pAct *= trip.activity
      const st = state[u.key]
      const isToday = dayStart.getTime() + DAY > nowMs
      // This evening is scripted so that the Live page and the top of the history show a typical evening.
      let plan
      if (isToday && TODAY[u.key]) plan = TODAY[u.key].map(([ago, kind]) => [nowHour - ago, kind]).filter(([h]) => h > 0)
      else {
        if (rng() > pAct) continue
        const sessions = 1 + (rng() < (p.extra ?? 0.1) * season ? 1 : 0)
        const slots = (wed && p.slots.wed) || (weekend || (p.holidayBoost && schoolHoliday) ? p.slots.we : p.slots.wd)
        plan = []
        for (let k = 0; k < sessions; k++) {
          const [a, b] = weighted(rng, slots.map((x) => [x, x[2]]))
          plan.push([between(rng, a, b), null])
        }
      }
      for (const [hour, fixedKind] of plan) {
        const at = localToUtc(lp.y, lp.m, lp.d, hour * 60, tz).getTime()
        if (at < st.busyUntil + 20 * MIN || at < startMs) continue
        const endBy = Math.min(nowMs - 3 * MIN, busyFrom[u.key] ?? Infinity)
        if (at > endBy - 5 * MIN) continue
        const mix = weekend && p.weekendMix ? p.weekendMix : p.mix
        let kind = fixedKind ?? weighted(rng, Object.entries(mix))
        const h = hour % 24
        if (kind === 'music' && !p.artists) kind = 'movie'
        const where = chooseDevice(u.key, p, kind, h, weekend, trip?.ip !== undefined ? trip : null)
        if (!where) continue
        login(u.key, where, at)
        let end
        if (kind === 'series') end = seriesSession(u.key, p, at, where, endBy)
        else if (kind === 'movie') end = movieSession(u.key, p, at, where, endBy)
        else if (kind === 'kids') end = kidsSession(u.key, p, at, where, endBy, weekend || schoolHoliday)
        else end = musicSession(u.key, p, at, where, endBy, between(rng, 25, u.key === 'sofia' && !weekend ? 200 : 90))
        st.busyUntil = end
      }
    }
  }

  // --- favourites, manual played marks ------------------------------------------------------------------------
  for (const u of users) {
    const p = profiles[u.key]
    const st = state[u.key]
    const top = [...st.watched.entries()].sort((a, b) => b[1] - a[1]).slice(0, 4)
    for (const [itemId] of top) {
      const it = cat.byId.get(itemId)
      const lastPlay = plays.findLast((x) => x.itemId === dashed(itemId) && x.userName === u.name)
      if (it && lastPlay && rng() < 0.7) userData.push({ id: dashed(jid(`ud:${userData.length}`)), at: lastPlay.endedAt, userId: dashed(u.id), itemId: dashed(itemId), kind: 'favorite', reason: 'UpdateUserRating' })
    }
    if (p.mix.series) {
      // marked as played by hand (watched elsewhere): the first episodes of a series
      const s = cat.series.find((x) => x._key === p.series?.[p.series.length - 1])
      if (s && rng() < 0.6) for (const ep of s._seasons[0]._episodes.slice(0, 2)) userData.push({ id: dashed(jid(`ud:${userData.length}`)), at: iso(nowMs - between(rng, 20, 200) * DAY), userId: dashed(u.id), itemId: dashed(ep.Id), kind: 'played', reason: 'TogglePlayed' })
    }
  }

  // --- library events: first-run snapshot at plugin install, then live additions ----------------------------
  const installAt = startMs - 2 * DAY
  const libraryEvents = []
  const evItem = (it, kind, at) => ({
    id: dashed(jid(`le:${libraryEvents.length}`)), kind, at: iso(at), itemId: dashed(it.Id), itemType: it.Type, itemName: it.Name,
    seriesId: it.SeriesId ? dashed(it.SeriesId) : null, albumId: it.AlbumId ? dashed(it.AlbumId) : null, libraryId: dashed(lib[it._library].id),
    runTimeTicks: it.RunTimeTicks ?? null, sizeBytes: it.MediaSources?.[0]?.Size ?? null, dateCreated: it.DateCreated,
  })
  for (const it of cat.items) {
    if (!['Movie', 'Episode', 'Audio', 'Series', 'MusicAlbum'].includes(it.Type)) continue
    const a = addedAt(it)
    if (a < installAt) libraryEvents.push(evItem(it, 'present', installAt))
    else libraryEvents.push(evItem(it, 'added', a + 40_000))
  }
  for (const [i, name] of ['Reefer Madness', 'The Terror'].entries()) {
    const at = nowMs - (40 + i * 75) * DAY
    libraryEvents.push({ id: dashed(jid(`le:${libraryEvents.length}`)), kind: 'removed', at: iso(at), itemId: dashed(jid(`removed:${name}`)), itemType: 'Movie', itemName: name, seriesId: null, albumId: null, libraryId: dashed(lib.movies.id), runTimeTicks: 66 * 60 * TICKS, sizeBytes: 2_400_000_000, dateCreated: iso(at - 300 * DAY) })
  }

  // Version = cursor order: everything sorted by time, numbered.
  const stamp = (rows, key) => rows.sort((a, b) => Date.parse(a[key]) - Date.parse(b[key])).forEach((r) => { r.version = ++version })
  stamp(plays, 'startedAt')
  stamp(libraryEvents, 'at')
  stamp(userData, 'at')
  stamp(logins, 'at')

  return { plays, libraryEvents, userData, logins, sessions: live, places, installAt: iso(installAt) }
}

// --- live sessions (GET /Sessions) -----------------------------------------------------------------------------
function liveSessions(cat, nowMs) {
  const find = (list, key) => list.find((x) => x._key === key)
  const ep = (series, s, e) => find(cat.episodes, `${series}:${s}:${e}`)
  const defs = [
    { user: 'marc', dev: 'shield', item: ep('flash-gordon-1954', 1, 12), posMin: 17.4, method: 'DirectPlay' },
    { user: 'lea', dev: 'laptop', item: find(cat.movies, 'metropolis'), posMin: 41.2, method: 'Transcode', ti: { VideoCodec: 'h264', AudioCodec: 'aac', IsVideoDirect: false, IsAudioDirect: false, Bitrate: 7_800_000, Width: 1440, Height: 1080, TranscodeReasons: ['ContainerBitrateExceedsLimit', 'AudioCodecNotSupported'], HardwareAccelerationType: 'qsv', Container: 'ts' }, audio: 1, sub: 2 },
    { user: 'hugo', dev: 'appletv', item: find(cat.movies, 'tears-of-steel'), posMin: 6.1, method: 'DirectPlay' },
    { user: 'sofia', dev: 'desktop', item: find(cat.tracks, 'debussy-bergamasque:3'), posMin: 2.3, method: 'DirectPlay' },
    { user: 'ines', dev: 'ipad', item: find(cat.movies, 'night-of-the-living-dead'), posMin: 58.6, method: 'Transcode', paused: true, ti: { VideoCodec: 'hevc', AudioCodec: 'aac', IsVideoDirect: true, IsAudioDirect: false, Bitrate: 16_500_000, Width: 1920, Height: 1080, TranscodeReasons: ['AudioCodecNotSupported'], HardwareAccelerationType: 'qsv', Container: 'mp4' } },
  ]
  return defs.filter((d) => d.item).map((d, i) => {
    const u = userByKey[d.user]
    const dev = devices[d.user].find((x) => x.key === d.dev)
    const c = clients[dev.client]
    const it = d.item
    const pos = Math.round(d.posMin * 60 * TICKS)
    const nowIso = new Date(nowMs).toISOString()
    const audioIdx = d.audio ?? it.MediaStreams.findIndex((s) => s.Type === 'Audio')
    return {
      Id: jid(`session:${i}`), UserId: u.id, UserName: u.name, Client: c.client, DeviceName: dev.name, DeviceId: dev.id, ApplicationVersion: c.version,
      RemoteEndPoint: dev.ip, ServerId: SERVER_ID, IsActive: true, SupportsMediaControl: true, PlayableMediaTypes: ['Audio', 'Video'],
      LastActivityDate: nowIso, LastPlaybackCheckIn: nowIso, LastPausedDate: d.paused ? new Date(nowMs - 95_000).toISOString() : null,
      NowPlayingItem: {
        Id: it.Id, Name: it.Name, Type: it.Type, ServerId: SERVER_ID, RunTimeTicks: it.RunTimeTicks, ProductionYear: it.ProductionYear,
        SeriesName: it.SeriesName ?? null, SeriesId: it.SeriesId ?? null, SeasonId: it.SeasonId ?? null, IndexNumber: it.IndexNumber ?? null, ParentIndexNumber: it.ParentIndexNumber ?? null,
        Album: it.Album ?? null, AlbumId: it.AlbumId ?? null, AlbumArtist: it.AlbumArtist ?? null,
        Container: it.MediaSources[0].Container, MediaStreams: it.MediaStreams, MediaSources: [{ Id: it.Id, Bitrate: it.MediaSources[0].Bitrate, Container: it.MediaSources[0].Container, Size: it.MediaSources[0].Size }],
        ImageTags: it.ImageTags,
      },
      PlayState: { PositionTicks: pos, IsPaused: !!d.paused, PlayMethod: d.method, AudioStreamIndex: audioIdx, SubtitleStreamIndex: d.sub ?? -1, CanSeek: true, IsMuted: false, VolumeLevel: 100, RepeatMode: 'RepeatNone' },
      TranscodingInfo: d.ti ?? null,
      PlaylistItemId: `playlistItem${i}`,
      _user: d.user, _elapsedMs: d.posMin * MIN * 1.08,
    }
  })
}

export { profiles, JF_VERSION }
