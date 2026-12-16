import { useEffect, useRef } from 'react'
import { io } from 'socket.io-client'
import { apiFetch } from './api'
import { getToken } from './auth'

const socket = io('/', {
  withCredentials: true,
  autoConnect: false,
  auth: (cb) => {
    cb({ token: getToken() })
  },
})

const AUTH_RETRY_MS = 30_000
let authRetry: ReturnType<typeof setTimeout> | undefined
socket.on('connect_error', (err) => {
  if (!/unauthori[sz]ed|invalid token|jwt|forbidden|auth/i.test(err.message)) return
  // Auth failure: stop the auto-reconnect loop, then ask the API. A session that is really over gets a 401 that
  // redirects to /login; otherwise (a transient check failure) live updates come back.
  socket.disconnect()
  clearTimeout(authRetry)
  authRetry = setTimeout(() => {
    apiFetch('/auth/me').then(() => { if (getToken() && !socket.connected) socket.connect() }).catch(() => undefined)
  }, AUTH_RETRY_MS)
})

export default socket

/** Subscribe to one socket event (or several, sharing a handler) for the lifetime of the component. */
export function useSocketEvent(event: string | readonly string[], handler: (data: unknown) => void) {
  const ref = useRef(handler)
  useEffect(() => { ref.current = handler })
  const key = typeof event === 'string' ? event : event.join('\u0000')
  useEffect(() => {
    const fn = (data: unknown) => ref.current(data)
    const names = key.split('\u0000')
    names.forEach((e) => socket.on(e, fn))
    return () => { names.forEach((e) => socket.off(e, fn)) }
  }, [key])
}
