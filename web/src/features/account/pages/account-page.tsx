import { Link, Navigate, useNavigate } from '@tanstack/react-router'
import { Construction, LogOut } from 'lucide-react'
import { toast } from 'sonner'
import { Brand } from '../../../components/brand'
import { Avatar } from '../../../components/ui/avatar'
import { Button } from '../../../components/ui/button'
import { Card } from '../../../components/ui/card'
import { displayName } from '../../../lib/utils'
import { useLogout, useSession } from '../../auth/queries'
import { PasswordSection } from '../components/password-section'
import { ProfileSection } from '../components/profile-section'
import { SessionCard } from '../components/session-card'

export function AccountPage() {
  const session = useSession()
  const logout = useLogout()
  const navigate = useNavigate()

  const user = session.data

  if (!user) {
    return <Navigate to="/" replace />
  }

  const name = displayName(user.nickname, user.email)

  const onLogout = async () => {
    await logout.mutateAsync()
    toast.success('已退出登录')
    await navigate({ to: '/', replace: true })
  }

  return (
    <div className="relative min-h-dvh">
      <header className="sticky top-0 z-20 border-b border-line bg-panel">
        <div className="relative mx-auto flex h-16 max-w-5xl items-center justify-between gap-4 px-5 sm:px-8">
          <Link
            to="/"
            className="rounded-lg"
            aria-label="LeetGo 题库首页"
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
        <section>
          <h1 className="text-3xl font-semibold tracking-[-0.03em] text-ink sm:text-4xl">
            你好，{name}
          </h1>
          <Link
            to="/"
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

          <SessionCard loggingOut={logout.isPending} onLogout={onLogout} />
        </div>

        <div className="mt-5">
          <PasswordSection />
        </div>

        <footer className="mt-10 flex flex-col items-start justify-between gap-2 border-t border-line pt-5 text-[11px] text-muted sm:flex-row sm:items-center sm:gap-3">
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
