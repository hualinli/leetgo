import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { renderHook } from '@testing-library/react'
import type { ReactNode } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { useUpdateProfile } from './queries'
import {
  SESSION_STORAGE_KEY,
  clearSession,
  sessionQueryKey,
} from './session'
import type { TokenPair, UserProfileResponse } from './types'

const EXPIRES_AT = '2030-01-01T00:00:00.000Z'

function jwt(subject: string): string {
  const encode = (value: unknown) =>
    btoa(JSON.stringify(value))
      .replace(/\+/g, '-')
      .replace(/\//g, '_')
      .replace(/=+$/, '')
  return `${encode({ alg: 'HS256', typ: 'JWT' })}.${encode({ sub: subject })}.sig`
}

function tokenPair(subject: string): TokenPair {
  return {
    accessToken: jwt(subject),
    refreshToken: 'refresh-1',
    accessExpiresAt: EXPIRES_AT,
  }
}

function store(pair: TokenPair) {
  window.localStorage.setItem(SESSION_STORAGE_KEY, JSON.stringify(pair))
}

function json(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

const profile: UserProfileResponse = {
  id: 'user-1',
  email: 'ada@example.com',
  nickname: 'Ada Lovelace',
  avatarUrl: '',
  createdAt: '2026-01-02T03:04:05Z',
  updatedAt: '2026-01-02T03:04:05Z',
}

function wrapper(client: QueryClient) {
  return ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  )
}

/** Run a profile PATCH whose response is released by the test. */
async function pendingProfileUpdate() {
  const client = new QueryClient()
  let release: (() => void) | undefined
  const fetchMock = vi.fn(
    () =>
      new Promise<Response>((resolve) => {
        release = () => resolve(json(profile))
      }),
  )
  vi.stubGlobal('fetch', fetchMock)
  const { result } = renderHook(() => useUpdateProfile(), {
    wrapper: wrapper(client),
  })
  const pending = result.current.mutateAsync({ nickname: 'Ada Lovelace' })
  await vi.waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(1))
  return { client, pending, release: () => release?.() }
}

describe('useUpdateProfile', () => {
  it('does not resurrect the cache after this tab signed out', async () => {
    store(tokenPair('user-1'))
    const { client, pending, release } = await pendingProfileUpdate()

    clearSession()
    release()
    await pending

    expect(client.getQueryData(sessionQueryKey)).toBeUndefined()
  })

  it('does not overwrite the cache after another tab switched accounts', async () => {
    store(tokenPair('user-2'))
    const { client, pending, release } = await pendingProfileUpdate()

    release()
    await pending

    expect(client.getQueryData(sessionQueryKey)).toBeUndefined()
  })

  it('updates the cache for the account that made the request', async () => {
    store(tokenPair('user-1'))
    const { client, pending, release } = await pendingProfileUpdate()

    release()
    await pending

    expect(client.getQueryData(sessionQueryKey)).toMatchObject({
      id: 'user-1',
      nickname: 'Ada Lovelace',
    })
  })
})
