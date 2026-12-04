import { apiFetch } from './api'

/** Running as the installed app (home screen), not in a browser tab. */
export function isStandalone(): boolean {
  if (typeof window === 'undefined') return false
  const nav = navigator as Navigator & { standalone?: boolean }
  return nav.standalone === true || window.matchMedia?.('(display-mode: standalone)').matches === true
}

export function pushSupported(): boolean {
  return typeof window !== 'undefined' && 'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window
}

/** Registers the service worker (no-op where unsupported). */
export function registerServiceWorker() {
  if (typeof window === 'undefined' || !('serviceWorker' in navigator)) return
  window.addEventListener('load', () => { navigator.serviceWorker.register('/sw.js').catch(() => {}) })
}

function urlBase64ToUint8Array(base64: string): Uint8Array<ArrayBuffer> {
  const pad = '='.repeat((4 - (base64.length % 4)) % 4)
  const raw = atob((base64 + pad).replace(/-/g, '+').replace(/_/g, '/'))
  const out = new Uint8Array(new ArrayBuffer(raw.length))
  for (let i = 0; i < raw.length; i++) out[i] = raw.charCodeAt(i)
  return out
}

async function registration() {
  return navigator.serviceWorker.getRegistration('/').then((r) => r ?? navigator.serviceWorker.register('/sw.js'))
}

export async function currentSubscription(): Promise<PushSubscription | null> {
  if (!pushSupported()) return null
  const reg = await registration()
  return reg.pushManager.getSubscription()
}

async function sendSubscription(sub: PushSubscription, lang: string) {
  const json = sub.toJSON()
  await apiFetch('/push/subscribe', { method: 'POST', body: { endpoint: json.endpoint, keys: json.keys, lang } })
}

/** Asks the permission (must follow a user gesture on iOS) and subscribes this device. */
export async function enablePush(lang: string): Promise<NotificationPermission> {
  const permission = await Notification.requestPermission()
  if (permission !== 'granted') return permission
  const reg = await registration()
  let sub = await reg.pushManager.getSubscription()
  if (!sub) {
    const { publicKey } = await apiFetch<{ publicKey: string }>('/push/vapid-key')
    sub = await reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: urlBase64ToUint8Array(publicKey) })
  }
  await sendSubscription(sub, lang)
  return permission
}

export async function disablePush() {
  const sub = await currentSubscription()
  if (!sub) return
  await apiFetch('/push/subscribe', { method: 'DELETE', body: { endpoint: sub.endpoint } }).catch(() => {})
  await sub.unsubscribe()
}

/**
 * Re-sends this device's subscription after login (logging out deletes it on
 * the server) and when the language changed. Silent: best effort.
 */
export async function syncPush(lang: string) {
  try {
    if (!isStandalone() || !pushSupported() || Notification.permission !== 'granted') return
    const sub = await currentSubscription()
    if (sub) await sendSubscription(sub, lang)
  } catch { /* offline, not logged in… retried on next launch */ }
}
