import { KeyRound, LogOut, MonitorSmartphone, RefreshCw } from 'lucide-react'
import type { ReactNode } from 'react'
import { Button } from '../../../components/ui/button'
import { Card } from '../../../components/ui/card'

export function SessionCard({
  loggingOut,
  onLogout,
}: {
  loggingOut: boolean
  onLogout: () => void
}) {
  return (
    <Card className="flex flex-col p-6 lg:col-span-2">
      <div className="flex items-center justify-between gap-3">
        <p className="font-mono text-[10px] uppercase tracking-[0.2em] text-muted">
          Session
        </p>
        <span className="inline-flex items-center gap-2 rounded-full border border-accent-line bg-accent-soft px-2.5 py-1 text-[11px] text-accent">
          <span className="size-1.5 rounded-full bg-accent" aria-hidden="true" />
          已登录
        </span>
      </div>

      <ul className="mt-6 space-y-4 text-[13px] leading-5 text-muted">
        <SessionNote icon={<KeyRound className="size-4" />}>
          <span className="text-ink">访问令牌</span>{' '}
          15 分钟后过期，请求前自动续期。
        </SessionNote>
        <SessionNote icon={<RefreshCw className="size-4" />}>
          <span className="text-ink">刷新令牌</span>{' '}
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
          loading={loggingOut}
        >
          <LogOut className="size-4" aria-hidden="true" />
          退出登录
        </Button>
      </div>
    </Card>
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
      <span className="mt-0.5 shrink-0 text-muted">{icon}</span>
      <span>{children}</span>
    </li>
  )
}
