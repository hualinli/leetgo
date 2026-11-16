import type {
  TokenPair,
  TokenPairResponse,
  UserProfile,
  UserProfileResponse,
  WireTimestamp,
} from './types'

export function timestampToIso(
  value: WireTimestamp | string | null | undefined,
): string | undefined {
  if (value == null) return undefined

  if (typeof value === 'string') {
    const parsed = new Date(value)
    return Number.isNaN(parsed.getTime()) ? undefined : parsed.toISOString()
  }

  if (value.seconds === undefined && value.nanos === undefined) return undefined

  const seconds =
    typeof value.seconds === 'string' ? Number(value.seconds) : (value.seconds ?? 0)
  const nanos = value.nanos ?? 0
  if (!Number.isFinite(seconds) || !Number.isFinite(nanos)) return undefined

  const parsed = new Date(seconds * 1000 + nanos / 1_000_000)
  return Number.isNaN(parsed.getTime()) ? undefined : parsed.toISOString()
}

export function toTokenPair(response: TokenPairResponse): TokenPair | null {
  const { accessToken, refreshToken } = response
  const accessExpiresAt = timestampToIso(response.accessExpiresAt)

  if (!accessToken || !refreshToken || !accessExpiresAt) return null

  return { accessToken, refreshToken, accessExpiresAt }
}

export function toUserProfile(response: UserProfileResponse): UserProfile | null {
  if (!response.id || !response.email) return null

  return {
    id: response.id,
    email: response.email,
    nickname: response.nickname ?? '',
    avatarUrl: response.avatarUrl ?? '',
    createdAt: timestampToIso(response.createdAt),
    updatedAt: timestampToIso(response.updatedAt),
  }
}
