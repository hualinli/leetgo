import { z } from 'zod'

const emailField = z
  .string()
  .trim()
  .min(1, '请输入邮箱')
  .max(254, '邮箱地址过长')
  .toLowerCase()
  .pipe(z.email('请输入有效的邮箱地址'))

const passwordField = z
  .string()
  .min(8, '密码至少需要 8 位')
  .max(72, '密码最多 72 个字符')
  .refine(
    (value) => new TextEncoder().encode(value).length <= 72,
    '密码过长（最多 72 字节）',
  )

const nicknameField = z
  .string()
  .trim()
  .min(1, '请输入昵称')
  .max(100, '昵称最多 100 个字符')

const codeField = z
  .string()
  .trim()
  .regex(/^\d{6}$/, '请输入 6 位数字验证码')

const AVATAR_MAX_BYTES = 2048
/** Go's net/url validates escapes in the path; query strings are left raw. */
const INVALID_PERCENT_ESCAPE = /%(?![0-9A-Fa-f]{2})/
/** Go rejects control characters; WHATWG strips tabs and newlines. */
function hasControlCharacter(value: string): boolean {
  for (const char of value) {
    const code = char.codePointAt(0) ?? 0
    if (code <= 0x1f || code === 0x7f) return true
  }
  return false
}

/** The authority as written, before WHATWG normalizes backslashes away. */
function rawAuthority(value: string): string {
  const start = value.indexOf('://')
  if (start === -1) return ''
  const rest = value.slice(start + 3)
  const end = rest.search(/[/?#]/)
  return end === -1 ? rest : rest.slice(0, end)
}

const avatarUrlField = z
  .string()
  .trim()
  .max(AVATAR_MAX_BYTES, '头像地址过长')
  .refine(
    (value) => new TextEncoder().encode(value).length <= AVATAR_MAX_BYTES,
    '头像地址过长',
  )
  .refine((value) => {
    if (value === '') return true
    // Match Go's net/url closely enough that a value it accepts is not
    // rejected here, while the common mismatches fail on this field.
    if (hasControlCharacter(value)) return false
    try {
      const url = new URL(value)
      if (
        (url.protocol !== 'http:' && url.protocol !== 'https:') ||
        url.hostname === '' ||
        url.username !== '' ||
        url.password !== ''
      ) {
        return false
      }
      const authority = rawAuthority(value)
      return (
        !INVALID_PERCENT_ESCAPE.test(url.pathname) &&
        !INVALID_PERCENT_ESCAPE.test(authority) &&
        !authority.includes('\\') &&
        !authority.includes('@')
      )
    } catch {
      return false
    }
  }, '请输入有效的 http(s) 头像地址')

const CONFIRM_MISMATCH = '两次输入的密码不一致'

/** Build an object schema with the shared "passwords must match" rule. */
function withPasswordConfirmation<
  T extends z.ZodRawShape & { confirmPassword: z.ZodTypeAny },
>(shape: T, passwordKey: 'password' | 'newPassword') {
  return z.object(shape).refine(
    (values) => {
      const record = values as unknown as Record<string, unknown>
      return String(record[passwordKey]) === String(record.confirmPassword)
    },
    { path: ['confirmPassword'], message: CONFIRM_MISMATCH },
  )
}

export const loginSchema = z.object({
  email: emailField,
  password: z.string().min(1, '请输入密码'),
})

export const registerSchema = withPasswordConfirmation(
  {
    nickname: nicknameField,
    email: emailField,
    code: codeField,
    password: passwordField,
    confirmPassword: z.string().min(1, '请再次输入密码'),
  },
  'password',
)

export const resetPasswordSchema = withPasswordConfirmation(
  {
    email: emailField,
    code: codeField,
    password: passwordField,
    confirmPassword: z.string().min(1, '请再次输入密码'),
  },
  'password',
)

export const profileSchema = z.object({
  nickname: nicknameField,
  avatarUrl: avatarUrlField,
})

export const changePasswordSchema = withPasswordConfirmation(
  {
    oldPassword: z.string().min(1, '请输入当前密码'),
    newPassword: passwordField,
    confirmPassword: z.string().min(1, '请再次输入新密码'),
  },
  'newPassword',
).refine((values) => values.newPassword !== values.oldPassword, {
  path: ['newPassword'],
  message: '新密码不能与当前密码相同',
})

export type LoginValues = z.infer<typeof loginSchema>
export type RegisterValues = z.infer<typeof registerSchema>
export type ResetPasswordValues = z.infer<typeof resetPasswordSchema>
export type ProfileValues = z.infer<typeof profileSchema>
export type ChangePasswordValues = z.infer<typeof changePasswordSchema>
