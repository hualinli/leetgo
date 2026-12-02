import { zodResolver } from '@hookform/resolvers/zod'
import { Check, Copy, Pencil, Save, X } from 'lucide-react'
import { useEffect, useState, type ReactNode } from 'react'
import { useForm } from 'react-hook-form'
import { toast } from 'sonner'
import { Avatar } from '../../../components/ui/avatar'
import { Button } from '../../../components/ui/button'
import { Field, FormAlert } from '../../../components/ui/field'
import { Input } from '../../../components/ui/input'
import { displayName, formatDateTime } from '../../../lib/utils'
import { describeAuthError } from '../../auth/errors'
import { useUpdateProfile } from '../../auth/queries'
import type { ProfileUpdate, UserProfile } from '../../auth/types'
import { profileSchema, type ProfileValues } from '../../auth/validation'

function profileFormValues(user: UserProfile): ProfileValues {
  return { nickname: user.nickname, avatarUrl: user.avatarUrl ?? '' }
}

export function ProfileSection({ user }: { user: UserProfile }) {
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
    // 仅提交用户修改过的字段，避免并发标签页或设备覆盖彼此的资料变更。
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
            <span className="font-mono text-xs text-ink">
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
      <dd className="min-w-0 break-words text-[13px] text-ink sm:text-right">
        {children}
      </dd>
    </div>
  )
}
