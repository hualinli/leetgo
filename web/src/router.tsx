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
        to: '/login',
        search: { redirect: location.href },
        replace: true,
      })
    }
    return { session }
  },
  component: () => <Outlet />,
})

const accountRoute = createRoute({
  getParentRoute: () => authedRoute,
  path: '/',
  component: lazyRouteComponent(
    () => import('./features/account/account-page'),
    'AccountPage',
  ),
})

const problemListRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/problems',
  validateSearch: (search: Record<string, unknown>): { after?: string; tag?: string } => ({
    after: typeof search.after === 'string' ? search.after : undefined,
    tag: typeof search.tag === 'string' ? search.tag.trim() || undefined : undefined,
  }),
  loaderDeps: ({ search }) => search,
  loader: ({ deps: { after, tag }, abortController }) => {
    const query = new URLSearchParams()
    if (after) query.set('after', after)
    if (tag) query.set('tag', tag)
    return apiRequest<ProblemList>(
      query.size ? `/v1/problems?${query}` : '/v1/problems',
      { signal: abortController.signal },
    )
  },
  component: function ProblemListRoute() {
    const { after, tag } = problemListRoute.useSearch()
    return <ProblemListPage page={problemListRoute.useLoaderData()} after={after} tag={tag} />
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

type LoginSearch = {
  redirect?: string
}

function validateLoginSearch(search: Record<string, unknown>): LoginSearch {
  return {
    redirect: typeof search.redirect === 'string' ? search.redirect : undefined,
  }
}

const loginRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/login',
  validateSearch: validateLoginSearch,
  beforeLoad: async ({ context }) => {
    const session = await context.queryClient.ensureQueryData(
      sessionQueryOptions,
    )
    if (session) {
      throw redirect({ to: '/', replace: true })
    }
  },
  component: lazyRouteComponent(
    () => import('./features/auth/pages/login-page'),
    'LoginPage',
  ),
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

const routeTree = rootRoute.addChildren([
  authedRoute.addChildren([accountRoute]),
  loginRoute,
  registerRoute,
  problemListRoute,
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
