// Wall-clock helpers for an IANA time zone (no dependency).

const fmt = new Map()
function dtf(tz) {
  if (!fmt.has(tz)) {
    fmt.set(tz, new Intl.DateTimeFormat('en-US', {
      timeZone: tz, hourCycle: 'h23', weekday: 'short',
      year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit',
    }))
  }
  return fmt.get(tz)
}
const DOW = { Sun: 0, Mon: 1, Tue: 2, Wed: 3, Thu: 4, Fri: 5, Sat: 6 }

/** Local calendar parts of an instant. dow: 0 = Sunday. */
export function localParts(date, tz) {
  const p = Object.fromEntries(dtf(tz).formatToParts(date).map((x) => [x.type, x.value]))
  return { y: +p.year, m: +p.month - 1, d: +p.day, hour: +p.hour, minute: +p.minute, second: +p.second, dow: DOW[p.weekday] }
}

/** Offset (ms) of tz at an instant: local wall clock - UTC. */
export function offsetMs(date, tz) {
  const p = localParts(date, tz)
  return Date.UTC(p.y, p.m, p.d, p.hour, p.minute, p.second) - Math.floor(date.getTime() / 1000) * 1000
}

/** Instant of a local wall-clock time (minutes since local midnight, may exceed 24 h) on a local date. */
export function localToUtc(y, m, d, minutes, tz) {
  const guess = Date.UTC(y, m, d, 0, 0) + Math.round(minutes * 60_000)
  let t = guess - offsetMs(new Date(guess), tz)
  const o2 = offsetMs(new Date(t), tz)
  t = guess - o2
  return new Date(t)
}

/** Major zones, to pick one where it is evening right now (the Live page looks best around 21:30). */
const ZONES = [
  'Pacific/Honolulu', 'America/Anchorage', 'America/Los_Angeles', 'America/Denver', 'America/Chicago', 'America/New_York',
  'America/Halifax', 'America/Sao_Paulo', 'Atlantic/Azores', 'Europe/London', 'Europe/Paris', 'Europe/Athens', 'Europe/Moscow',
  'Asia/Dubai', 'Asia/Karachi', 'Asia/Kolkata', 'Asia/Dhaka', 'Asia/Bangkok', 'Asia/Shanghai', 'Asia/Tokyo',
  'Australia/Brisbane', 'Australia/Sydney', 'Pacific/Noumea', 'Pacific/Auckland', 'Pacific/Tongatapu',
]
export function eveningZone(now = new Date(), target = 21.5) {
  let best = 'Europe/Paris', bestGap = Infinity
  for (const z of ZONES) {
    const p = localParts(now, z)
    const h = p.hour + p.minute / 60
    const gap = Math.abs(h - target)
    if (gap < bestGap) { best = z; bestGap = gap }
  }
  return best
}
