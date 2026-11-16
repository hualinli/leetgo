# LeetGo Web

Frontend for the LeetGo online judge. This first iteration only covers the
authentication surface that exists on the backend: registration, login, session
restore/refresh, logout, and a read-only account overview.

题库、提交评测、排行榜和密码重置尚未实现，也不会出现在导航里。

## Stack

- **React 19** with the Vite React plugin (Oxc transform)
- **Vite 8** + **TypeScript 7**
- **TanStack Router** — type-safe, code-based routes and auth guards
- **TanStack Query** — session bootstrap, retries, and cache invalidation
- **Tailwind CSS 4** via `@tailwindcss/vite`
- **React Hook Form** + **Zod 4** for forms and validation
- **Sonner**, **Lucide**, **class-variance-authority** for the UI shell
- **Vitest** + **Testing Library** for unit and login-flow tests

## Run locally

Start PostgreSQL, Redis, RabbitMQ, and the Go API as described in the repository
README. The frontend expects the public HTTP API on `http://127.0.0.1:8000` and
proxies `/v1` to it, so no CORS setup is required.

```bash
cd web
pnpm install
pnpm dev
```

Open <http://localhost:5173>. Verification codes are generated randomly and are
not returned by the API. The development mail worker waits 10 seconds and
writes the simulated email, including the code, to its standard output. Check
the terminal running `mail-worker` (or its container logs) to obtain the code.
The frontend continues to ask users to check their inbox, so replacing the
worker with a real email sender does not require frontend changes.

The proxy sets `xfwd`, so the API sees the real browser address in
`X-Forwarded-For` instead of one shared `127.0.0.1`; that keeps login limits
per-client even when you expose the dev server with `pnpm dev --host`.

`session.ts` sends the secret it will rotate to, so a retry after a lost
response is idempotent instead of looking like a replayed token. That secret is
chosen inside an IndexedDB transaction (atomic across tabs; localStorage offers
no compare-and-swap) and mirrored in memory, so racing tabs and failed writes
both end up repeating the same rotation. Web Locks is only used to collapse
duplicate refreshes into one. When IndexedDB is unavailable as well, only
same-page retries are protected; genuinely concurrent tabs on such a browser can
still make one refresh look like a replay.

To point the dev proxy somewhere else, copy `.env.example` to `.env` and set
`VITE_DEV_API_TARGET`. `VITE_API_BASE_URL` is for deployments where the API is
not served from the same origin (the Go server has no CORS middleware, so a
reverse proxy on one origin is preferred).

## Scripts

| Command | Purpose |
| --- | --- |
| `pnpm dev` | Vite dev server with `/v1` proxy |
| `pnpm build` | Type-check and build to `dist/` |
| `pnpm typecheck` | `tsc -b` only |
| `pnpm test` | Vitest run (jsdom) |
| `pnpm lint` | Oxlint |
| `pnpm preview` | Preview the production build |

## Structure

```text
src/
  components/            Brand, buttons, inputs, fields
  features/auth/         session + token rotation, wire mapping, pages
  features/account/      signed-in account page
  lib/                   fetch wrapper, query client, utilities
  routes/                router shell, pending/error/404 pages
  router.tsx             route tree and auth guards
  styles.css             Tailwind v4 theme tokens and base styles
```

## Auth behavior

- `POST /v1/auth/login` and `/register` return a 15-minute access JWT and a
  30-day rotating refresh token.
- The API registers the official contrib JSON codec
  `contrib/encoding/json/v3`: wire fields are lowerCamelCase, timestamps are
  RFC3339 strings, and `openapi.yaml` matches the runtime payloads. The same
  protobuf JSON body is served under `application/json` (browsers/OpenAPI) and
  `application/protojson` (Kratos generated clients).
  `features/auth/wire.ts` is the only place that translates DTOs into the
  internal models used by the UI. The codec is registered in
  `internal/server/officialjson.go`; its test guards the registration order
  against Kratos core's stdlib JSON codec.
- Tokens are persisted under `leetgo.auth.session.v1` in `localStorage`,
  because the backend currently returns refresh tokens in JSON. This is an XSS
  trade-off inherited from the API; an HttpOnly cookie + CSRF protection should
  replace it before production use.
- A request refreshes proactively when the access token is within 30 seconds of
  expiry, and retries once after a `401`.
- Concurrent refreshes are coalesced in a tab and serialized across tabs with
  the **Web Locks API**. A rotated token is written back before the request
  resumes. If another tab signs in/out mid-refresh, the in-flight response will
  not overwrite the newer session.
- If another tab signs in/out, the `storage` event invalidates the cached
  session so guards and the account page react.
- Logout calls `POST /v1/auth/logout` (with `refreshToken`) best-effort and
  always clears local state.

## Scope notes

Only `auth.v1` HTTP endpoints are used. The internal `user.v1` gRPC contract is
never touched by the browser. Password reset UI is intentionally omitted until
a real verification sender exists (the backend currently fakes mail delivery).
