import { clearSession, getToken } from './auth'

export class ApiError extends Error {
  constructor(public status: number, public body: unknown) { super(`HTTP ${status}`) }
}
/**
 * True for a 401 from Jellystics itself (marked by the X-Jellystics-Auth header): the session is over. A 401
 * from a reverse proxy or SSO portal in front of Jellystics is not, and must not log the user out.
 */
export function isSessionRejected(res: Response): boolean {
  return res.status === 401 && !!res.headers.get('X-Jellystics-Auth')
}
/**
 * Drop the session and bounce to the login page (once). sentToken is the token the rejected request carried:
 * when another tab has logged in since, the stored token is newer and is kept.
 */
export function handleUnauthorized(sentToken?: string | null) {
  if (sentToken !== undefined && getToken() !== sentToken) return
  clearSession()
  if (window.location.pathname !== '/login') window.location.assign(`/login?next=${encodeURIComponent(window.location.pathname + window.location.search)}`)
}
type Params = Record<string, string | number | boolean | undefined | null>

export async function apiFetch<T>(path: string, opts: { method?: string; params?: Params; body?: unknown; signal?: AbortSignal } = {}): Promise<T> {
  const qs = new URLSearchParams()
  Object.entries(opts.params ?? {}).forEach(([k, v]) => { if (v !== undefined && v !== null && v !== '') qs.set(k, String(v)) })
  const url = qs.toString() ? `${path}?${qs}` : path
  const headers: Record<string, string> = { Accept: 'application/json' }
  const token = getToken(); if (token) headers.Authorization = `Bearer ${token}`
  let body: BodyInit | undefined
  if (opts.body !== undefined) { headers['Content-Type'] = 'application/json'; body = JSON.stringify(opts.body) }
  const res = await fetch(url, { method: opts.method ?? (body ? 'POST' : 'GET'), headers, body, signal: opts.signal })
  const text = await res.text()
  let data: unknown = undefined
  let parsed = true
  try { data = text ? JSON.parse(text) : undefined } catch { data = text; parsed = false }
  if (isSessionRejected(res)) handleUnauthorized(token)
  if (!res.ok || !parsed) throw new ApiError(res.status, data) // a 2xx non-JSON body is a proxy page or misroute, not data
  return data as T
}
