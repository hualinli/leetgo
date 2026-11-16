import { zodResolver } from '@hookform/resolvers/zod'
import { Link, useNavigate } from '@tanstack/react-router'
import { ArrowRight, LockKeyhole, Mail } from 'lucide-react'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { toast } from 'sonner'
import { Button } from '../../../components/ui/button'
import { Field, FormAlert } from '../../../components/ui/field'
import { Input } from '../../../components/ui/input'
import { PasswordInput } from '../../../components/ui/password-input'
import { AuthLayout } from '../components/auth-layout'
import { describeAuthError } from '../errors'
import { useResetPassword, useSendVerificationCode } from '../queries'
import { VERIFICATION_PURPOSE_RESET_PASSWORD } from '../types'
import { useCountdown } from '../use-countdown'
import {
  resetPasswordSchema,
  type ResetPasswordValues,
} from '../validation'

export function ResetPasswordPage() {
  const navigate = useNavigate()
  const resetPassword = useResetPassword()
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
  } = useForm<ResetPasswordValues>({
    resolver: zodResolver(resetPasswordSchema),
    defaultValues: {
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
        purpose: VERIFICATION_PURPOSE_RESET_PASSWORD,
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
      await resetPassword.mutateAsync({
        email: values.email,
        code: values.code,
        password: values.password,
      })
      toast.success('密码已重置', { description: '请使用新密码登录。' })
      await navigate({ to: '/login', replace: true })
    } catch (error) {
      setFormError(describeAuthError(error, 'resetPassword'))
    }
  })

  const codeError = errors.code?.message ?? sendError ?? undefined

  return (
    <AuthLayout>
      <div>
        <p className="font-mono text-[10.5px] font-medium uppercase tracking-[0.22em] text-accent">
          Reset password
        </p>
        <h2 className="mt-3 text-[1.75rem] font-semibold tracking-[-0.025em] text-ink">
          重置密码
        </h2>
        <p className="mt-2 text-sm leading-6 text-muted">
          验证邮箱后设置新密码，验证码 10 分钟内有效。
        </p>
      </div>

      <form
        className="mt-7 space-y-4"
        onSubmit={onSubmit}
        noValidate
        aria-label="重置密码表单"
      >
        {formError ? <FormAlert>{formError}</FormAlert> : null}

        <Field
          label="邮箱"
          htmlFor="reset-email"
          error={errors.email?.message}
        >
          <div className="relative">
            <Mail
              className="pointer-events-none absolute left-3.5 top-1/2 size-4 -translate-y-1/2 text-muted/50"
              aria-hidden="true"
            />
            <Input
              id="reset-email"
              type="email"
              autoComplete="email"
              placeholder="you@example.com"
              className="pl-10"
              aria-invalid={errors.email ? true : undefined}
              aria-describedby={
                errors.email ? 'reset-email-error' : undefined
              }
              {...register('email')}
            />
          </div>
        </Field>

        <Field
          label="验证码"
          htmlFor="reset-code"
          error={codeError}
          hint="验证码 10 分钟内有效。"
        >
          <div className="flex gap-2">
            <Input
              id="reset-code"
              inputMode="numeric"
              autoComplete="one-time-code"
              placeholder="6 位数字"
              maxLength={6}
              className="flex-1 font-mono tracking-[0.22em]"
              aria-invalid={codeError ? true : undefined}
              aria-describedby={
                codeError ? 'reset-code-error' : 'reset-code-hint'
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
          label="新密码"
          htmlFor="reset-password"
          error={errors.password?.message}
          hint="至少 8 位，最多 72 字节。"
        >
          <div className="relative">
            <LockKeyhole
              className="pointer-events-none absolute left-3.5 top-1/2 z-10 size-4 -translate-y-1/2 text-muted/50"
              aria-hidden="true"
            />
            <PasswordInput
              id="reset-password"
              autoComplete="new-password"
              placeholder="设置新密码"
              className="pl-10"
              aria-invalid={errors.password ? true : undefined}
              aria-describedby={
                errors.password
                  ? 'reset-password-error'
                  : 'reset-password-hint'
              }
              {...register('password')}
            />
          </div>
        </Field>

        <Field
          label="确认新密码"
          htmlFor="reset-confirm-password"
          error={errors.confirmPassword?.message}
        >
          <div className="relative">
            <LockKeyhole
              className="pointer-events-none absolute left-3.5 top-1/2 z-10 size-4 -translate-y-1/2 text-muted/50"
              aria-hidden="true"
            />
            <PasswordInput
              id="reset-confirm-password"
              autoComplete="new-password"
              placeholder="再次输入新密码"
              className="pl-10"
              aria-invalid={errors.confirmPassword ? true : undefined}
              aria-describedby={
                errors.confirmPassword
                  ? 'reset-confirm-password-error'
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
            loading={resetPassword.isPending}
          >
            重置密码
            {resetPassword.isPending ? null : (
              <ArrowRight className="size-4" aria-hidden="true" />
            )}
          </Button>
        </div>
      </form>

      <p className="mt-6 text-center text-sm text-muted">
        想起密码了？{' '}
        <Link
          to="/login"
          className="font-medium text-ink underline decoration-line-strong decoration-1 underline-offset-4 transition-colors hover:text-accent hover:decoration-accent"
        >
          返回登录
        </Link>
      </p>
    </AuthLayout>
  )
}
