import { zodResolver } from '@hookform/resolvers/zod'
import { Link } from '@tanstack/react-router'
import { ArrowRight, LockKeyhole, Mail, X } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { useForm } from 'react-hook-form'
import { toast } from 'sonner'
import { Field, FormAlert } from '../../../components/ui/field'
import { Input } from '../../../components/ui/input'
import { PasswordInput } from '../../../components/ui/password-input'
import { Button } from '../../../components/ui/button'
import { describeAuthError } from '../errors'
import { useLogin } from '../queries'
import { loginSchema, type LoginValues } from '../validation'

export function LoginDialog({ onClose, onSuccess }: {
  onClose: () => void
  onSuccess: (adminDestination?: string) => Promise<void>
}) {
  const dialogRef = useRef<HTMLDialogElement>(null)
  const login = useLogin()
  const [formError, setFormError] = useState<string | null>(null)

  useEffect(() => {
    const dialog = dialogRef.current
    if (!dialog) return
    dialog.showModal()
    dialog.querySelector<HTMLInputElement>('#login-email')?.focus()
    return () => dialog.close()
  }, [])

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
      await onSuccess(redirectTo)
    } catch (error) {
      setFormError(describeAuthError(error, 'login'))
    }
  })

  return (
    <dialog
      ref={dialogRef}
      aria-labelledby="login-title"
      onCancel={(event) => {
        event.preventDefault()
        if (!isSubmitting) onClose()
      }}
      className="m-auto max-h-[calc(100dvh_-_2rem)] w-[calc(100%_-_2rem)] max-w-md overflow-y-auto rounded-2xl border border-line bg-panel p-6 text-ink shadow-xl backdrop:bg-black/30 sm:p-8"
    >
      <h2 id="login-title" className="pr-9 text-2xl font-semibold tracking-tight">登录 LeetGo</h2>
      <Button variant="ghost" size="icon" className="absolute right-4 top-4" aria-label="关闭登录" onClick={onClose} disabled={isSubmitting}>
        <X className="size-5" aria-hidden="true" />
      </Button>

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
              className="pointer-events-none absolute left-3.5 top-1/2 size-4 -translate-y-1/2 text-muted"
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
              search={{}}
              className="text-xs font-medium text-muted transition-colors hover:text-accent"
            >
              忘记密码？
            </Link>
          }
        >
          <div className="relative">
            <LockKeyhole
              className="pointer-events-none absolute left-3.5 top-1/2 z-10 size-4 -translate-y-1/2 text-muted"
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
          search={{}}
          className="font-medium text-ink underline decoration-line-strong decoration-1 underline-offset-4 transition-colors hover:text-accent hover:decoration-accent"
        >
          创建一个
        </Link>
      </p>

    </dialog>
  )
}
