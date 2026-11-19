export type TokenPair = {
  accessToken: string
  refreshToken: string
  accessExpiresAt: string
}

export type UserProfile = {
  id: string
  email: string
  nickname: string
  avatarUrl?: string
  createdAt?: string
  updatedAt?: string
}

/**
 * Wire DTOs from the auth.v1 HTTP API. The API server uses protojson, so JSON
 * names are lowerCamelCase and protobuf timestamps are RFC3339 strings.
 * `wire.ts` keeps the translation into the internal camelCase models. The
 * `{seconds,nanos}` form is tolerated for older payloads.
 */
export type WireTimestamp = {
  seconds?: number | string
  nanos?: number
}

export type TokenPairResponse = {
  accessToken?: string
  refreshToken?: string
  accessExpiresAt?: WireTimestamp | string
}

export type LoginResponse = TokenPairResponse & {
  redirectTo?: string
}

export type UserProfileResponse = {
  id?: string
  email?: string
  nickname?: string
  avatarUrl?: string
  createdAt?: WireTimestamp | string
  updatedAt?: WireTimestamp | string
}

export type LoginInput = {
  email: string
  password: string
}

export type RegisterInput = LoginInput & {
  code: string
  nickname: string
}

export type ResetPasswordInput = {
  email: string
  code: string
  password: string
}

export type ChangePasswordInput = {
  oldPassword: string
  newPassword: string
}

export type ProfileUpdate = {
  nickname?: string
  avatarUrl?: string
}

/** Proto enum values for auth.v1.VerificationPurpose. */
export const VERIFICATION_PURPOSE_REGISTER = 1
export const VERIFICATION_PURPOSE_RESET_PASSWORD = 2

export type VerificationPurpose =
  | typeof VERIFICATION_PURPOSE_REGISTER
  | typeof VERIFICATION_PURPOSE_RESET_PASSWORD
