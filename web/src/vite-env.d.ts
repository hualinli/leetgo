/// <reference types="vite/client" />

interface ImportMetaEnv {
  /**
   * Base URL of the Go HTTP API. Empty (the default) means same-origin, which
   * is what the Vite dev proxy and production reverse proxy expect.
   */
  readonly VITE_API_BASE_URL?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
