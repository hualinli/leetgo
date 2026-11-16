import { Outlet } from '@tanstack/react-router'
import { Toaster } from 'sonner'

export function RootLayout() {
  return (
    <>
      <Outlet />
      <Toaster
        theme="dark"
        position="top-center"
        offset={16}
        toastOptions={{
          style: {
            background: '#0c1017',
            border: '1px solid #1d2532',
            color: '#e7ebf1',
          },
        }}
      />
    </>
  )
}
