import { QueryClientProvider } from '@tanstack/react-query'
import { RouterProvider } from '@tanstack/react-router'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { subscribeToCrossTabAuth } from './features/auth/session'
import { authKeys } from './features/auth/queries'
import { queryClient } from './lib/query-client'
import { router } from './router'
import './styles.css'

// Keep tabs in sync: signing out (or rotating tokens) elsewhere invalidates
// the cached session here, so route guards and the account page react.
subscribeToCrossTabAuth(() => {
  void queryClient.invalidateQueries({ queryKey: authKeys.session })
})

const container = document.getElementById('root')
if (!container) throw new Error('Root element #root not found')

createRoot(container).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  </StrictMode>,
)
