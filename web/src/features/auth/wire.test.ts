import { describe, expect, it } from 'vitest'
import { timestampToIso, toLoginRedirect, toTokenPair, toUserProfile } from './wire'

describe('timestampToIso', () => {
  it('accepts a legacy { seconds, nanos } timestamp object', () => {
    expect(timestampToIso({ seconds: 1767323045, nanos: 500_000_000 })).toBe(
      '2026-01-02T03:04:05.500Z',
    )
  })

  it('accepts RFC3339 strings and rejects empty or invalid values', () => {
    expect(timestampToIso('2026-01-02T03:04:05Z')).toBe(
      '2026-01-02T03:04:05.000Z',
    )
    expect(timestampToIso(undefined)).toBeUndefined()
    expect(timestampToIso({})).toBeUndefined()
    expect(timestampToIso('not-a-date')).toBeUndefined()
  })
})

describe('wire mapping', () => {
  it('accepts only the administrator route as a login destination', () => {
    expect(toLoginRedirect({ redirectTo: '/admin' })).toBe('/admin')
    expect(toLoginRedirect({ redirectTo: '//example.com/admin' })).toBeUndefined()
    expect(toLoginRedirect({})).toBeUndefined()
  })

  it('maps the protobuf JSON token pair and rejects incomplete payloads', () => {
    expect(
      toTokenPair({
        accessToken: 'access',
        refreshToken: 'refresh',
        accessExpiresAt: { seconds: 1767323045 },
      }),
    ).toEqual({
      accessToken: 'access',
      refreshToken: 'refresh',
      accessExpiresAt: '2026-01-02T03:04:05.000Z',
    })

    expect(
      toTokenPair({ accessToken: 'access', refreshToken: 'refresh' }),
    ).toBeNull()
  })

  it('maps the profile and its protobuf timestamps', () => {
    expect(
      toUserProfile({
        id: 'user-1',
        email: 'ada@example.com',
        nickname: 'Ada',
        avatarUrl: 'https://example.com/ada.png',
        createdAt: { seconds: 1767323045, nanos: 0 },
        updatedAt: { seconds: 1770091506, nanos: 0 },
      }),
    ).toEqual({
      id: 'user-1',
      email: 'ada@example.com',
      nickname: 'Ada',
      avatarUrl: 'https://example.com/ada.png',
      createdAt: '2026-01-02T03:04:05.000Z',
      updatedAt: '2026-02-03T04:05:06.000Z',
    })

    expect(toUserProfile({ email: 'ada@example.com' })).toBeNull()
  })
})
