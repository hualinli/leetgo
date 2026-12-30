import { Link, Navigate, useNavigate } from '@tanstack/react-router'
import { toast } from 'sonner'
import { AppHeader } from '../../../components/app-header'
import { Card } from '../../../components/ui/card'
import { displayName } from '../../../lib/utils'
import { useLogout, useSession } from '../../auth/queries'
import { PasswordSection } from '../components/password-section'
import { PracticeStatsDashboard } from '../components/practice-stats-dashboard'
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

      <main className="relative mx-auto max-w-6xl px-4 py-10 sm:px-8 lg:py-14">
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

        <PracticeStatsDashboard accountId={user.id} />

        <div className="mt-9 grid gap-5 lg:grid-cols-5">
          <Card className="p-6 sm:p-7 lg:col-span-3">
            <ProfileSection user={user} />
          </Card>

          <SessionCard loggingOut={logout.isPending} onLogout={onLogout} />
        </div>

        <div className="mt-5">
          <PasswordSection />
        </div>
      </main>
    </div>
  )
}
