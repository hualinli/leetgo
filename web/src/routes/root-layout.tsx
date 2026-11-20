import { Outlet, useMatch, useNavigate, useSearch } from '@tanstack/react-router'
import { lazy, Suspense } from 'react'
import { Toaster } from 'sonner'
import { safeRedirect } from '../lib/utils'

const LoginDialog = lazy(() => import('../features/auth/components/login-dialog').then(({ LoginDialog }) => ({ default: LoginDialog })))

export function RootLayout() {
  const { login, redirect } = useSearch({ from: '__root__' })
  const problem = useMatch({ from: '/problems/$slug', shouldThrow: false })
  const navigate = useNavigate()

  function closeLogin() {
    return navigate({
      to: '.',
      search: (previous) => ({ ...previous, login: undefined, redirect: undefined }),
      replace: true,
      resetScroll: false,
    })
  }

  async function finishLogin(adminDestination?: string) {
    const destination = adminDestination ?? (redirect ? safeRedirect(redirect) : undefined)
    if (!problem && destination) {
      await navigate({ href: destination, replace: true })
    } else {
      await closeLogin()
    }
  }

  return (
    <>
      <Outlet />
      {login && (
        <Suspense>
          <LoginDialog onClose={() => { void closeLogin() }} onSuccess={finishLogin} />
        </Suspense>
      )}
      <Toaster
        theme="light"
        position="top-center"
        offset={16}
        toastOptions={{
          style: {
            background: 'var(--color-panel)',
            border: '1px solid var(--color-line)',
            color: 'var(--color-ink)',
          },
        }}
      />
    </>
  )
}
