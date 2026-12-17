import { render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { RequireAuth } from './RequireAuth'
import { getToken, resetRestoreForTests, setSession } from '@/lib/auth'

function Where() { const l = useLocation(); return <p>login at {l.pathname}{l.search}</p> }

function setup(config: { configured: boolean } | undefined, path = '/users?range=7d') {
  const qc = new QueryClient()
  if (config) qc.setQueryData(['server-config'], { ...config, timezone: 'UTC' })
  render(
    <QueryClientProvider client={qc}>
      <MemoryRouter initialEntries={[path]}>
        <Routes>
          <Route path="/login" element={<Where />} />
          <Route path="/users" element={<RequireAuth><p>secret</p></RequireAuth>} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

const json = (status: number, body: unknown, headers: Record<string, string> = {}) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json', ...headers } })

beforeEach(() => {
  localStorage.clear()
  resetRestoreForTests()
  vi.spyOn(globalThis, 'fetch').mockResolvedValue(json(401, { error: 'no session' }, { 'X-Jellystics-Auth': 'invalid' }))
})
afterEach(() => { vi.restoreAllMocks() })

it('redirects to /login without a token, remembering the target', async () => {
  setup({ configured: true })
  expect(await screen.findByText('login at /login?next=%2Fusers%3Frange%3D7d')).toBeInTheDocument()
})

it('restores the session from the cookie when localStorage lost the token (Safari)', async () => {
  vi.mocked(fetch).mockResolvedValue(json(200, { token: 'from-cookie', userName: 'lea' }))
  setup({ configured: true })
  expect(await screen.findByText('secret')).toBeInTheDocument()
  expect(getToken()).toBe('from-cookie')
})

it('keeps the stored token when the session check cannot reach the server', async () => {
  setSession('tok', 'lea')
  vi.mocked(fetch).mockRejectedValue(new TypeError('offline'))
  setup({ configured: true })
  expect(screen.getByText('secret')).toBeInTheDocument()
  await Promise.resolve()
  expect(getToken()).toBe('tok')
})

it('renders children for a configured server with a session', () => {
  setSession('tok', 'lea')
  setup({ configured: true })
  expect(screen.getByText('secret')).toBeInTheDocument()
})

it('goes to /login (no next) when the server is not configured, even with a stale token', () => {
  setSession('tok', 'lea')
  setup({ configured: false })
  expect(screen.getByText('login at /login')).toBeInTheDocument()
})
