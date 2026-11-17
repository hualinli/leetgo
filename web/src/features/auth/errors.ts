import { ApiError, NetworkError } from '../../lib/http'

export type AuthErrorScope =
  | 'login'
  | 'register'
  | 'sendCode'
  | 'resetPassword'
  | 'session'

export function describeAuthError(
  error: unknown,
  scope: AuthErrorScope = 'session',
): string {
  if (error instanceof NetworkError) {
    return import.meta.env.DEV
      ? '无法连接服务器，请确认 API 已启动（默认 127.0.0.1:8000）。'
      : '无法连接服务器，请稍后重试。'
  }

  if (error instanceof ApiError) {
    switch (error.reason) {
      case 'AUTH_RATE_LIMITED':
        return scope === 'sendCode'
          ? '验证码发送过于频繁，请稍后再试。'
          : '尝试过于频繁，请稍后再试。'
      case 'AUTH_EMAIL_EXISTS':
        return '该邮箱已注册，请直接登录。'
      case 'AUTH_USER_NOT_FOUND':
        return '该账号不存在。'
      case 'AUTH_INVALID_ARGUMENT':
        return '提交的信息有误，请检查后重试。'
      case 'AUTH_PASSWORD_MISMATCH':
        return '当前密码不正确。'
      case 'AUTH_PASSWORD_UNCHANGED':
        return '新密码不能与当前密码相同。'
      case 'AUTH_UNAUTHENTICATED':
        if (scope === 'login') return '邮箱或密码不正确。'
        if (scope === 'register') {
          return '验证码无效或已过期，或该邮箱已被注册。'
        }
        if (scope === 'resetPassword') return '验证码无效或已过期。'
        if (scope === 'sendCode') return '邮箱地址无效。'
        return '登录状态已失效，请重新登录。'
      default:
        break
    }

    if (error.status === 429) return '操作过于频繁，请稍后再试。'
    if (error.status >= 500) return '服务器暂时不可用，请稍后重试。'
    return error.message || '请求失败，请稍后重试。'
  }

  return '发生未知错误，请稍后重试。'
}
