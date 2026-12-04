import { Navigate, useLocation, useParams, useSearchParams, type RouteObject } from 'react-router-dom'
import { AppShell } from './shell/AppShell'
import type { Crumb, CrumbLabels, RouteHandle } from './shell/crumbs'
import { RequireAuth } from './RequireAuth'
import LoginPage from './pages/LoginPage'
import { NotFoundPage } from './pages/NotFoundPage'
import { ItemRedirect } from './pages/ItemRedirect'
import OverviewPage from './pages/overview/OverviewPage'
import LivePage from './pages/live/LivePage'
import HistoryPage from './pages/history/HistoryPage'
import LibrariesPage from './pages/libraries/LibrariesPage'
import LibraryPage from './pages/library/LibraryPage'
import MoviePage from './pages/movie/MoviePage'
import SeriesPage from './pages/series/SeriesPage'
import EpisodePage from './pages/episode/EpisodePage'
import ArtistPage from './pages/artist/ArtistPage'
import AlbumPage from './pages/album/AlbumPage'
import UsersPage from './pages/users/UsersPage'
import UserPage from './pages/user/UserPage'
import InsightsPage from './pages/insights/InsightsPage'
import DiscoverPage from './pages/discover/DiscoverPage'
import PlaybackPage from './pages/playback/PlaybackPage'
import RecapPage from './pages/recap/RecapPage'
import { SettingsPage } from './pages/settings/SettingsPage'
import { SETTINGS_SECTIONS as SECTIONS, type SettingsSection } from './pages/settings/sections'

/** Redirect keeping the current query string (and optionally overriding it). */
function To({ to, search }: { to: string; search?: string }) {
  const loc = useLocation()
  return <Navigate to={{ pathname: to, search: search ?? loc.search }} replace />
}

function TimelineRedirect() {
  const loc = useLocation()
  const sp = new URLSearchParams(loc.search); sp.set('view', 'calendar')
  return <Navigate to={{ pathname: '/history', search: `?${sp}` }} replace />
}

function ParamTo({ build }: { build: (p: Record<string, string | undefined>) => string }) {
  const p = useParams()
  return <To to={build(p)} />
}

function SettingsIndex() {
  const [sp] = useSearchParams()
  const view = sp.get('view')
  const rest = new URLSearchParams(sp); rest.delete('view')
  const search = rest.toString()
  return <To to={`/settings/${view || 'config'}`} search={search ? `?${search}` : ''} />
}

function SettingsSection({ fixed }: { fixed?: SettingsSection }) {
  const { section = 'config' } = useParams()
  const current = fixed ?? section
  if (!(SECTIONS as readonly string[]).includes(current)) return <NotFoundPage />
  return <SettingsPage section={current as SettingsSection} />
}

type Match = Parameters<NonNullable<RouteHandle['crumb']>>[0]
const nav = (n: NonNullable<RouteHandle['nav']>, crumb?: RouteHandle['crumb']): { handle: RouteHandle } => ({ handle: { nav: n, crumb } })
const LIBS = { label: 'app.nav.libraries', to: '/libraries' }
const USERS = { label: 'app.nav.users', to: '/users' }
const trail = (...items: Crumb[]) => () => items
/** Libraries › <library> (when the page published it) › … › <last> (name set by the page). */
const libCrumb = (l: CrumbLabels): Crumb[] => (l.library && l.libraryId ? [{ label: l.library, raw: true, to: `/libraries/${encodeURIComponent(l.libraryId)}` }] : [])
const entityTrail = (last: string) => (_m: Match, l: CrumbLabels): Crumb[] => [LIBS, ...libCrumb(l), { label: last }]
const episodeTrail = (m: Match, l: CrumbLabels): Crumb[] => {
  const series = `/series/${m.params.id}`
  return [
    LIBS, ...libCrumb(l),
    l.series ? { label: l.series, raw: true, to: series } : { label: 'app.crumb.series', to: series },
    ...(l.season && l.seasonNumber ? [{ label: l.season, raw: true, to: `${series}?season=${encodeURIComponent(l.seasonNumber)}` }] : []),
    { label: 'app.crumb.episode' },
  ]
}
const SETTINGS_SECTIONS = ['config', 'tasks', 'backup', 'logs', 'webhooks', 'apikeys', 'notifications', 'about']
const settingsTrail = (m: Match): Crumb[] => [{ label: 'app.nav.settings', to: '/settings' }, ...(SETTINGS_SECTIONS.includes(m.params.section ?? 'config') ? [{ label: `app.crumb.settings.${m.params.section ?? 'config'}` }] : [])]

export const routes: RouteObject[] = [
  { path: '/login', element: <LoginPage /> },
  { path: '/setup', element: <To to="/login" search="" /> },
  {
    element: <RequireAuth><AppShell /></RequireAuth>,
    children: [
      { path: '/', ...nav('overview'), element: <OverviewPage /> },
      { path: '/live', handle: { ...nav('live').handle, period: false }, element: <LivePage /> },
      { path: '/history', ...nav('history'), element: <HistoryPage /> },
      { path: '/libraries', ...nav('libraries'), element: <LibrariesPage /> },
      { path: '/libraries/:id', ...nav('libraries', trail(LIBS, { label: 'app.crumb.library' })), element: <LibraryPage /> },
      { path: '/movies/:id', ...nav('libraries', entityTrail('app.crumb.movie')), element: <MoviePage /> },
      { path: '/series/:id', ...nav('libraries', entityTrail('app.crumb.series')), element: <SeriesPage /> },
      { path: '/series/:id/episodes/:episodeId', ...nav('libraries', episodeTrail), element: <EpisodePage /> },
      { path: '/artists/:id', ...nav('libraries', entityTrail('app.crumb.artist')), element: <ArtistPage /> },
      { path: '/albums/:id', ...nav('libraries', entityTrail('app.crumb.album')), element: <AlbumPage /> },
      { path: '/users', ...nav('users'), element: <UsersPage /> },
      { path: '/users/:id', ...nav('users', trail(USERS, { label: 'app.crumb.user' })), element: <UserPage /> },
      { path: '/users/:id/recap/:period', handle: { ...nav('users', (m) => [USERS, { label: 'app.crumb.user', to: `/users/${m.params.id}` }, { label: 'app.crumb.recap' }]).handle, period: false }, element: <RecapPage /> },
      { path: '/insights', ...nav('insights'), element: <InsightsPage /> },
      { path: '/discover', ...nav('discover'), element: <DiscoverPage /> },
      { path: '/playback', ...nav('playback'), element: <PlaybackPage /> },
      { path: '/settings', handle: { ...nav('settings').handle, period: false }, element: <SettingsIndex /> },
      { path: '/settings/about', handle: { ...nav('settings', settingsTrail).handle, period: false }, element: <SettingsSection fixed="about" /> },
      { path: '/settings/:section', handle: { ...nav('settings', settingsTrail).handle, period: false }, element: <SettingsSection /> },
      { path: '/items/:id', element: <ItemRedirect /> },
      { path: '/libraries/:lib/items/:id', element: <ItemRedirect /> },
      { path: '/libraries/:lib/albums/:id', element: <ParamTo build={(p) => `/albums/${p.id}`} /> },
      { path: '/statistics', element: <To to="/insights" /> },
      { path: '/activity', element: <To to="/history" /> },
      { path: '/activity/timeline', element: <TimelineRedirect /> },
      { path: '/about', element: <To to="/settings/about" /> },
      { path: '*', handle: { period: false }, element: <NotFoundPage /> },
    ],
  },
]
