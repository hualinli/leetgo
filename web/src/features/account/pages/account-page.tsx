import { Link, Navigate, useNavigate } from '@tanstack/react-router'
import { Construction } from 'lucide-react'
import { toast } from 'sonner'
import { AppHeader } from '../../../components/app-header'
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
      <AppHeader />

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
