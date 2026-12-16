import { formatWhen } from './entity'

it('formats times in the server wall clock, whatever the browser time zone', () => {
  // 21:10 in Paris is 15:10 in New York: the server's own clock is shown, like on /history.
  expect(formatWhen('2026-11-20T21:10:00+01:00', 'fr', new Date(2026, 5, 1))).toMatch(/^20 nov\.? · 21:10$/)
  expect(formatWhen('2025-01-02T00:05:00+01:00', 'fr', new Date(2026, 5, 1))).toMatch(/2 janv\.? 2025 · 00:05/)
})
