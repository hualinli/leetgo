import { describe, expect, it } from 'vitest'
import {
  changePasswordSchema,
  loginSchema,
  profileSchema,
  registerSchema,
} from './validation'

describe('loginSchema', () => {
  it('trims and normalizes the email', () => {
    const result = loginSchema.parse({
      email: '  Ada@Example.COM ',
      password: 'correct horse',
    })
    expect(result.email).toBe('ada@example.com')
  })

  it('rejects malformed emails and empty passwords', () => {
    const result = loginSchema.safeParse({
      email: 'not-an-email',
      password: '',
    })
    expect(result.success).toBe(false)
    if (result.success) return
    const paths = result.error.issues.map((issue) => issue.path[0])
    expect(paths).toContain('email')
    expect(paths).toContain('password')
  })
})

describe('registerSchema', () => {
  const valid = {
    nickname: 'Ada',
    email: 'ada@example.com',
    code: '123456',
    password: 'correct horse',
    confirmPassword: 'correct horse',
  }

  it('accepts a complete registration', () => {
    expect(registerSchema.safeParse(valid).success).toBe(true)
  })

  it('rejects password mismatches on the confirm field', () => {
    const result = registerSchema.safeParse({
      ...valid,
      confirmPassword: 'battery staple',
    })
    expect(result.success).toBe(false)
    if (result.success) return
    expect(result.error.issues[0]).toMatchObject({
      path: ['confirmPassword'],
      message: '两次输入的密码不一致',
    })
  })

  it('requires a six digit code and an eight character password', () => {
    const result = registerSchema.safeParse({
      ...valid,
      code: '12345',
      password: 'short',
      confirmPassword: 'short',
    })
    expect(result.success).toBe(false)
    if (result.success) return
    const paths = result.error.issues.map((issue) => issue.path[0])
    expect(paths).toContain('code')
    expect(paths).toContain('password')
  })

  it('rejects passwords longer than bcrypt’s 72 byte limit', () => {
    const password = '密'.repeat(30)
    const result = registerSchema.safeParse({
      ...valid,
      password,
      confirmPassword: password,
    })
    expect(result.success).toBe(false)
    if (result.success) return
    expect(
      result.error.issues.some((issue) =>
        String(issue.message).includes('72 字节'),
      ),
    ).toBe(true)
  })
})

describe('profileSchema', () => {
  const valid = { nickname: 'Ada', avatarUrl: 'https://example.com/ada.png' }

  it('accepts an http(s) avatar URL', () => {
    expect(profileSchema.safeParse(valid).success).toBe(true)
  })

  it('rejects URLs that Go net/url cannot parse', () => {
    for (const avatarUrl of [
      'https://example.com/100%',
      'https://example.com\\@evil.com/x',
    ]) {
      const result = profileSchema.safeParse({ ...valid, avatarUrl })
      expect(result.success, avatarUrl).toBe(false)
      if (result.success) continue
      expect(result.error.issues[0]).toMatchObject({
        path: ['avatarUrl'],
        message: '请输入有效的 http(s) 头像地址',
      })
    }
  })

  it('counts the avatar URL limit in UTF-8 bytes', () => {
    const avatarUrl = `https://example.com/${'头'.repeat(700)}`
    const result = profileSchema.safeParse({ ...valid, avatarUrl })
    expect(result.success).toBe(false)
    if (result.success) return
    expect(result.error.issues[0]).toMatchObject({
      path: ['avatarUrl'],
      message: '头像地址过长',
    })
  })
})

describe('changePasswordSchema', () => {
  const valid = {
    oldPassword: 'old-password',
    newPassword: 'new-password',
    confirmPassword: 'new-password',
  }

  it('accepts a new password', () => {
    expect(changePasswordSchema.safeParse(valid).success).toBe(true)
  })

  it('rejects a new password equal to the current one', () => {
    const result = changePasswordSchema.safeParse({
      ...valid,
      newPassword: 'old-password',
      confirmPassword: 'old-password',
    })
    expect(result.success).toBe(false)
    if (result.success) return
    expect(result.error.issues[0]).toMatchObject({
      path: ['newPassword'],
      message: '新密码不能与当前密码相同',
    })
  })

  it('uses the shared confirmation message', () => {
    const result = changePasswordSchema.safeParse({
      ...valid,
      confirmPassword: 'different-password',
    })
    expect(result.success).toBe(false)
    if (result.success) return
    expect(result.error.issues[0]).toMatchObject({
      path: ['confirmPassword'],
      message: '两次输入的密码不一致',
    })
  })
})
