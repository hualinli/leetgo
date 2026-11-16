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

const avatarUrlField = z
  .string()
  .trim()
  .max(2048, '头像地址过长')
  .refine((value) => {
    if (value === '') return true
    try {
      const url = new URL(value)
      return (
        (url.protocol === 'http:' || url.protocol === 'https:') &&
        url.hostname !== '' &&
        url.username === '' &&
        url.password === ''
      )
    } catch {
      return false
    }
  }, '请输入有效的 http(s) 头像地址')

export const loginSchema = z.object({
  email: emailField,
  password: z.string().min(1, '请输入密码'),
})

export const registerSchema = z
  .object({
    nickname: nicknameField,
    email: emailField,
    code: codeField,
    password: passwordField,
    confirmPassword: z.string().min(1, '请再次输入密码'),
  })
  .refine((values) => values.password === values.confirmPassword, {
    path: ['confirmPassword'],
    message: '两次输入的密码不一致',
  })

export const resetPasswordSchema = z
  .object({
    email: emailField,
    code: codeField,
    password: passwordField,
    confirmPassword: z.string().min(1, '请再次输入密码'),
  })
  .refine((values) => values.password === values.confirmPassword, {
    path: ['confirmPassword'],
    message: '两次输入的密码不一致',
  })

export const profileSchema = z.object({
  nickname: nicknameField,
  avatarUrl: avatarUrlField,
})

export const changePasswordSchema = z
  .object({
    oldPassword: z.string().min(1, '请输入当前密码'),
    newPassword: passwordField,
    confirmPassword: z.string().min(1, '请再次输入新密码'),
  })
  .refine((values) => values.newPassword === values.confirmPassword, {
    path: ['confirmPassword'],
    message: '两次输入的新密码不一致',
  })
  .refine((values) => values.newPassword !== values.oldPassword, {
    path: ['newPassword'],
    message: '新密码不能与当前密码相同',
  })

export type LoginValues = z.infer<typeof loginSchema>
export type RegisterValues = z.infer<typeof registerSchema>
export type ResetPasswordValues = z.infer<typeof resetPasswordSchema>
export type ProfileValues = z.infer<typeof profileSchema>
export type ChangePasswordValues = z.infer<typeof changePasswordSchema>
