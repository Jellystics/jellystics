export { getDeviceId, getDeviceName } from './device'
const TOKEN = 'jellystics-token', USER = 'jellystics-username'
// Fallback when storage is blocked: the session then lasts until reload.
let memToken: string | null = null, memUser = ''

export function getToken(): string | null { try { return localStorage.getItem(TOKEN) ?? memToken } catch { return memToken } }
export function getUsername(): string { try { return localStorage.getItem(USER) ?? memUser } catch { return memUser } }
export function setSession(token: string, username: string) {
  memToken = token; memUser = username
  try { localStorage.setItem(TOKEN, token); localStorage.setItem(USER, username) } catch { /* storage blocked: kept in memory */ }
}
export function clearSession() {
  memToken = null; memUser = ''
  try { localStorage.removeItem(TOKEN); localStorage.removeItem(USER) } catch { /* ignore */ }
}
export function getUserId(): string {
  const t = getToken(); if (!t) return ''
  try { return JSON.parse(atob(t.split('.')[1].replace(/-/g, '+').replace(/_/g, '/'))).userId ?? '' } catch { return '' }
}
export async function logout() {
  const t = getToken()
  if (t) await fetch('/auth/logout', { method: 'POST', headers: { Authorization: `Bearer ${t}` } }).catch(() => undefined)
  clearSession()
  window.location.assign('/login')
}

let restoring: Promise<boolean> | null = null
/**
 * Checks the session once per page load and renews the server's session cookie. When the token is gone from
 * localStorage (Safari wipes it after 7 days without a visit) the HttpOnly cookie brings it back, so a session
 * lasts until logout or until Jellyfin revokes it. Resolves to whether a token is available.
 */
export function restoreSession(): Promise<boolean> {
  restoring ??= (async () => {
    const t = getToken()
    try {
      const res = await fetch('/auth/session', { headers: t ? { Authorization: `Bearer ${t}` } : {}, credentials: 'same-origin' })
      if (res.ok) {
        const body = await res.json() as { token?: string; userName?: string }
        if (body.token) { setSession(body.token, body.userName ?? getUsername()); return true }
      }
      if (res.status === 401 && res.headers.get('X-Jellystics-Auth') && getToken() === t) { clearSession(); return false }
    } catch { /* offline or server down: keep what we have */ }
    return !!getToken()
  })()
  return restoring
}
/** Test hook. */
export function resetRestoreForTests() { restoring = null }
