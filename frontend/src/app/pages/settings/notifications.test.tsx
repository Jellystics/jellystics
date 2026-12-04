import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { Toaster } from '@/ui'
import { NotificationsSection } from './sections/NotificationsSection'

const push = vi.hoisted(() => ({
  isStandalone: vi.fn(() => true),
  pushSupported: vi.fn(() => true),
  currentSubscription: vi.fn(async () => null as unknown),
  enablePush: vi.fn(async () => 'granted' as NotificationPermission),
  disablePush: vi.fn(async () => {}),
}))
vi.mock('@/lib/push', () => push)

let testCalls = 0
beforeEach(() => {
  testCalls = 0
  vi.stubGlobal('Notification', { permission: 'default' })
  vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
    if (url === '/push/test' && init?.method === 'POST') { testCalls++; return new Response(JSON.stringify({ sent: 1 }), { status: 200 }) }
    return new Response('', { status: 404 })
  }))
  push.isStandalone.mockReturnValue(true)
  push.pushSupported.mockReturnValue(true)
  push.currentSubscription.mockResolvedValue(null)
})
afterEach(() => { vi.unstubAllGlobals(); vi.clearAllMocks() })

const renderIt = () => render(
  <QueryClientProvider client={new QueryClient()}>
    <NotificationsSection />
    <Toaster />
  </QueryClientProvider>,
)

it('in a browser tab, explains that the app must be installed', () => {
  push.isStandalone.mockReturnValue(false)
  renderIt()
  expect(screen.getByText('app.settings.notifications.notInstalled')).toBeInTheDocument()
  expect(screen.queryByRole('switch')).not.toBeInTheDocument()
})

it('in the installed app, enables notifications then sends a test', async () => {
  renderIt()
  const sw = await screen.findByRole('switch', { name: 'app.settings.notifications.toggle' })
  expect(sw).toHaveAttribute('aria-checked', 'false')
  expect(screen.queryByRole('button', { name: 'app.settings.notifications.test' })).not.toBeInTheDocument()

  await userEvent.click(sw)
  await waitFor(() => expect(sw).toHaveAttribute('aria-checked', 'true'))
  expect(push.enablePush).toHaveBeenCalledTimes(1)

  await userEvent.click(screen.getByRole('button', { name: 'app.settings.notifications.test' }))
  await waitFor(() => expect(testCalls).toBe(1))
  expect(await screen.findByText('app.settings.notifications.testSent')).toBeInTheDocument()
})

it('shows the existing subscription as enabled and disables it', async () => {
  vi.stubGlobal('Notification', { permission: 'granted' })
  push.currentSubscription.mockResolvedValue({ endpoint: 'https://push/x' })
  renderIt()
  const sw = await screen.findByRole('switch', { name: 'app.settings.notifications.toggle' })
  await waitFor(() => expect(sw).toHaveAttribute('aria-checked', 'true'))
  await userEvent.click(sw)
  await waitFor(() => expect(sw).toHaveAttribute('aria-checked', 'false'))
  expect(push.disablePush).toHaveBeenCalledTimes(1)
})

it('explains a denied permission', async () => {
  push.enablePush.mockResolvedValueOnce('denied')
  renderIt()
  await userEvent.click(await screen.findByRole('switch', { name: 'app.settings.notifications.toggle' }))
  expect(await screen.findByRole('alert')).toHaveTextContent('app.settings.notifications.denied')
})
