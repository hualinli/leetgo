import { zodResolver } from '@hookform/resolvers/zod'
import { Link, Navigate, useNavigate } from '@tanstack/react-router'
import {
  Check,
  Construction,
  Copy,
  KeyRound,
  LogOut,
  MonitorSmartphone,
  Pencil,
  RefreshCw,
  Save,
  ShieldCheck,
  X,
} from 'lucide-react'
import { useEffect, useState, type ReactNode } from 'react'
import { useForm } from 'react-hook-form'
import { toast } from 'sonner'
import { Brand } from '../../components/brand'
import { Button } from '../../components/ui/button'
import { Card } from '../../components/ui/card'
import { Field, FormAlert } from '../../components/ui/field'
import { Input } from '../../components/ui/input'
import { PasswordInput } from '../../components/ui/password-input'
import { cn, displayName, formatDateTime, initialOf } from '../../lib/utils'
import { describeAuthError } from '../auth/errors'
import {
  useChangePassword,
  useLogout,
  useSession,
  useUpdateProfile,
} from '../auth/queries'
import type { ProfileUpdate, UserProfile } from '../auth/types'
import {
  changePasswordSchema,
  profileSchema,
  type ChangePasswordValues,
  type ProfileValues,
} from '../auth/validation'

export function AccountPage() {
  const session = useSession()
  const logout = useLogout()
  const navigate = useNavigate()

  const user = session.data

  if (!user) {
    return <Navigate to="/login" replace />
  }

  const name = displayName(user.nickname, user.email)

  const onLogout = async () => {
    await logout.mutateAsync()
    toast.success('已退出登录')
    await navigate({ to: '/login', replace: true })
  }

  return (
    <div className="relative min-h-dvh">
      <div className="pointer-events-none absolute inset-x-0 top-0 h-[420px] bg-[radial-gradient(ellipse_at_top,rgba(200,245,106,0.06),transparent_65%)]" />

      <header className="sticky top-0 z-20 border-b border-line bg-canvas/80 backdrop-blur-md">
        <div className="relative mx-auto flex h-16 max-w-5xl items-center justify-between gap-4 px-5 sm:px-8">
          <Link
            to="/"
            className="rounded-lg"
            aria-label="LeetGo 控制台首页"
          >
            <Brand />
          </Link>

          <div className="flex items-center gap-2 sm:gap-3">
            <div className="hidden text-right sm:block">
              <p className="max-w-48 truncate text-[13px] font-medium leading-tight text-ink">
                {name}
              </p>
              <p className="max-w-48 truncate text-[11px] leading-tight text-muted">
                {user.email}
              </p>
            </div>
            <Avatar
              name={name}
              src={user.avatarUrl}
              className="size-9 rounded-xl text-xs"
            />
            <Button
              variant="ghost"
              size="sm"
              onClick={onLogout}
              loading={logout.isPending}
              aria-label="退出登录"
            >
              <LogOut className="size-4" aria-hidden="true" />
              <span className="hidden sm:inline">退出</span>
            </Button>
          </div>
        </div>
      </header>

      <main className="relative mx-auto max-w-5xl px-5 py-10 sm:px-8 lg:py-14">
        <section className="animate-rise">
          <p className="font-mono text-[10.5px] font-medium uppercase tracking-[0.24em] text-accent">
            Account / 账号
          </p>
          <h1 className="mt-3 text-3xl font-semibold tracking-[-0.03em] text-ink sm:text-4xl">
            你好，{name}
          </h1>
          <p className="mt-3 max-w-xl text-sm leading-6 text-muted">
            账号已就绪。
          </p>
          <Link
            to="/problems"
            search={{}}
            className="mt-4 inline-block text-sm font-medium text-accent hover:underline"
          >
            浏览题库
          </Link>
        </section>

        <div className="mt-9 grid gap-5 lg:grid-cols-5">
          <Card className="p-6 sm:p-7 lg:col-span-3">
            <ProfileSection user={user} />
          </Card>

          <Card className="flex flex-col p-6 lg:col-span-2">
            <div className="flex items-center justify-between gap-3">
              <p className="font-mono text-[10px] uppercase tracking-[0.2em] text-muted/60">
                Session
              </p>
              <span className="inline-flex items-center gap-2 rounded-full border border-accent/25 bg-accent/[0.06] px-2.5 py-1 text-[11px] text-accent">
                <span className="relative flex size-1.5" aria-hidden="true">
                  <span className="absolute inline-flex size-full animate-ping rounded-full bg-accent opacity-60" />
                  <span className="relative inline-flex size-1.5 rounded-full bg-accent" />
                </span>
                已登录
              </span>
            </div>

            <ul className="mt-6 space-y-4 text-[13px] leading-5 text-muted">
              <SessionNote icon={<KeyRound className="size-4" />}>
                <span className="text-ink/90">访问令牌</span>{' '}
                15 分钟后过期，请求前自动续期。
              </SessionNote>
              <SessionNote icon={<RefreshCw className="size-4" />}>
                <span className="text-ink/90">刷新令牌</span>{' '}
                30 天有效，使用后自动轮换。
              </SessionNote>
              <SessionNote icon={<MonitorSmartphone className="size-4" />}>
                登录状态在标签页间共享，一处退出，其他标签页同步登出。
              </SessionNote>
            </ul>

            <div className="mt-auto pt-7">
              <Button
                variant="secondary"
                className="w-full"
                onClick={onLogout}
                loading={logout.isPending}
              >
                <LogOut className="size-4" aria-hidden="true" />
                退出登录
              </Button>
            </div>
          </Card>
        </div>

        <div className="mt-5">
          <PasswordSection />
        </div>

        <footer className="mt-10 flex flex-col items-start justify-between gap-2 border-t border-line pt-5 text-[11px] text-muted/50 sm:flex-row sm:items-center sm:gap-3">
          <span className="font-mono uppercase tracking-[0.18em]">
            LeetGo · Account
          </span>
          <span className="inline-flex items-center gap-1.5">
            <Construction className="size-3.5" aria-hidden="true" />
            提交与排行榜尚未开放
          </span>
        </footer>
      </main>
    </div>
  )
}

function profileFormValues(user: UserProfile): ProfileValues {
  return { nickname: user.nickname, avatarUrl: user.avatarUrl ?? '' }
}

function ProfileSection({ user }: { user: UserProfile }) {
  const update = useUpdateProfile()
  const [editing, setEditing] = useState(false)
  const [formError, setFormError] = useState<string | null>(null)
  const [copied, setCopied] = useState(false)
  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, dirtyFields },
  } = useForm<ProfileValues>({
    resolver: zodResolver(profileSchema),
    defaultValues: profileFormValues(user),
  })
  const name = displayName(user.nickname, user.email)

  useEffect(() => {
    if (!copied) return
    const timer = window.setTimeout(() => setCopied(false), 1600)
    return () => window.clearTimeout(timer)
  }, [copied])

  const copyId = async () => {
    try {
      await navigator.clipboard.writeText(user.id)
      setCopied(true)
      toast.success('用户 ID 已复制')
    } catch {
      toast.error('复制失败，请手动选择用户 ID')
    }
  }

  const startEditing = () => {
    setFormError(null)
    reset(profileFormValues(user))
    setEditing(true)
  }

  const onSubmit = handleSubmit(async (values) => {
    setFormError(null)
    // Send only the fields the user touched; a full patch would overwrite a
    // concurrent change made from another tab or device.
    const patch: ProfileUpdate = {}
    if (dirtyFields.nickname) patch.nickname = values.nickname
    if (dirtyFields.avatarUrl) patch.avatarUrl = values.avatarUrl
    if (patch.nickname === undefined && patch.avatarUrl === undefined) {
      setEditing(false)
      return
    }
    try {
      await update.mutateAsync(patch)
      setEditing(false)
      toast.success('资料已更新')
    } catch (error) {
      setFormError(describeAuthError(error, 'session'))
    }
  })

  return (
    <>
      <div className="flex items-center gap-4">
        <Avatar
          name={name}
          src={user.avatarUrl}
          className="size-14 rounded-2xl text-lg"
        />
        <div className="min-w-0">
          <h2 className="truncate text-lg font-medium tracking-[-0.01em] text-ink">
            {name}
          </h2>
          <p className="truncate text-[13px] text-muted">{user.email}</p>
        </div>
        {editing ? null : (
          <Button
            variant="ghost"
            size="sm"
            className="ml-auto shrink-0"
            onClick={startEditing}
          >
            <Pencil className="size-4" aria-hidden="true" />
            编辑资料
          </Button>
        )}
      </div>

      {editing ? (
        <form
          className="mt-6 space-y-4"
          onSubmit={onSubmit}
          noValidate
          aria-label="编辑资料表单"
        >
          {formError ? <FormAlert>{formError}</FormAlert> : null}

          <Field
            label="昵称"
            htmlFor="profile-nickname"
            error={errors.nickname?.message}
          >
            <Input
              id="profile-nickname"
              autoComplete="nickname"
              maxLength={100}
              aria-invalid={errors.nickname ? true : undefined}
              aria-describedby={
                errors.nickname ? 'profile-nickname-error' : undefined
              }
              {...register('nickname')}
            />
          </Field>

          <Field
            label="头像地址"
            htmlFor="profile-avatar"
            error={errors.avatarUrl?.message}
            hint="http(s) 图片地址；留空则使用昵称首字母。"
          >
            <Input
              id="profile-avatar"
              type="url"
              placeholder="https://example.com/avatar.png"
              aria-invalid={errors.avatarUrl ? true : undefined}
              aria-describedby={
                errors.avatarUrl ? 'profile-avatar-error' : undefined
              }
              {...register('avatarUrl')}
            />
          </Field>

          <div className="flex flex-wrap gap-2">
            <Button type="submit" loading={update.isPending}>
              <Save className="size-4" aria-hidden="true" />
              保存
            </Button>
            <Button
              variant="secondary"
              onClick={() => setEditing(false)}
              disabled={update.isPending}
            >
              <X className="size-4" aria-hidden="true" />
              取消
            </Button>
          </div>
        </form>
      ) : (
        <dl className="mt-7 divide-y divide-line border-t border-line">
          <DetailRow label="昵称">
            <span className="font-mono text-xs text-ink/80">
              {user.nickname || '—'}
            </span>
          </DetailRow>
          <DetailRow label="邮箱">{user.email}</DetailRow>
          <DetailRow label="用户 ID">
            <button
              type="button"
              onClick={copyId}
              title="复制用户 ID"
              className="group inline-flex max-w-full items-center gap-2 rounded-md text-left font-mono text-xs text-muted transition-colors hover:text-ink"
            >
              <span className="truncate">{user.id}</span>
              {copied ? (
                <Check
                  className="size-3.5 shrink-0 text-accent"
                  aria-hidden="true"
                />
              ) : (
                <Copy
                  className="size-3.5 shrink-0 opacity-60 transition-opacity group-hover:opacity-100"
                  aria-hidden="true"
                />
              )}
              <span className="sr-only">
                {copied ? '已复制用户 ID' : '复制用户 ID'}
              </span>
            </button>
          </DetailRow>
          <DetailRow label="注册时间">
            {formatDateTime(user.createdAt)}
          </DetailRow>
          <DetailRow label="最近更新">
            {formatDateTime(user.updatedAt)}
          </DetailRow>
        </dl>
      )}
    </>
  )
}

function PasswordSection() {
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
      // useChangePassword dropped this tab's session (and every cached
      // response) once the server revoked the refresh sessions.
      toast.success('密码已更新', { description: '请使用新密码重新登录。' })
      await navigate({ to: '/login', replace: true })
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

function DetailRow({
  label,
  children,
}: {
  label: string
  children: ReactNode
}) {
  return (
    <div className="flex flex-col gap-1 py-3.5 sm:flex-row sm:items-center sm:justify-between sm:gap-6">
      <dt className="text-xs text-muted">{label}</dt>
      <dd className="min-w-0 break-words text-[13px] text-ink/90 sm:text-right">
        {children}
      </dd>
    </div>
  )
}

function SessionNote({
  icon,
  children,
}: {
  icon: ReactNode
  children: ReactNode
}) {
  return (
    <li className="flex gap-3">
      <span className="mt-0.5 shrink-0 text-muted/70">{icon}</span>
      <span>{children}</span>
    </li>
  )
}

function Avatar({
  name,
  src,
  className,
}: {
  name: string
  src?: string
  className?: string
}) {
  const [failedSrc, setFailedSrc] = useState<string | null>(null)
  const showImage = Boolean(src) && failedSrc !== src

  if (src && showImage) {
    return (
      <img
        src={src}
        alt=""
        referrerPolicy="no-referrer"
        onError={() => setFailedSrc(src)}
        className={cn('shrink-0 border border-line object-cover', className)}
      />
    )
  }

  return (
    <span
      aria-hidden="true"
      className={cn(
        'grid shrink-0 place-items-center border border-accent/20 bg-accent/10 font-mono font-semibold uppercase text-accent',
        className,
      )}
    >
      {initialOf(name)}
    </span>
  )
}
