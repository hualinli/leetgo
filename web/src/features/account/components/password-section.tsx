import { zodResolver } from '@hookform/resolvers/zod'
import { useNavigate } from '@tanstack/react-router'
import { ShieldCheck } from 'lucide-react'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { toast } from 'sonner'
import { Button } from '../../../components/ui/button'
import { Card } from '../../../components/ui/card'
import { Field, FormAlert } from '../../../components/ui/field'
import { PasswordInput } from '../../../components/ui/password-input'
import { describeAuthError } from '../../auth/errors'
import { useChangePassword } from '../../auth/queries'
import {
  changePasswordSchema,
  type ChangePasswordValues,
} from '../../auth/validation'

export function PasswordSection() {
  const changePassword = useChangePassword()
  const navigate = useNavigate()
  const [formError, setFormError] = useState<string | null>(null)
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<ChangePasswordValues>({
    resolver: zodResolver(changePasswordSchema),
    defaultValues: {
      oldPassword: '',
      newPassword: '',
      confirmPassword: '',
    },
  })

  const onSubmit = handleSubmit(async (values) => {
    setFormError(null)
    try {
      await changePassword.mutateAsync({
        oldPassword: values.oldPassword,
        newPassword: values.newPassword,
      })
      // 服务端撤销刷新会话后，useChangePassword 会清理当前标签页的会话与缓存。
      toast.success('密码已更新', { description: '请使用新密码重新登录。' })
      await navigate({ to: '/', search: { login: true }, replace: true })
    } catch (error) {
      setFormError(describeAuthError(error))
    }
  })

  return (
    <Card className="p-6 sm:p-7">
      <div className="flex items-center gap-2.5">
        <ShieldCheck className="size-4 text-accent" aria-hidden="true" />
        <h2 className="text-lg font-medium tracking-[-0.01em] text-ink">
          修改密码
        </h2>
      </div>
      <p className="mt-2 text-sm leading-6 text-muted">
        更新密码后，其他设备需要重新登录，当前会话也会退出。
      </p>

      <form
        className="mt-5 grid gap-4 sm:grid-cols-3"
        onSubmit={onSubmit}
        noValidate
        aria-label="修改密码表单"
      >
        {formError ? (
          <div className="sm:col-span-3">
            <FormAlert>{formError}</FormAlert>
          </div>
        ) : null}

        <Field
          label="当前密码"
          htmlFor="change-old-password"
          error={errors.oldPassword?.message}
        >
          <PasswordInput
            id="change-old-password"
            autoComplete="current-password"
            placeholder="当前密码"
            aria-invalid={errors.oldPassword ? true : undefined}
            aria-describedby={
              errors.oldPassword ? 'change-old-password-error' : undefined
            }
            {...register('oldPassword')}
          />
        </Field>

        <Field
          label="新密码"
          htmlFor="change-new-password"
          error={errors.newPassword?.message}
        >
          <PasswordInput
            id="change-new-password"
            autoComplete="new-password"
            placeholder="至少 8 位"
            aria-invalid={errors.newPassword ? true : undefined}
            aria-describedby={
              errors.newPassword ? 'change-new-password-error' : undefined
            }
            {...register('newPassword')}
          />
        </Field>

        <Field
          label="确认新密码"
          htmlFor="change-confirm-password"
          error={errors.confirmPassword?.message}
        >
          <PasswordInput
            id="change-confirm-password"
            autoComplete="new-password"
            placeholder="再次输入新密码"
            aria-invalid={errors.confirmPassword ? true : undefined}
            aria-describedby={
              errors.confirmPassword
                ? 'change-confirm-password-error'
                : undefined
            }
            {...register('confirmPassword')}
          />
        </Field>

        <div className="sm:col-span-3">
          <Button type="submit" loading={changePassword.isPending}>
            <ShieldCheck className="size-4" aria-hidden="true" />
            更新密码
          </Button>
        </div>
      </form>
    </Card>
  )
}
