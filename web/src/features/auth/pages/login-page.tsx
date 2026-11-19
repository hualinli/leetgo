import { zodResolver } from '@hookform/resolvers/zod'
import { Link, useNavigate, useSearch } from '@tanstack/react-router'
import { ArrowRight, LockKeyhole, Mail } from 'lucide-react'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { toast } from 'sonner'
import { Field, FormAlert } from '../../../components/ui/field'
import { Input } from '../../../components/ui/input'
import { PasswordInput } from '../../../components/ui/password-input'
import { Button } from '../../../components/ui/button'
import { safeRedirect } from '../../../lib/utils'
import { AuthLayout } from '../components/auth-layout'
import { describeAuthError } from '../errors'
import { useLogin } from '../queries'
import { loginSchema, type LoginValues } from '../validation'

export function LoginPage() {
  const navigate = useNavigate()
  const { redirect } = useSearch({ from: '/login' })
  const login = useLogin()
  const [formError, setFormError] = useState<string | null>(null)

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<LoginValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: { email: '', password: '' },
  })

  const onSubmit = handleSubmit(async (values) => {
    setFormError(null)
    try {
      const redirectTo = await login.mutateAsync(values)
      toast.success('登录成功', { description: '欢迎回到 LeetGo。' })
      await navigate({ href: redirectTo ?? safeRedirect(redirect), replace: true })
    } catch (error) {
      setFormError(describeAuthError(error, 'login'))
    }
  })

  return (
    <AuthLayout>
      <div>
        <p className="font-mono text-[10.5px] font-medium uppercase tracking-[0.22em] text-accent">
          Welcome back
        </p>
        <h2 className="mt-3 text-[1.75rem] font-semibold tracking-[-0.025em] text-ink">
          登录 LeetGo
        </h2>
        <p className="mt-2 text-sm leading-6 text-muted">
          继续你的算法训练，从上次停下的地方开始。
        </p>
      </div>

      <form
        className="mt-7 space-y-5"
        onSubmit={onSubmit}
        noValidate
        aria-label="登录表单"
      >
        {formError ? <FormAlert>{formError}</FormAlert> : null}

        <Field label="邮箱" htmlFor="login-email" error={errors.email?.message}>
          <div className="relative">
            <Mail
              className="pointer-events-none absolute left-3.5 top-1/2 size-4 -translate-y-1/2 text-muted/50"
              aria-hidden="true"
            />
            <Input
              id="login-email"
              type="email"
              autoComplete="email"
              placeholder="you@example.com"
              className="pl-10"
              aria-invalid={errors.email ? true : undefined}
              aria-describedby={
                errors.email ? 'login-email-error' : undefined
              }
              {...register('email')}
            />
          </div>
        </Field>

        <Field
          label="密码"
          htmlFor="login-password"
          error={errors.password?.message}
          action={
            <Link
              to="/forgot-password"
              className="text-xs font-medium text-muted transition-colors hover:text-accent"
            >
              忘记密码？
            </Link>
          }
        >
          <div className="relative">
            <LockKeyhole
              className="pointer-events-none absolute left-3.5 top-1/2 z-10 size-4 -translate-y-1/2 text-muted/50"
              aria-hidden="true"
            />
            <PasswordInput
              id="login-password"
              autoComplete="current-password"
              placeholder="输入你的密码"
              className="pl-10"
              aria-invalid={errors.password ? true : undefined}
              aria-describedby={
                errors.password ? 'login-password-error' : undefined
              }
              {...register('password')}
            />
          </div>
        </Field>

        <Button
          type="submit"
          size="lg"
          className="w-full"
          loading={isSubmitting}
        >
          登录
          {isSubmitting ? null : (
            <ArrowRight className="size-4" aria-hidden="true" />
          )}
        </Button>
      </form>

      <p className="mt-6 text-center text-sm text-muted">
        还没有账号？{' '}
        <Link
          to="/register"
          className="font-medium text-ink underline decoration-line-strong decoration-1 underline-offset-4 transition-colors hover:text-accent hover:decoration-accent"
        >
          创建一个
        </Link>
      </p>

      <p className="mt-6 border-t border-dashed border-line pt-4 text-center text-[11px] leading-5 text-muted/60">
        <Link to="/problems" search={{}} className="font-medium text-accent hover:underline">
          先浏览题库
        </Link>
      </p>
    </AuthLayout>
  )
}
