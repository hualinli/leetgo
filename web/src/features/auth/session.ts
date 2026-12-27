import { ApiError, NetworkError, apiFetch, apiRequest, type RequestOptions } from '../../lib/http'
import { queryClient } from '../../lib/query-client'
import type {
  ChangePasswordInput,
  LoginInput,
  LoginResponse,
  ProfileUpdate,
  RegisterInput,
  ResetPasswordInput,
  TokenPair,
  TokenPairResponse,
  UserProfile,
  UserProfileResponse,
  VerificationPurpose,
} from './types'
import { VERIFICATION_PURPOSE_REGISTER } from './types'
import { toLoginRedirect, toTokenPair, toUpdateMeBody, toUserProfile } from './wire'

export const SESSION_STORAGE_KEY = 'leetgo.auth.session.v1'
/** Query key for the profile restored from the stored tokens. */
export const sessionQueryKey = ['auth', 'session'] as const
const REFRESH_LOCK = 'leetgo.auth.refresh'
/**
 * The rotation record lives in IndexedDB because its read-write transactions are
 * atomic across tabs; localStorage has no compare-and-swap.
 */
const ROTATION_DB = 'leetgo.auth'
const ROTATION_STORE = 'rotation'
const ROTATION_RECORD = 'current'
/** A refresh must not hang. */
const REFRESH_TIMEOUT_MS = 20_000
/** Refresh a little before the JWT actually expires to absorb clock skew. */
const EXPIRY_SKEW_MS = 30_000

let volatile: TokenPair | null = null
let storageAvailable = true
let refreshInFlight: Promise<TokenPair | null> | null = null

function parseSession(value: unknown): TokenPair | null {
  if (!value || typeof value !== 'object') return null
  const record = value as Record<string, unknown>
  if (
    typeof record.accessToken !== 'string' ||
    record.accessToken.length === 0 ||
    typeof record.refreshToken !== 'string' ||
    record.refreshToken.length === 0 ||
    typeof record.accessExpiresAt !== 'string'
  ) {
    return null
  }
  if (Number.isNaN(new Date(record.accessExpiresAt).getTime())) return null
  return {
    accessToken: record.accessToken,
    refreshToken: record.refreshToken,
    accessExpiresAt: record.accessExpiresAt,
  }
}

function readStorage(): TokenPair | null {
  if (!storageAvailable) return volatile
  let raw: string | null
  try {
    raw = window.localStorage.getItem(SESSION_STORAGE_KEY)
  } catch {
    storageAvailable = false
    return volatile
  }
  if (!raw) return null
  try {
    return parseSession(JSON.parse(raw) as unknown)
  } catch {
    window.localStorage.removeItem(SESSION_STORAGE_KEY)
    return null
  }
}

/** Current token pair, mirrored to localStorage so other tabs stay in sync. */
export function getStoredSession(): TokenPair | null {
  return readStorage()
}

/** Whether this browser still holds any session, even an opaque token. */
export function hasStoredSession(): boolean {
  return getStoredSession() !== null
}

function persistSession(pair: TokenPair | null) {
  volatile = pair
  if (!storageAvailable) return
  try {
    if (pair) {
      window.localStorage.setItem(SESSION_STORAGE_KEY, JSON.stringify(pair))
    } else {
      window.localStorage.removeItem(SESSION_STORAGE_KEY)
    }
  } catch {
    // Private browsing / disabled storage: the session still works in this
    // tab, it just won't survive a reload or reach other tabs.
    storageAvailable = false
  }
}

/** Drop local credentials without calling the API. */
export function clearSession() {
  persistSession(null)
  void forgetRotation()
  // Route guards read this cache through ensureQueryData. Clearing only the
  // tokens would let protected routes keep showing the previous profile.
  queryClient.setQueryData(sessionQueryKey, null)
}

/**
 * localStorage `storage` events fire in *other* tabs only. Wire this to the
 * query cache so signing out in one tab signs out the others.
 */
export function subscribeToCrossTabAuth(onChange: () => void) {
  const handler = (event: StorageEvent) => {
    if (event.key !== SESSION_STORAGE_KEY && event.key !== null) return
    onChange()
  }
  window.addEventListener('storage', handler)
  return () => window.removeEventListener('storage', handler)
}

function isUsable(pair: TokenPair, skewMs = EXPIRY_SKEW_MS) {
  const expiresAt = new Date(pair.accessExpiresAt).getTime()
  return Number.isFinite(expiresAt) && expiresAt - Date.now() > skewMs
}

/** `<sid>.<secret>`: the sid survives rotation, so it identifies the session. */
function sessionId(pair: TokenPair): string {
  const separator = pair.refreshToken.indexOf('.')
  return separator === -1 ? pair.refreshToken : pair.refreshToken.slice(0, separator)
}

/**
 * Read the `sub` claim from an access JWT without verifying it. It is used only
 * to notice that a retry would run as a different account; the server still
 * verifies every token it receives.
 */
function accessTokenSubject(token: string): string | undefined {
  const segments = token.split('.')
  if (segments.length !== 3) return undefined
  try {
    const base64 = segments[1].replace(/-/g, '+').replace(/_/g, '/')
    const padded = base64.padEnd(
      base64.length + ((4 - (base64.length % 4)) % 4),
      '=',
    )
    const bytes = Uint8Array.from(atob(padded), (char) => char.charCodeAt(0))
    const claims = JSON.parse(new TextDecoder().decode(bytes)) as {
      sub?: unknown
    }
    return typeof claims.sub === 'string' && claims.sub !== ''
      ? claims.sub
      : undefined
  } catch {
    return undefined
  }
}

type PendingRotation = { from: string; next: string }

/**
 * This page's rotation record. It is kept in memory as well as in storage so a
 * retry still repeats the exact rotation when writing the record fails (quota,
 * private mode); otherwise the retry would look like a replayed token.
 */
let pendingRotation: PendingRotation | null = null
let rotationDbPromise: Promise<IDBDatabase | null> | null = null

/** 32 random bytes, base64url: the 43-character secret this client rotates to. */
function randomSecret(): string {
  const bytes = crypto.getRandomValues(new Uint8Array(32))
  let binary = ''
  for (const byte of bytes) binary += String.fromCharCode(byte)
  return btoa(binary).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
}

function parseRotation(value: unknown): PendingRotation | null {
  if (!value || typeof value !== 'object') return null
  const record = value as Partial<PendingRotation>
  if (typeof record.from !== 'string' || typeof record.next !== 'string') {
    return null
  }
  return { from: record.from, next: record.next }
}

function rotationDb(): Promise<IDBDatabase | null> {
  rotationDbPromise ??= new Promise((resolve) => {
    if (typeof indexedDB === 'undefined') {
      resolve(null)
      return
    }
    let request: IDBOpenDBRequest
    try {
      request = indexedDB.open(ROTATION_DB, 1)
    } catch {
      resolve(null)
      return
    }
    request.onupgradeneeded = () => {
      request.result.createObjectStore(ROTATION_STORE)
    }
    request.onsuccess = () => {
      const db = request.result
      // A newer version opened elsewhere (or an unexpected close) invalidates
      // this handle; drop the cache so the next refresh reopens it.
      db.onversionchange = () => {
        db.close()
        rotationDbPromise = null
      }
      db.onclose = () => {
        rotationDbPromise = null
      }
      resolve(db)
    }
    // Blocked (another tab holds an old version) or broken storage: degrade to
    // the in-memory record rather than failing the refresh.
    request.onerror = () => resolve(null)
    request.onblocked = () => resolve(null)
  })
  return rotationDbPromise
}

/**
 * Pick the secret to rotate `from` to, shared with other tabs. Two tabs picking
 * different secrets for the same token make the second request look like a
 * replayed token, and the server then revokes the session. The choice therefore
 * happens inside a single IndexedDB read-write transaction, which the browser
 * serializes between tabs. Returns null when IndexedDB is unusable.
 */
async function sharedRotation(from: string): Promise<string | null> {
  const db = await rotationDb()
  if (!db) return null
  try {
    return await new Promise<string | null>((resolve, reject) => {
      const tx = db.transaction(ROTATION_STORE, 'readwrite')
      const store = tx.objectStore(ROTATION_STORE)
      const read = store.get(ROTATION_RECORD)
      let next: string | null = null
      read.onsuccess = () => {
        const record = parseRotation(read.result)
        if (record && record.from === from) {
          next = record.next
          return
        }
        next = randomSecret()
        store.put({ from, next }, ROTATION_RECORD)
      }
      tx.oncomplete = () => resolve(next)
      tx.onerror = () => reject(tx.error)
      tx.onabort = () => reject(tx.error)
    })
  } catch {
    return null
  }
}

/**
 * The secret to rotate the stored refresh token to. The server treats the same
 * `(token, secret)` pair as an idempotent retry, so a lost response or a second
 * tab must repeat it; a different secret for a consumed token is a replay.
 */
async function rotationSecret(from: string): Promise<string> {
  if (pendingRotation?.from === from) return pendingRotation.next
  const next = (await sharedRotation(from)) ?? randomSecret()
  pendingRotation = { from, next }
  return next
}

async function forgetRotation() {
  pendingRotation = null
  try {
    const db = await rotationDb()
    db?.transaction(ROTATION_STORE, 'readwrite')
      .objectStore(ROTATION_STORE)
      .delete(ROTATION_RECORD)
  } catch {
    // Nothing to clean up: the record is only valid for the token it names.
  }
}

/** Bound the refresh so a stuck request cannot pin the tab forever. */
function refreshSignal(): AbortSignal | undefined {
  return typeof AbortSignal !== 'undefined' &&
    typeof AbortSignal.timeout === 'function'
    ? AbortSignal.timeout(REFRESH_TIMEOUT_MS)
    : undefined
}

/**
 * Collapse a burst of refreshes into one when Web Locks is available. Without it
 * the requests may still duplicate: both tabs pick the same rotation secret, so
 * the server answers the second one from the idempotent path instead of treating
 * it as a replay.
 */
async function withRefreshLock<T>(task: () => Promise<T>): Promise<T> {
  if (typeof navigator !== 'undefined' && navigator.locks) {
    return navigator.locks.request(REFRESH_LOCK, task)
  }
  return task()
}

/**
 * Refresh the session exactly once per burst. If another request (or another
 * tab) already rotated the token while we waited for the lock, reuse the new
 * access token instead of replaying the old refresh token.
 */
export function refreshSession(staleAccessToken?: string): Promise<TokenPair | null> {
  refreshInFlight ??= runRefresh(staleAccessToken).finally(() => {
    refreshInFlight = null
  })
  return refreshInFlight
}

async function runRefresh(staleAccessToken?: string): Promise<TokenPair | null> {
  return withRefreshLock(async () => {
    const current = getStoredSession()
    if (!current) return null

    if (current.accessToken !== staleAccessToken && isUsable(current, 0)) {
      return current
    }

    const nextSecret = await rotationSecret(current.refreshToken)
    try {
      const response = await apiRequest<TokenPairResponse>('/v1/auth/refresh', {
        method: 'POST',
        body: { refreshToken: current.refreshToken, nextSecret },
        signal: refreshSignal(),
      })
      const parsed = toTokenPair(response)
      if (!parsed) {
        clearSession()
        return null
      }
      // If another tab signed in or out while the request was in flight, do
      // not resurrect the old session with a rotated token.
      const latest = getStoredSession()
      if (!latest || latest.refreshToken !== current.refreshToken) {
        return latest
      }
      persistSession(parsed)
      return parsed
    } catch (error) {
      if (error instanceof ApiError && [400, 401, 403].includes(error.status)) {
        // The refresh token is invalid, expired, or was replayed. Only drop the
        // session if another tab has not installed a newer one meanwhile.
        const latest = getStoredSession()
        if (!latest || latest.refreshToken === current.refreshToken) {
          clearSession()
        }
        return null
      }
      // Without cross-tab serialization a second refresh may fail while another
      // tab already rotated the session; prefer that token over the error.
      const latest = getStoredSession()
      if (latest && latest.accessToken !== current.accessToken && isUsable(latest, 0)) {
        return latest
      }
      throw error
    }
  })
}

async function accessToken(): Promise<string | null> {
  const current = getStoredSession()
  if (!current) return null
  if (isUsable(current)) return current.accessToken
  const refreshed = await refreshSession(current.accessToken)
  return refreshed?.accessToken ?? null
}

/** The account currently stored, if its access token identifies one. */
function storedSubject(): string | undefined {
  const session = getStoredSession()
  return session ? accessTokenSubject(session.accessToken) : undefined
}

/**
 * `sub` of the stored access token, if it can be read. Callers must also check
 * {@link hasStoredSession}: undefined here means either "signed out" or "opaque
 * token", and only the former should suppress writes.
 */
export function currentSessionSubject(): string | undefined {
  return storedSubject()
}

class SessionError extends ApiError {
  constructor() {
    super(401, {
      reason: 'AUTH_UNAUTHENTICATED',
      message: '登录状态已失效',
    })
  }
}

/**
 * Request an endpoint that requires a bearer token. Retries once after a 401
 * because the access JWT may have expired while a refresh token is still good.
 */
export async function authorizedRequest<T>(
  path: string,
  options: Omit<RequestOptions, 'accessToken'> = {},
): Promise<T> {
  return withAuthorization((accessToken) => apiRequest<T>(path, { ...options, accessToken }), options.signal)
}

export function authorizedEventStream(
  path: string,
  signal: AbortSignal,
  options: { method?: 'GET' | 'POST'; body?: unknown } = {},
): Promise<Response> {
  return withAuthorization((accessToken) => apiFetch(path, {
    method: options.method,
    body: options.body,
    accessToken,
    signal,
    headers: { Accept: 'text/event-stream' },
  }), signal)
}

async function withAuthorization<T>(request: (token: string) => Promise<T>, signal?: AbortSignal): Promise<T> {
  // Identity when the call starts. Getting the token may wait for a refresh, and
  // another tab can sign in meanwhile: a request made for one account must not
  // go out under another one.
  signal?.throwIfAborted()
  const initial = storedSubject()
  const token = await accessToken()
  signal?.throwIfAborted()
  if (!token) throw new SessionError()
  const subject = accessTokenSubject(token)
  if (initial && initial !== subject) throw new SessionError()

  try {
    return await request(token)
  } catch (error) {
    if (!(error instanceof ApiError && error.status === 401)) throw error
    signal?.throwIfAborted()
    const refreshed = await refreshSession(token)
    signal?.throwIfAborted()
    if (!refreshed) throw new SessionError()
    // Retry only as the account that made the original request: another tab may
    // have signed in as somebody else while this 401 was being handled.
    if (!subject || accessTokenSubject(refreshed.accessToken) !== subject) {
      throw new SessionError()
    }
    return request(refreshed.accessToken)
  }
}

function requireProfile(response: UserProfileResponse): UserProfile {
  const profile = toUserProfile(response)
  if (!profile) {
    throw new ApiError(500, { message: '服务器返回了无效的用户信息' })
  }
  return profile
}

async function fetchProfile(): Promise<UserProfile> {
  const response = await authorizedRequest<UserProfileResponse>(
    '/v1/users/me',
  )
  return requireProfile(response)
}

/** Change the password; the server revokes every refresh session on success. */
export async function changePassword(input: ChangePasswordInput): Promise<void> {
  await authorizedRequest<void>('/v1/auth/change-password', {
    method: 'POST',
    body: {
      oldPassword: input.oldPassword,
      newPassword: input.newPassword,
    },
  })
}

/** Update the fields present in `update` via a PATCH with a FieldMask. */
export async function updateProfile(update: ProfileUpdate): Promise<UserProfile> {
  const body = toUpdateMeBody(update)
  if (!body) {
    throw new ApiError(400, { message: '没有需要更新的资料' })
  }

  const response = await authorizedRequest<UserProfileResponse>('/v1/users/me', {
    method: 'PATCH',
    body,
  })
  return requireProfile(response)
}

/**
 * Restore a signed-in user from persisted tokens. Returns null when there is
 * no usable session; propagates network/server failures so the route boundary
 * can offer a retry instead of silently signing the user out.
 */
export async function restoreSession(): Promise<UserProfile | null> {
  if (!getStoredSession()) return null

  try {
    return await fetchProfile()
  } catch (error) {
    if (error instanceof NetworkError) throw error
    if (!(error instanceof ApiError)) throw error
    if (error.status === 401) {
      const refreshed = await refreshSession()
      if (!refreshed) return null
      try {
        return await fetchProfile()
      } catch (retryError) {
        if (retryError instanceof ApiError && retryError.status === 401) {
          clearSession()
          return null
        }
        throw retryError
      }
    }
    throw error
  }
}

function persistTokenPair(response: TokenPairResponse) {
  const pair = toTokenPair(response)
  if (!pair) {
    throw new ApiError(502, { message: '服务器返回了无效的登录凭证' })
  }
  persistSession(pair)
}

export async function loginWithPassword(input: LoginInput) {
  const response = await apiRequest<LoginResponse>('/v1/auth/login', {
    method: 'POST',
    body: input,
  })
  persistTokenPair(response)
  return toLoginRedirect(response)
}

export async function registerAccount(input: RegisterInput) {
  const response = await apiRequest<TokenPairResponse>('/v1/auth/register', {
    method: 'POST',
    body: input,
  })
  persistTokenPair(response)
}

export async function sendVerificationCode(
  email: string,
  purpose: VerificationPurpose = VERIFICATION_PURPOSE_REGISTER,
): Promise<void> {
  await apiRequest<void>('/v1/auth/verification-code', {
    method: 'POST',
    // Numbers are the proto enum values: register = 1, reset = 2.
    body: { email, purpose },
  })
}

export async function resetPassword(input: ResetPasswordInput): Promise<void> {
  await apiRequest<void>('/v1/auth/reset-password', {
    method: 'POST',
    body: {
      email: input.email,
      code: input.code,
      newPassword: input.password,
    },
  })
}

/** Best effort: drop the session this tab ended, even if the API is unreachable. */
export async function logoutSession() {
  const current = getStoredSession()
  if (!current) return
  try {
    await apiRequest('/v1/auth/logout', {
      method: 'POST',
      body: { refreshToken: current.refreshToken },
    })
  } catch {
    // The local session is still dropped below.
  } finally {
    // Another tab may have signed in while the request was in flight; only drop
    // the session this tab tried to end.
    const latest = getStoredSession()
    if (!latest || sessionId(latest) === sessionId(current)) clearSession()
  }
}

/**
 * Drop local credentials after a password change, which revokes every refresh
 * session of the account. A same-account session must go even if another tab
 * installed it with a new sid mid-request, because RevokeAll may already have
 * revoked it; a different account's session must survive. Fall back to the
 * session id when an opaque token carries no subject.
 */
export function clearSessionIfCurrent(expected: TokenPair | null) {
  if (!expected) return
  const latest = getStoredSession()
  if (!latest) {
    clearSession()
    return
  }
  const expectedSubject = accessTokenSubject(expected.accessToken)
  const latestSubject = accessTokenSubject(latest.accessToken)
  if (expectedSubject && latestSubject) {
    if (expectedSubject === latestSubject) clearSession()
    return
  }
  if (sessionId(latest) === sessionId(expected)) clearSession()
}
