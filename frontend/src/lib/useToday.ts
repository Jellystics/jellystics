import { useSyncExternalStore } from 'react'
import { todayIn } from './period'

/** Ticks every minute and when the tab becomes visible again. */
function subscribeClock(onTick: () => void) {
  const id = window.setInterval(onTick, 60_000)
  const onVisible = () => { if (document.visibilityState === 'visible') onTick() }
  document.addEventListener('visibilitychange', onVisible)
  return () => { window.clearInterval(id); document.removeEventListener('visibilitychange', onVisible) }
}

/**
 * The date `read` returns, right from the render where its inputs change (no stale first value, which would send
 * requests for the wrong day) and across midnight.
 */
export function useCurrentDate(read: () => string): string {
  return useSyncExternalStore(subscribeClock, read, read)
}

/** Today's date in `tz`, re-evaluated when the day rolls over (and when the tab becomes visible again). */
export function useToday(tz: string): string {
  return useCurrentDate(() => todayIn(tz))
}
