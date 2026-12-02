import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { loadEnv } from 'vite'
import { defineConfig } from 'vitest/config'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  // The Go API listens on :8000 (see configs/api/config.yaml). Keep browser
  // requests same-origin in development and let Vite proxy them, so the backend
  // needs no CORS middleware.
  const devApiTarget = env.VITE_DEV_API_TARGET || 'http://127.0.0.1:8000'

  return {
    plugins: [react(), tailwindcss()],
    build: {
      rolldownOptions: {
        output: {
          codeSplitting: {
            groups: [
              {
                name: 'codemirror',
                test: /[/\\]node_modules[/\\](?:@codemirror|@lezer|codemirror)[/\\]/,
              },
            ],
          },
        },
      },
    },
    server: {
      port: 5173,
      proxy: {
        '/v1': {
          target: devApiTarget,
          changeOrigin: true,
          // Append the browser's address to X-Forwarded-For. The API derives the
          // login rate-limit key from the right-most hop, so a pass-through
          // header would let a client pick its own bucket.
          xfwd: true,
        },
      },
    },
    preview: {
      port: 4173,
      proxy: {
        '/v1': {
          target: devApiTarget,
          changeOrigin: true,
          xfwd: true,
        },
      },
    },
    test: {
      environment: 'jsdom',
      setupFiles: ['./src/test/setup.ts'],
      css: true,
      restoreMocks: true,
    },
  }
})
