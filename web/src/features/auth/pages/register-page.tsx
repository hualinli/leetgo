import { zodResolver } from '@hookform/resolvers/zod'
import { Link, useNavigate } from '@tanstack/react-router'
import { ArrowRight, LockKeyhole, Mail, UserRound } from 'lucide-react'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { toast } from 'sonner'
import { Button } from '../../../components/ui/button'
import { Field, FormAlert } from '../../../components/ui/field'
import { Input } from '../../../components/ui/input'
import { PasswordInput } from '../../../components/ui/password-input'
import { AuthLayout } from '../components/auth-layout'
import { describeAuthError } from '../errors'
import { useRegister, useSendVerificationCode } from '../queries'
import { VERIFICATION_PURPOSE_REGISTER } from '../types'
import { useCountdown } from '../use-countdown'
import { registerSchema, type RegisterValues } from '../validation'

export function RegisterPage() {
  const navigate = useNavigate()
  const registerMutation = useRegister()
  const sendCode = useSendVerificationCode()
  const { remaining, start } = useCountdown(60)
  const [formError, setFormError] = useState<string | null>(null)
  const [sendError, setSendError] = useState<string | null>(null)

  const {
    register,
    handleSubmit,
    trigger,
    getValues,
    formState: { errors },
  } = useForm<RegisterValues>({
    resolver: zodResolver(registerSchema),
    defaultValues: {
      nickname: '',
      email: '',
      code: '',
      password: '',
      confirmPassword: '',
    },
  })

  const onSendCode = async () => {
    setSendError(null)
    if (!(await trigger('email'))) return

    try {
      await sendCode.mutateAsync({
        email: getValues('email'),
        purpose: VERIFICATION_PURPOSE_REGISTER,
      })
      start()
      toast.success('验证码发送请求已提交', {
        description: '请查收邮箱，验证码 10 分钟内有效。',
      })
    } catch (error) {
      setSendError(describeAuthError(error, 'sendCode'))
    }
  }

  const onSubmit = handleSubmit(async (values) => {
    setFormError(null)
    try {
      await registerMutation.mutateAsync({
        nickname: values.nickname,
        email: values.email,
        code: values.code,
        password: values.password,
      })
      toast.success('账号创建成功', { description: '欢迎加入 LeetGo。' })
      await navigate({ to: '/', replace: true })
    } catch (error) {
      setFormError(describeAuthError(error, 'register'))
    }
  })

  const codeError = errors.code?.message ?? sendError ?? undefined

  return (
    <AuthLayout>
      <div>
        <p className="font-mono text-[10.5px] font-medium uppercase tracking-[0.22em] text-accent">
          Create account
        </p>
        <h2 className="mt-3 text-[1.75rem] font-semibold tracking-[-0.025em] text-ink">
          创建 LeetGo 账号
        </h2>
        <p className="mt-2 text-sm leading-6 text-muted">
          验证邮箱后即可登录，开始记录你的每一次通过。
        </p>
      </div>

      <form
        className="mt-7 space-y-4"
        onSubmit={onSubmit}
        noValidate
        aria-label="注册表单"
      >
        {formError ? <FormAlert>{formError}</FormAlert> : null}

        <Field
          label="昵称"
          htmlFor="register-nickname"
          error={errors.nickname?.message}
        >
          <div className="relative">
            <UserRound
              className="pointer-events-none absolute left-3.5 top-1/2 size-4 -translate-y-1/2 text-muted/50"
              aria-hidden="true"
            />
            <Input
              id="register-nickname"
              autoComplete="nickname"
              placeholder="给自己取个名字"
              maxLength={100}
              className="pl-10"
              aria-invalid={errors.nickname ? true : undefined}
              aria-describedby={
                errors.nickname ? 'register-nickname-error' : undefined
              }
              {...register('nickname')}
            />
          </div>
        </Field>

        <Field
          label="邮箱"
          htmlFor="register-email"
          error={errors.email?.message}
        >
          <div className="relative">
            <Mail
              className="pointer-events-none absolute left-3.5 top-1/2 size-4 -translate-y-1/2 text-muted/50"
              aria-hidden="true"
            />
            <Input
              id="register-email"
              type="email"
              autoComplete="email"
              placeholder="you@example.com"
              className="pl-10"
              aria-invalid={errors.email ? true : undefined}
              aria-describedby={
                errors.email ? 'register-email-error' : undefined
              }
              {...register('email')}
            />
          </div>
        </Field>

        <Field
          label="验证码"
          htmlFor="register-code"
          error={codeError}
          hint="验证码 10 分钟内有效。"
        >
          <div className="flex gap-2">
            <Input
              id="register-code"
              inputMode="numeric"
              autoComplete="one-time-code"
              placeholder="6 位数字"
              maxLength={6}
              className="flex-1 font-mono tracking-[0.22em]"
              aria-invalid={codeError ? true : undefined}
              aria-describedby={
                codeError ? 'register-code-error' : 'register-code-hint'
              }
              {...register('code')}
            />
            <Button
              variant="secondary"
              className="shrink-0 tabular-nums"
              onClick={onSendCode}
              disabled={remaining > 0 || sendCode.isPending}
              loading={sendCode.isPending}
            >
              {remaining > 0 ? `${remaining}s 后重发` : '获取验证码'}
            </Button>
          </div>
        </Field>

        <Field
          label="密码"
          htmlFor="register-password"
          error={errors.password?.message}
          hint="至少 8 位，最多 72 字节。建议混合字母、数字和符号。"
        >
          <div className="relative">
            <LockKeyhole
              className="pointer-events-none absolute left-3.5 top-1/2 z-10 size-4 -translate-y-1/2 text-muted/50"
              aria-hidden="true"
            />
            <PasswordInput
              id="register-password"
              autoComplete="new-password"
              placeholder="设置登录密码"
              className="pl-10"
              aria-invalid={errors.password ? true : undefined}
              aria-describedby={
                errors.password
                  ? 'register-password-error'
                  : 'register-password-hint'
              }
              {...register('password')}
            />
          </div>
        </Field>

        <Field
          label="确认密码"
          htmlFor="register-confirm-password"
          error={errors.confirmPassword?.message}
        >
          <div className="relative">
            <LockKeyhole
              className="pointer-events-none absolute left-3.5 top-1/2 z-10 size-4 -translate-y-1/2 text-muted/50"
              aria-hidden="true"
            />
            <PasswordInput
              id="register-confirm-password"
              autoComplete="new-password"
              placeholder="再次输入密码"
              className="pl-10"
              aria-invalid={errors.confirmPassword ? true : undefined}
              aria-describedby={
                errors.confirmPassword
                  ? 'register-confirm-password-error'
                  : undefined
              }
              {...register('confirmPassword')}
            />
          </div>
        </Field>

        <div className="pt-1">
          <Button
            type="submit"
            size="lg"
            className="w-full"
            loading={registerMutation.isPending}
          >
            创建账号
            {registerMutation.isPending ? null : (
              <ArrowRight className="size-4" aria-hidden="true" />
            )}
          </Button>
        </div>
      </form>

      <p className="mt-6 text-center text-sm text-muted">
        已经有账号？{' '}
        <Link
          to="/login"
          className="font-medium text-ink underline decoration-line-strong decoration-1 underline-offset-4 transition-colors hover:text-accent hover:decoration-accent"
        >
          直接登录
        </Link>
      </p>
    </AuthLayout>
  )
}
