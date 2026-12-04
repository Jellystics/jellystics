// Jellystics service worker: Web Push playback notifications only (no
// offline cache). The payload is built by the backend (service/push):
// { title, body, tag, url }.
self.addEventListener('install', () => self.skipWaiting())
self.addEventListener('activate', (event) => event.waitUntil(self.clients.claim()))

self.addEventListener('push', (event) => {
  let data = {}
  try {
    data = event.data ? event.data.json() : {}
  } catch {
    data = { body: event.data ? event.data.text() : '' }
  }
  event.waitUntil(
    self.registration.showNotification(data.title || 'Jellystics', {
      body: data.body || '',
      tag: data.tag,
      renotify: Boolean(data.tag), // the stop replaces the start, and still alerts
      icon: '/apple-touch-icon.png',
      badge: '/logo-64.png',
      data: { url: data.url || '/' },
    }),
  )
})

self.addEventListener('notificationclick', (event) => {
  event.notification.close()
  const url = new URL((event.notification.data && event.notification.data.url) || '/', self.location.origin).href
  event.waitUntil((async () => {
    const windows = await self.clients.matchAll({ type: 'window', includeUncontrolled: true })
    for (const client of windows) {
      if (new URL(client.url).origin !== self.location.origin) continue
      await client.focus()
      try { await client.navigate(url) } catch { /* uncontrolled client: focus only */ }
      return
    }
    await self.clients.openWindow(url)
  })())
})
