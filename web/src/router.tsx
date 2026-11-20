import type { QueryClient } from '@tanstack/react-query'
import {
  createRootRouteWithContext,
  createRoute,
  createRouter,
  lazyRouteComponent,
  redirect,
  notFound,
  Outlet,
} from '@tanstack/react-router'
import { sessionQueryOptions } from './features/auth/queries'
import { authorizedRequest, clearSessionIfCurrent, getStoredSession } from './features/auth/session'
import { ProblemListPage, type ProblemList } from './features/problem/problem-list-page'
import { ProblemPage, type Problem } from './features/problem/problem-page'
import { ApiError, apiRequest } from './lib/http'
import { queryClient } from './lib/query-client'
import { NotFoundPage } from './routes/not-found-page'
import { PendingPage } from './routes/pending-page'
import { RootErrorPage } from './routes/root-error-page'
import { RootLayout } from './routes/root-layout'

export type RouterContext = {
  queryClient: QueryClient
}

const rootRoute = createRootRouteWithContext<RouterContext>()({
  validateSearch: (search: Record<string, unknown>): { login?: true; redirect?: string } => ({
    login: search.login === true ? true : undefined,
    redirect: typeof search.redirect === 'string' ? search.redirect : undefined,
  }),
  component: RootLayout,
  errorComponent: RootErrorPage,
  notFoundComponent: NotFoundPage,
  pendingComponent: PendingPage,
  pendingMs: 150,
})

const authedRoute = createRoute({
  getParentRoute: () => rootRoute,
  id: 'authed',
  beforeLoad: async ({ context, location }) => {
    const session = await context.queryClient.ensureQueryData(
      sessionQueryOptions,
    )
    if (!session) {
      throw redirect({
        to: '/',
        search: { login: true, redirect: location.href },
        replace: true,
      })
    }
    return { session }
  },
  component: () => <Outlet />,
})

const accountRoute = createRoute({
  getParentRoute: () => authedRoute,
  path: '/account',
  component: lazyRouteComponent(
    () => import('./features/account/account-page'),
    'AccountPage',
  ),
})

const adminRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/admin',
  beforeLoad: async ({ abortController, location }) => {
    const session = getStoredSession()
    try {
      await authorizedRequest<void>('/v1/admin/access', { signal: abortController.signal })
    } catch (error) {
      if (error instanceof ApiError && error.status === 401) {
        clearSessionIfCurrent(session)
        throw redirect({ to: '/', search: { login: true, redirect: location.href }, replace: true })
      }
      if (error instanceof ApiError && error.status === 403) {
        throw redirect({ to: '/', replace: true })
      }
      throw error
    }
  },
  component: lazyRouteComponent(() => import('./features/admin/admin-page'), 'AdminPage'),
})

// TanStack 默认用 JSON 序列化 search，纯数字会还原为 number。
function validateProblemListSearch(search: Record<string, unknown>): { afterNo?: string | number; tag?: string } {
  return {
    afterNo: typeof search.afterNo === 'string' || typeof search.afterNo === 'number' ? search.afterNo : undefined,
    tag: typeof search.tag === 'string' ? search.tag.trim() || undefined : undefined,
  }
}

const problemListRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/',
  validateSearch: validateProblemListSearch,
  loaderDeps: ({ search: { afterNo, tag } }) => ({ afterNo, tag }),
  loader: ({ deps: { afterNo, tag }, abortController }) => {
    const query = new URLSearchParams()
    if (afterNo !== undefined) query.set('afterNo', String(afterNo))
    if (tag) query.set('tag', tag)
    return apiRequest<ProblemList>(
      query.size ? `/v1/problems?${query}` : '/v1/problems',
      { signal: abortController.signal },
    )
  },
  component: function ProblemListRoute() {
    const { afterNo, tag } = problemListRoute.useSearch()
    return <ProblemListPage page={problemListRoute.useLoaderData()} afterNo={afterNo} tag={tag} />
  },
})

const legacyProblemListRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/problems',
  validateSearch: validateProblemListSearch,
  beforeLoad: ({ search }) => {
    throw redirect({ to: '/', search, replace: true })
  },
})

const problemRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/problems/$slug',
  loader: async ({ params, abortController }) => {
    try {
      return await apiRequest<Problem>(`/v1/problems/${encodeURIComponent(params.slug)}`, {
        signal: abortController.signal,
      })
    } catch (error) {
      if (error instanceof ApiError && error.status === 404) throw notFound()
      throw error
    }
  },
  component: function ProblemRoute() {
    return <ProblemPage problem={problemRoute.useLoaderData()} />
  },
})

const legacyLoginRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/login',
  beforeLoad: async ({ context, search }) => {
    const session = await context.queryClient.ensureQueryData(
      sessionQueryOptions,
    )
    if (session) {
      throw redirect({ to: '/', replace: true })
    }
    throw redirect({ to: '/', search: { login: true, redirect: search.redirect }, replace: true })
  },
})

const registerRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/register',
  beforeLoad: async ({ context }) => {
    const session = await context.queryClient.ensureQueryData(
      sessionQueryOptions,
    )
    if (session) {
      throw redirect({ to: '/', replace: true })
    }
  },
  component: lazyRouteComponent(
    () => import('./features/auth/pages/register-page'),
    'RegisterPage',
  ),
})

const forgotPasswordRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/forgot-password',
  beforeLoad: async ({ context }) => {
    const session = await context.queryClient.ensureQueryData(
      sessionQueryOptions,
    )
    if (session) {
      throw redirect({ to: '/', replace: true })
    }
  },
  component: lazyRouteComponent(
    () => import('./features/auth/pages/reset-password-page'),
    'ResetPasswordPage',
  ),
})

const routeTree = rootRoute.addChildren([
  authedRoute.addChildren([accountRoute]),
  adminRoute,
  legacyLoginRoute,
  registerRoute,
  forgotPasswordRoute,
  problemListRoute,
  legacyProblemListRoute,
  problemRoute,
])

export { routeTree }

export const router = createRouter({
  routeTree,
  context: { queryClient },
  defaultPreload: 'intent',
  scrollRestoration: true,
})

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router
  }
}
