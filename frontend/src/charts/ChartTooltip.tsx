import { useCallback, useLayoutEffect, useRef, useState, type FocusEvent, type KeyboardEvent, type MouseEvent, type ReactNode } from 'react'
import { createPortal } from 'react-dom'
import styles from './charts.module.css'

export type TipRow = { color?: string | null; label: string; value: string }
type TipState = { x: number; y: number; title?: string; rows: TipRow[] }

const marksOf = (el: Element) => [...(el.closest('svg')?.querySelectorAll<SVGElement>('[data-hit]') ?? [])]

/** Makes `mark` the only Tab stop of its chart. */
function setTabStop(mark: Element) {
  for (const m of marksOf(mark)) m.setAttribute('tabindex', m === mark ? '0' : '-1')
}

const ARROWS: Record<string, [rows: number, cols: number]> = { ArrowUp: [-1, 0], ArrowDown: [1, 0], ArrowLeft: [0, -1], ArrowRight: [0, 1] }

/**
 * Mark reached from `from` with `key`: in a grid (`data-row` / `data-col`) the nearest one in that direction on the
 * same column or row, otherwise the previous / next one. Home and End go to the first and last mark.
 */
function reach(marks: SVGElement[], from: Element, key: string): SVGElement | undefined {
  if (key === 'Home') return marks[0]
  if (key === 'End') return marks[marks.length - 1]
  const [dr, dc] = ARROWS[key]
  const row = from.getAttribute('data-row'), col = from.getAttribute('data-col')
  if (row === null || col === null) return marks[marks.indexOf(from as SVGElement) + dr + dc]
  const [along, across] = dr ? ['data-row', 'data-col'] : ['data-col', 'data-row']
  const origin = Number(from.getAttribute(along)), dir = dr + dc
  const distance = (m: Element) => (Number(m.getAttribute(along)) - origin) * dir
  return marks.filter((m) => m.getAttribute(across) === from.getAttribute(across) && distance(m) > 0).sort((a, b) => distance(a) - distance(b))[0]
}

/**
 * Per-chart tooltip state and keyboard access. Spread `svg` on the chart's <svg> and `hit(...)` on each hit element;
 * render `node` once. The chart is one Tab stop: arrow keys, Home and End move between its hit elements.
 * Pass `activate` to make the element a keyboard-operable button (click, Enter, Space).
 */
export function useChartTooltip() {
  const [tip, setTip] = useState<TipState | null>(null)
  const hide = useCallback(() => setTip(null), [])
  const svgRef = useRef<SVGSVGElement>(null)
  // After every render: one mark must stay reachable with Tab, also when the data changed under the tab stop.
  useLayoutEffect(() => {
    const marks = [...(svgRef.current?.querySelectorAll('[data-hit]') ?? [])]
    if (marks.length && !marks.some((m) => m.getAttribute('tabindex') === '0')) marks[0].setAttribute('tabindex', '0')
  })
  const hit = useCallback((title: string | undefined, rows: TipRow[], onActive?: () => void, activate?: () => void) => ({
    'data-hit': '' as const,
    tabIndex: -1, // the tab stop is moved on the DOM: React leaves an unchanged attribute alone
    role: activate ? ('button' as const) : ('graphics-symbol' as const),
    'aria-label': title ?? rows.map((r) => `${r.label} ${r.value}`).join(', '),
    ...(activate ? { style: { cursor: 'pointer' }, onClick: activate } : {}),
    onKeyDown: (e: KeyboardEvent) => {
      if (activate && (e.key === 'Enter' || e.key === ' ')) { e.preventDefault(); activate(); return }
      if (!(e.key in ARROWS) && e.key !== 'Home' && e.key !== 'End') return
      e.preventDefault()
      reach(marksOf(e.currentTarget), e.currentTarget, e.key)?.focus()
    },
    onMouseMove: (e: MouseEvent) => { setTip({ x: e.clientX, y: e.clientY, title, rows }); onActive?.() },
    onFocus: (e: FocusEvent) => {
      setTabStop(e.currentTarget)
      const r = e.currentTarget.getBoundingClientRect(); setTip({ x: r.right, y: r.top, title, rows }); onActive?.()
    },
    onMouseLeave: hide,
    onBlur: hide,
  }), [hide])
  const node: ReactNode = tip ? createPortal(<Tip {...tip} />, document.body) : null
  // Not role="img": that would hide the focusable marks from assistive technologies.
  const svg = { ref: svgRef, role: 'group' as const }
  return { svg, hit, hide, node, active: tip !== null }
}

function Tip({ x, y, title, rows }: TipState) {
  const ref = useRef<HTMLDivElement>(null)
  // Flip against the viewport using the real rendered size, before paint.
  useLayoutEffect(() => {
    const el = ref.current
    if (!el) return
    const { width: w, height: h } = el.getBoundingClientRect()
    let left = x + 14, top = y + 14
    if (left + w > window.innerWidth - 8) left = Math.max(8, x - w - 14)
    if (top + h > window.innerHeight - 8) top = Math.max(8, y - h - 14)
    el.style.left = `${left}px`
    el.style.top = `${top}px`
  })
  return (
    <div ref={ref} role="tooltip" className={styles.tip} style={{ left: x + 14, top: y + 14 }}>
      {title && <div className={styles.tipH}>{title}</div>}
      {rows.map((r, i) => (
        <div key={i} className={styles.tipR}>
          <span>{r.color && <i style={{ background: r.color }} />}{r.label}</span>
          <b>{r.value}</b>
        </div>
      ))}
    </div>
  )
}
