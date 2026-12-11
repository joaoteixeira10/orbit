import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

// / is Today across every workspace; /calendar every workspace's calendar.
// A workspace lives under /w/:ws with one route per module; pages are
// /w/:ws/p/:page. The account and instance areas are as in the blueprint.
const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'login',
    component: () => import('@/views/LoginView.vue'),
    meta: { public: true },
  },
  // An invite link: open to all (it says what it's for, then joins).
  {
    path: '/join/:token',
    name: 'join',
    component: () => import('@/views/JoinView.vue'),
    meta: { public: true },
  },
  // A page opened to anyone with its link, and a public form: no account.
  { path: '/shared/:token', name: 'guest', component: () => import('@/views/GuestView.vue'), meta: { public: true } },
  { path: '/form/:token', name: 'public-form', component: () => import('@/views/FormView.vue'), meta: { public: true } },
  // The instance's privacy policy and terms: open to all (the sign-in page links them).
  { path: '/privacy', name: 'privacy', component: () => import('@/views/LegalView.vue'), props: { doc: 'privacy' }, meta: { public: true } },
  { path: '/terms', name: 'terms', component: () => import('@/views/LegalView.vue'), props: { doc: 'terms' }, meta: { public: true } },
  // A workspace published as a website: open to all.
  { path: '/site/:slug', name: 'site', component: () => import('@/views/SiteView.vue'), props: (r) => ({ slug: String(r.params.slug), base: `/site/${String(r.params.slug)}` }), meta: { public: true } },
  {
    path: '/site/:slug/p/:page',
    name: 'site-page',
    component: () => import('@/views/SiteView.vue'),
    props: (r) => ({ slug: String(r.params.slug), base: `/site/${String(r.params.slug)}`, page: String(r.params.page) }),
    meta: { public: true },
  },
  // An app (an assistant, through MCP) asking to use Orbit as you.
  { path: '/oauth/authorize', name: 'oauth', component: () => import('@/views/OAuthView.vue') },
  {
    path: '/',
    component: () => import('@/components/AppShell.vue'),
    children: [
      { path: '', name: 'home', component: () => import('@/views/HomeView.vue') },
      { path: 'calendar', name: 'calendar', component: () => import('@/views/CalendarView.vue') },
      { path: 'notes', name: 'my-notes', component: () => import('@/views/NotesView.vue') },
      // Quick Draw: one's own sketches (Excalidraw), like Quick Notes.
      { path: 'draw', name: 'my-drawings', component: () => import('@/views/WhiteboardsView.vue') },
      { path: 'draw/:id', name: 'my-drawing', component: () => import('@/views/WhiteboardView.vue') },
      // My files: one's own drive (sketches, files, Quick Notes' attachments).
      { path: 'files', name: 'my-files', component: () => import('@/views/MyFilesView.vue') },
      { path: 'connected/:id?', name: 'connected-apps', component: () => import('@/views/ConnectedAppsView.vue') },
      { path: 'files/f/:id', name: 'my-file', component: () => import('@/views/FileView.vue') },
      // Shared from another app (the share sheet): saved as a Quick Note.
      { path: 'share', name: 'share', component: () => import('@/views/ShareView.vue') },
      // A task by its short id (WEB-12).
      { path: 't/:ref', name: 'task-ref', component: () => import('@/views/TaskRefView.vue') },
      { path: 'w/:ws', name: 'ws', component: () => import('@/views/HomeView.vue') },
      { path: 'w/:ws/f/:id', name: 'ws-file', component: () => import('@/views/FileView.vue') },
      { path: 'w/:ws/tasks/:list?', name: 'ws-tasks', component: () => import('@/views/TasksView.vue') },
      { path: 'w/:ws/board/:list?', name: 'ws-board', component: () => import('@/views/BoardView.vue') },
      { path: 'w/:ws/notes', name: 'ws-notes', component: () => import('@/views/NotesView.vue') },
      { path: 'w/:ws/timeline/:list?', name: 'ws-timeline', component: () => import('@/views/TimelineView.vue') },
      { path: 'w/:ws/charts/:list?', name: 'ws-charts', component: () => import('@/views/ChartsView.vue') },
      { path: 'w/:ws/calendar', name: 'ws-calendar', component: () => import('@/views/CalendarView.vue') },
      { path: 'w/:ws/courses', name: 'ws-courses', component: () => import('@/views/CoursesView.vue') },
      { path: 'w/:ws/grades', name: 'ws-grades', component: () => import('@/views/GradesView.vue') },
      { path: 'w/:ws/bookmarks', name: 'ws-bookmarks', component: () => import('@/views/BookmarksView.vue') },
      { path: 'w/:ws/apps/:id?', name: 'ws-apps', component: () => import('@/views/AppsView.vue') },
      { path: 'w/:ws/journal', name: 'ws-journal', component: () => import('@/views/JournalView.vue') },
      { path: 'w/:ws/goals', name: 'ws-goals', component: () => import('@/views/GoalsView.vue') },
      { path: 'w/:ws/focus', name: 'ws-focus', component: () => import('@/views/FocusView.vue') },
      { path: 'w/:ws/habits', name: 'ws-habits', component: () => import('@/views/HabitsView.vue') },
      { path: 'w/:ws/whiteboards', name: 'ws-whiteboards', component: () => import('@/views/WhiteboardsView.vue') },
      { path: 'w/:ws/whiteboards/:id', name: 'ws-whiteboard', component: () => import('@/views/WhiteboardView.vue') },
      { path: 'w/:ws/sheets', name: 'ws-sheets', component: () => import('@/views/SheetsView.vue') },
      { path: 'w/:ws/s/:id', name: 'ws-sheet', component: () => import('@/views/SheetView.vue') },
      { path: 'w/:ws/diagrams', name: 'ws-diagrams', component: () => import('@/views/DiagramsView.vue') },
      { path: 'w/:ws/files', name: 'ws-files', component: () => import('@/views/FilesView.vue') },
      { path: 'w/:ws/graph', name: 'ws-graph', component: () => import('@/views/GraphView.vue') },
      { path: 'w/:ws/forms/:id', name: 'ws-form', component: () => import('@/views/FormView.vue') },
      { path: 'w/:ws/d/:id', name: 'ws-diagram', component: () => import('@/views/DiagramView.vue') },
      { path: 'w/:ws/pages', name: 'ws-pages', component: () => import('@/views/PagesView.vue') },
      { path: 'w/:ws/p/:page', name: 'ws-page', component: () => import('@/views/PageView.vue') },
      { path: 'w/:ws/trash', name: 'ws-trash', component: () => import('@/views/TrashView.vue') },
      // The audit log is a tab under Admin now; old links land there.
      { path: 'audit', name: 'audit', redirect: { name: 'admin', query: { tab: 'audit' } } },
      { path: 'settings', name: 'settings', component: () => import('@/views/SettingsView.vue') },
      { path: 'docs/:slug?', name: 'docs', component: () => import('@/views/DocsView.vue') },
      { path: 'admin', name: 'admin', component: () => import('@/views/AdminView.vue'), meta: { role: 'admin', area: 'admin' } },
      // Owner-only area: same view, owner tabs only (selected via meta.area).
      { path: 'owner', name: 'owner', component: () => import('@/views/AdminView.vue'), meta: { role: 'owner', area: 'owner' } },
    ],
  },
  { path: '/:pathMatch(.*)*', redirect: '/' },
]

// On a published website's own domain (the server names it in the page),
// only that website: its pages, nothing else of Orbit.
export const siteHost = document.querySelector('meta[name="orbit-site"]')?.getAttribute('content') || ''
const siteRoutes: RouteRecordRaw[] = [
  { path: '/', name: 'site', component: () => import('@/views/SiteView.vue'), props: { slug: siteHost, base: '' }, meta: { public: true } },
  { path: '/p/:page', name: 'site-page', component: () => import('@/views/SiteView.vue'), props: (r) => ({ slug: siteHost, base: '', page: String(r.params.page) }), meta: { public: true } },
  { path: '/:pathMatch(.*)*', redirect: '/' },
]

export const router = createRouter({
  history: createWebHistory(),
  routes: siteHost ? siteRoutes : routes,
  scrollBehavior: (_to, _from, saved) => saved ?? { top: 0 },
})

router.beforeEach((to) => {
  const auth = useAuthStore()
  if (!to.meta.public && !auth.isAuthenticated) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
  if (to.name === 'login' && auth.isAuthenticated) {
    return { name: 'home' }
  }
  // Admin-only routes.
  if (to.meta.role === 'admin' && !auth.isAdminArea) {
    return { name: 'home' }
  }
  if (typeof to.meta.privilege === 'string' && !auth.can(to.meta.privilege)) {
    return { name: 'home' }
  }
  // Pages behind a feature flag the owner turned off.
  if (typeof to.meta.feature === 'string' && auth.features[to.meta.feature] === false) {
    return { name: 'home' }
  }
  // Owner-only area.
  if (to.meta.role === 'owner' && !auth.isOwner) {
    return { name: 'home' }
  }
})
