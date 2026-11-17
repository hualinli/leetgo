import 'fake-indexeddb/auto'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { NetworkError } from '../../lib/http'
import { queryClient } from '../../lib/query-client'
import type {
  TokenPair,
  TokenPairResponse,
  UserProfileResponse,
} from './types'
import {
  SESSION_STORAGE_KEY,
  authorizedRequest,
  changePassword,
  clearSession,
  clearSessionIfCurrent,
  currentSessionSubject,
  getStoredSession,
  hasStoredSession,
  loginWithPassword,
  logoutSession,
  refreshSession,
  resetPassword,
  restoreSession,
  sendVerificationCode,
  sessionQueryKey,
  updateProfile,
} from './session'
import { VERIFICATION_PURPOSE_RESET_PASSWORD } from './types'

const EXPIRES_AT = '2030-01-01T00:00:00.000Z'
const PAST = '2020-01-01T00:00:00.000Z'

/**
 * Build an unsigned JWT. `session.ts` reads only the `sub` claim locally, to
 * notice that a retry would run as another account.
 */
function jwt(subject: string, marker: string): string {
  const encode = (value: unknown) =>
    btoa(JSON.stringify(value))
      .replace(/\+/g, '-')
      .replace(/\//g, '_')
      .replace(/=+$/, '')
  const header = encode({ alg: 'HS256', typ: 'JWT' })
  const payload = encode({ sub: subject, marker })
  return `${header}.${payload}.${encode({ marker })}`
}

function tokenPair(suffix = '1', subject = 'user-1'): TokenPair {
  return {
    accessToken: jwt(subject, suffix),
    refreshToken: `refresh-${suffix}`,
    accessExpiresAt: EXPIRES_AT,
  }
}

function expiredPair(): TokenPair {
  return {
    accessToken: jwt('user-1', 'expired'),
    refreshToken: 'refresh-old',
    accessExpiresAt: PAST,
  }
}

function wirePair(suffix = '1'): TokenPairResponse {
  const pair = tokenPair(suffix)
  return {
    accessToken: pair.accessToken,
    refreshToken: pair.refreshToken,
    accessExpiresAt: pair.accessExpiresAt,
  }
}

function json(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

function store(pair: TokenPair) {
  window.localStorage.setItem(SESSION_STORAGE_KEY, JSON.stringify(pair))
}

type FetchMock = ReturnType<
  typeof vi.fn<
    (input: RequestInfo | URL, init?: RequestInit) => Promise<Response>
  >
>

function mockFetch(): FetchMock {
  const fetchMock = vi.fn<
    (input: RequestInfo | URL, init?: RequestInit) => Promise<Response>
  >()
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

const wireProfile: UserProfileResponse = {
  id: 'user-1',
  email: 'ada@example.com',
  nickname: 'Ada',
  avatarUrl: '',
  createdAt: '2026-01-02T03:04:05Z',
  updatedAt: '2026-02-03T04:05:06Z',
}

beforeEach(() => {
  window.localStorage.clear()
  clearSession()
})

afterEach(() => {
  vi.useRealTimers()
})

describe('session storage', () => {
  it('restores nothing and makes no request without a stored session', async () => {
    const fetchMock = mockFetch()

    await expect(restoreSession()).resolves.toBeNull()
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it('drops the cached profile so route guards see a signed-out user', () => {
    queryClient.setQueryData(sessionQueryKey, {
      id: 'user-1',
      email: 'ada@example.com',
    })

    clearSession()

    expect(queryClient.getQueryData(sessionQueryKey)).toBeNull()
  })

  it('reports a stored session even when its token is opaque', () => {
    store({
      accessToken: 'opaque-token',
      refreshToken: 'refresh-opaque',
      accessExpiresAt: EXPIRES_AT,
    })

    expect(hasStoredSession()).toBe(true)
    expect(currentSessionSubject()).toBeUndefined()

    clearSession()
    expect(hasStoredSession()).toBe(false)
  })
})

describe('clearSessionIfCurrent', () => {
  it('drops the session it started with, even after rotation', () => {
    const started = tokenPair('1')
    store(started)
    store({ ...tokenPair('2'), refreshToken: 'refresh-1.rotated' })

    clearSessionIfCurrent(started)

    expect(getStoredSession()).toBeNull()
  })

  it('keeps a different account signed in another tab', () => {
    const started = tokenPair('1')
    const other = tokenPair('2', 'user-2')
    store(started)
    store(other)

    clearSessionIfCurrent(started)

    expect(getStoredSession()).toEqual(other)
  })
})

describe('refreshSession', () => {
  it('deduplicates concurrent refreshes and persists the rotated tokens', async () => {
    store(expiredPair())
    const next = wirePair('2')
    const fetchMock = mockFetch()
    fetchMock.mockImplementation(async () => {
      await new Promise((resolve) => setTimeout(resolve, 5))
      return json(next)
    })

    const [first, second] = await Promise.all([
      refreshSession(expiredPair().accessToken),
      refreshSession(expiredPair().accessToken),
    ])

    expect(fetchMock).toHaveBeenCalledTimes(1)
    expect(first).toEqual(tokenPair('2'))
    expect(second).toEqual(tokenPair('2'))
    expect(getStoredSession()).toEqual(tokenPair('2'))

    const [, refreshInit] = fetchMock.mock.calls[0] ?? []
    expect(JSON.parse(String(refreshInit?.body))).toEqual({
      refreshToken: 'refresh-old',
      nextSecret: expect.any(String),
    })
  })

  it('clears the local session when the refresh token is rejected', async () => {
    store(expiredPair())
    const fetchMock = mockFetch()
    fetchMock.mockResolvedValue(
      json(
        {
          code: 401,
          reason: 'AUTH_UNAUTHENTICATED',
          message: 'invalid credentials',
        },
        401,
      ),
    )

    await expect(refreshSession(expiredPair().accessToken)).resolves.toBeNull()
    expect(getStoredSession()).toBeNull()
    expect(window.localStorage.getItem(SESSION_STORAGE_KEY)).toBeNull()
  })

  it('shares one rotation secret between tabs', async () => {
    expect(
      typeof (navigator as unknown as { locks?: unknown }).locks,
    ).toBe('undefined')
    const from = 'refresh-shared'
    const stale = jwt('user-1', 'shared')
    store({ accessToken: stale, refreshToken: from, accessExpiresAt: PAST })
    const rotated = {
      accessToken: jwt('user-1', 'shared-rotated'),
      refreshToken: 'refresh-shared-next',
      accessExpiresAt: EXPIRES_AT,
    }
    // The server only accepts one rotation per token and answers a repeat of the
    // same (token, secret) pair idempotently; a different secret is a replay.
    const secrets: string[] = []
    const release: Array<() => void> = []
    const fetchMock = mockFetch()
    fetchMock.mockImplementation(
      (_url, init) =>
        new Promise<Response>((resolve) => {
          const body = JSON.parse(String((init as RequestInit).body))
          if (secrets.length > 0 && secrets[0] !== body.nextSecret) {
            resolve(json({ code: 401, reason: 'AUTH_UNAUTHENTICATED' }, 401))
            return
          }
          secrets.push(body.nextSecret)
          release.push(() => resolve(json(rotated)))
        }),
    )

    // Two module instances stand in for two tabs sharing one origin. The second
    // tab starts while the first request is still in flight, so it cannot see
    // the first tab's memory: it must get the same secret from the shared record.
    const tabA = await import('./session')
    vi.resetModules()
    const tabB = await import('./session')

    const first = tabA.refreshSession(stale)
    await vi.waitFor(() => expect(secrets).toHaveLength(1))
    const second = tabB.refreshSession(stale)
    await vi.waitFor(() => expect(secrets).toHaveLength(2))
    for (const resolve of release) resolve()

    const [a, b] = await Promise.all([first, second])
    expect(new Set(secrets).size).toBe(1)
    expect(a).not.toBeNull()
    expect(b?.refreshToken).toBe(a?.refreshToken)
  })

  it('repeats the rotation secret when the record cannot be stored', async () => {
    vi.resetModules()
    // Storage is unusable (quota): opening succeeds, writing the record throws.
    vi.stubGlobal('indexedDB', {
      open: () => {
        const request = {
          result: {
            transaction: () => {
              throw new DOMException('quota', 'QuotaExceededError')
            },
          },
        } as unknown as IDBOpenDBRequest
        queueMicrotask(() => request.onsuccess?.(new Event('success')))
        return request
      },
    })
    const session = await import('./session')
    const pair = {
      accessToken: jwt('user-1', 'nostore'),
      refreshToken: 'refresh-nostore',
      accessExpiresAt: PAST,
    }
    window.localStorage.setItem(SESSION_STORAGE_KEY, JSON.stringify(pair))

    const fetchMock = mockFetch()
    fetchMock.mockRejectedValueOnce(new TypeError('offline'))
    // The dynamic instance has its own NetworkError class.
    await expect(
      session.refreshSession(pair.accessToken),
    ).rejects.toMatchObject({ name: 'NetworkError' })

    fetchMock.mockResolvedValueOnce(
      json({
        accessToken: jwt('user-1', 'nostore-rotated'),
        refreshToken: 'refresh-nostore-next',
        accessExpiresAt: EXPIRES_AT,
      }),
    )
    await session.refreshSession(pair.accessToken)

    const secrets = fetchMock.mock.calls.map(
      (call) => JSON.parse(String((call[1] as RequestInit).body)).nextSecret,
    )
    expect(secrets).toHaveLength(2)
    expect(secrets[0]).toBe(secrets[1])
  })

  it('reuses the rotation secret when a retry follows a network error', async () => {
    const stale = jwt('user-1', 'retry')
    store({
      accessToken: stale,
      refreshToken: 'refresh-retry',
      accessExpiresAt: PAST,
    })
    const fetchMock = mockFetch()
    fetchMock.mockRejectedValueOnce(new TypeError('offline'))

    await expect(refreshSession(stale)).rejects.toBeInstanceOf(NetworkError)

    fetchMock.mockResolvedValueOnce(json(wirePair('2')))
    await refreshSession(stale)

    const secrets = fetchMock.mock.calls.map(
      (call) => JSON.parse(String((call[1] as RequestInit).body)).nextSecret,
    )
    // Same secret => the server treats the repeat as idempotent, not a replay.
    expect(secrets).toHaveLength(2)
    expect(secrets[0]).toBe(secrets[1])
    expect(secrets[0]).toMatch(/^[A-Za-z0-9_-]{43}$/)
  })

  it('uses the session another tab rotated when its own refresh fails', async () => {
    const stale = jwt('user-1', 'race-fail')
    store({
      accessToken: stale,
      refreshToken: 'refresh-race-fail',
      accessExpiresAt: PAST,
    })
    const rotated = {
      accessToken: jwt('user-1', 'race-fail-rotated'),
      refreshToken: 'refresh-race-fail-next',
      accessExpiresAt: EXPIRES_AT,
    }
    let failSecond: (() => void) | undefined
    const fetchMock = mockFetch()
    fetchMock
      .mockResolvedValueOnce(json(rotated))
      .mockImplementationOnce(
        () =>
          new Promise<Response>((_, reject) => {
            failSecond = () => reject(new TypeError('offline'))
          }),
      )

    const tabA = await import('./session')
    vi.resetModules()
    const tabB = await import('./session')
    const first = tabA.refreshSession(stale)
    const second = tabB.refreshSession(stale)
    await vi.waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(2))
    await vi.waitFor(() => expect(tabA.getStoredSession()?.accessToken).toBe(rotated.accessToken))

    // Tab B's own request dies after the session was already rotated.
    failSecond?.()
    await expect(first).resolves.toEqual({
      accessToken: rotated.accessToken,
      refreshToken: rotated.refreshToken,
      accessExpiresAt: rotated.accessExpiresAt,
    })
    await expect(second).resolves.toEqual({
      accessToken: rotated.accessToken,
      refreshToken: rotated.refreshToken,
      accessExpiresAt: rotated.accessExpiresAt,
    })
  })

  it('keeps tokens when the network is unavailable', async () => {
    const expired = expiredPair()
    store(expired)
    const fetchMock = mockFetch()
    fetchMock.mockRejectedValue(new TypeError('offline'))

    await expect(refreshSession(expiredPair().accessToken)).rejects.toBeInstanceOf(
      NetworkError,
    )
    expect(getStoredSession()).toEqual(expired)
  })
})

describe('authorizedRequest', () => {
  it('refreshes once and retries after a 401', async () => {
    store(tokenPair('1'))
    const fetchMock = mockFetch()
    fetchMock
      .mockResolvedValueOnce(
        json(
          {
            code: 401,
            reason: 'AUTH_UNAUTHENTICATED',
            message: 'token expired',
          },
          401,
        ),
      )
      .mockResolvedValueOnce(json(wirePair('2')))
      .mockResolvedValueOnce(json(wireProfile))

    await expect(
      authorizedRequest<UserProfileResponse>('/v1/users/me'),
    ).resolves.toEqual(wireProfile)

    expect(fetchMock).toHaveBeenCalledTimes(3)
    const [, refreshInit] = fetchMock.mock.calls[1] ?? []
    expect(JSON.parse(String(refreshInit?.body))).toEqual({
      refreshToken: 'refresh-1',
      nextSecret: expect.any(String),
    })
    const [, retryInit] = fetchMock.mock.calls[2] ?? []
    expect(new Headers(retryInit?.headers).get('Authorization')).toBe(
      `Bearer ${tokenPair('2').accessToken}`,
    )
  })

  it('does not send the request when the account switched while waiting', async () => {
    store({
      accessToken: jwt('user-a', 'a'),
      refreshToken: 'refresh-a',
      accessExpiresAt: PAST,
    })
    const fetchMock = mockFetch()
    let releaseRefresh: (() => void) | undefined
    fetchMock.mockImplementationOnce(
      () =>
        new Promise<Response>((resolve) => {
          releaseRefresh = () =>
            resolve(
              json({
                accessToken: jwt('user-b', 'b-rotated'),
                refreshToken: 'refresh-b',
                accessExpiresAt: EXPIRES_AT,
              }),
            )
        }),
    )

    const pending = authorizedRequest('/v1/notes', {
      method: 'POST',
      body: { text: 'hello' },
    })
    await vi.waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1))

    // Another tab signs in as B before the refresh response lands.
    store({
      accessToken: jwt('user-b', 'b'),
      refreshToken: 'refresh-b-2',
      accessExpiresAt: EXPIRES_AT,
    })
    releaseRefresh?.()

    await expect(pending).rejects.toMatchObject({ status: 401 })
    // Only the refresh went out; the POST was never sent under account B.
    expect(fetchMock).toHaveBeenCalledTimes(1)
    expect(getStoredSession()?.refreshToken).toBe('refresh-b-2')
  })

  it('does not retry as another account after a 401', async () => {
    store({
      accessToken: jwt('user-a', 'a'),
      refreshToken: 'refresh-a',
      accessExpiresAt: EXPIRES_AT,
    })
    const fetchMock = mockFetch()
    fetchMock.mockImplementationOnce(async () => {
      // Another tab signs in as user B while user A's request is rejected.
      store({
        accessToken: jwt('user-b', 'b'),
        refreshToken: 'refresh-b',
        accessExpiresAt: EXPIRES_AT,
      })
      return json({}, 401)
    })

    await expect(
      authorizedRequest<UserProfileResponse>('/v1/users/me'),
    ).rejects.toMatchObject({ status: 401 })

    // No retry was issued with user B's bearer token, and B stays signed in.
    expect(fetchMock).toHaveBeenCalledTimes(1)
    expect(getStoredSession()?.refreshToken).toBe('refresh-b')
  })

  it('refuses to call the API without a session', async () => {
    const fetchMock = mockFetch()

    await expect(authorizedRequest('/v1/users/me')).rejects.toMatchObject({
      status: 401,
    })
    expect(fetchMock).not.toHaveBeenCalled()
  })
})

describe('auth endpoints', () => {
  it('maps the protobuf JSON login response into a stored session', async () => {
    const fetchMock = mockFetch()
    fetchMock.mockResolvedValueOnce(json(wirePair('1')))

    await loginWithPassword({
      email: 'ada@example.com',
      password: 'correct horse',
    })

    const [url, init] = fetchMock.mock.calls[0] ?? []
    expect(url).toBe('/v1/auth/login')
    expect(JSON.parse(String(init?.body))).toEqual({
      email: 'ada@example.com',
      password: 'correct horse',
    })
    expect(getStoredSession()).toEqual(tokenPair('1'))
  })

  it('sends the register verification purpose as the numeric enum', async () => {
    const fetchMock = mockFetch()
    fetchMock.mockResolvedValueOnce(json({}))

    await sendVerificationCode('ada@example.com')

    const [url, init] = fetchMock.mock.calls[0] ?? []
    expect(url).toBe('/v1/auth/verification-code')
    expect(JSON.parse(String(init?.body))).toEqual({
      email: 'ada@example.com',
      purpose: 1,
    })
  })

  it('sends the reset verification purpose', async () => {
    const fetchMock = mockFetch()
    fetchMock.mockResolvedValueOnce(json({}))

    await sendVerificationCode('ada@example.com', VERIFICATION_PURPOSE_RESET_PASSWORD)

    const [url, init] = fetchMock.mock.calls[0] ?? []
    expect(url).toBe('/v1/auth/verification-code')
    expect(JSON.parse(String(init?.body))).toEqual({
      email: 'ada@example.com',
      purpose: 2,
    })
  })

  it('posts the reset password request', async () => {
    const fetchMock = mockFetch()
    fetchMock.mockResolvedValueOnce(json({}))

    await resetPassword({
      email: 'ada@example.com',
      code: '123456',
      password: 'new-password',
    })

    const [url, init] = fetchMock.mock.calls[0] ?? []
    expect(url).toBe('/v1/auth/reset-password')
    expect(init?.method).toBe('POST')
    expect(JSON.parse(String(init?.body))).toEqual({
      email: 'ada@example.com',
      code: '123456',
      newPassword: 'new-password',
    })
  })

  it('posts the change password request with the bearer token', async () => {
    store(tokenPair('1'))
    const fetchMock = mockFetch()
    fetchMock.mockResolvedValueOnce(json({}))

    await changePassword({
      oldPassword: 'old-password',
      newPassword: 'new-password',
    })

    const [url, init] = fetchMock.mock.calls[0] ?? []
    expect(url).toBe('/v1/auth/change-password')
    expect(init?.method).toBe('POST')
    expect(new Headers(init?.headers).get('Authorization')).toBe(
      `Bearer ${tokenPair('1').accessToken}`,
    )
    expect(JSON.parse(String(init?.body))).toEqual({
      oldPassword: 'old-password',
      newPassword: 'new-password',
    })
  })

  it('does not retry a wrong current password as an expired session', async () => {
    store(tokenPair('1'))
    const fetchMock = mockFetch()
    fetchMock.mockResolvedValueOnce(
      json(
        {
          code: 400,
          reason: 'AUTH_PASSWORD_MISMATCH',
          message: 'current password is incorrect',
        },
        400,
      ),
    )

    await expect(
      changePassword({
        oldPassword: 'wrong-password',
        newPassword: 'new-password',
      }),
    ).rejects.toMatchObject({
      status: 400,
      reason: 'AUTH_PASSWORD_MISMATCH',
    })

    expect(fetchMock).toHaveBeenCalledTimes(1)
    expect(getStoredSession()).toEqual(tokenPair('1'))
  })

  it('patches profile fields with a camelCase field mask', async () => {
    store(tokenPair('1'))
    const fetchMock = mockFetch()
    fetchMock.mockResolvedValueOnce(
      json({
        ...wireProfile,
        nickname: 'Ada Lovelace',
        avatarUrl: 'https://example.com/ada.png',
      }),
    )

    const updated = await updateProfile({
      nickname: 'Ada Lovelace',
      avatarUrl: 'https://example.com/ada.png',
    })

    const [url, init] = fetchMock.mock.calls[0] ?? []
    expect(url).toBe('/v1/users/me')
    expect(init?.method).toBe('PATCH')
    expect(JSON.parse(String(init?.body))).toEqual({
      updateMask: 'nickname,avatarUrl',
      nickname: 'Ada Lovelace',
      avatarUrl: 'https://example.com/ada.png',
    })
    expect(updated.nickname).toBe('Ada Lovelace')
    expect(updated.avatarUrl).toBe('https://example.com/ada.png')
  })

  it('masks only the profile fields being updated', async () => {
    store(tokenPair('1'))
    const fetchMock = mockFetch()
    fetchMock.mockResolvedValueOnce(json(wireProfile))

    await updateProfile({ nickname: 'Ada' })

    const [, init] = fetchMock.mock.calls[0] ?? []
    expect(JSON.parse(String(init?.body))).toEqual({
      updateMask: 'nickname',
      nickname: 'Ada',
    })
  })

  it('clears local credentials even when the logout request fails', async () => {
    store(tokenPair('1'))
    const fetchMock = mockFetch()
    fetchMock.mockRejectedValue(new TypeError('offline'))

    await logoutSession()

    expect(getStoredSession()).toBeNull()
    expect(window.localStorage.getItem(SESSION_STORAGE_KEY)).toBeNull()
  })

  it('keeps a session another tab installed while logging out', async () => {
    store(tokenPair('1'))
    let release: (() => void) | undefined
    const fetchMock = mockFetch()
    fetchMock.mockImplementationOnce(
      () =>
        new Promise<Response>((resolve) => {
          release = () => resolve(json({}))
        }),
    )

    const loggingOut = logoutSession()
    await vi.waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1))
    store(tokenPair('2'))
    release?.()
    await loggingOut

    expect(getStoredSession()).toEqual(tokenPair('2'))
  })

  it('drops the session it ended even if it was rotated meanwhile', async () => {
    store(tokenPair('1'))
    const fetchMock = mockFetch()
    fetchMock.mockImplementationOnce(async () => {
      // A refresh in this tab rotates the session while logout is in flight.
      store({
        accessToken: 'access-rotated',
        refreshToken: 'refresh-1.rotated',
        accessExpiresAt: EXPIRES_AT,
      })
      return json({})
    })

    await logoutSession()

    expect(getStoredSession()).toBeNull()
  })

  it('does not expose a code from the verification request', async () => {
    const fetchMock = mockFetch()
    fetchMock.mockResolvedValueOnce(json({ simulatedCode: '123456' }))

    await expect(sendVerificationCode('ada@example.com')).resolves.toBeUndefined()
  })

  it('sends the refresh token when logging out', async () => {
    store(tokenPair('1'))
    const fetchMock = mockFetch()
    fetchMock.mockResolvedValueOnce(json({}))

    await logoutSession()

    const [url, init] = fetchMock.mock.calls[0] ?? []
    expect(url).toBe('/v1/auth/logout')
    expect(JSON.parse(String(init?.body))).toEqual({
      refreshToken: 'refresh-1',
    })
    expect(getStoredSession()).toBeNull()
  })
})
