import { Outlet } from '@tanstack/react-router'
import { Toaster } from 'sonner'

export function RootLayout() {
  return (
    <>
      <Outlet />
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
