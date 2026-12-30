import { Link } from '@tanstack/react-router'
import { ArrowRight, Flame } from 'lucide-react'
import { cn } from '../../../lib/utils'
import { difficultyLabels } from '../difficulty'
import { formatAcceptanceRate, usePracticeStats } from '../practice-stats'

const diffPillStyles = {
  DIFFICULTY_EASY: 'bg-accent-soft text-accent',
  DIFFICULTY_MEDIUM: 'bg-warning-soft text-warning',
  DIFFICULTY_HARD: 'bg-danger-soft text-danger',
} as const

export function PracticeStatsStrip({ accountId }: { accountId?: string }) {
  const query = usePracticeStats(accountId)

  if (!accountId) return null
  if (query.isError) return null

  const stats = query.data?.stats
  if (query.isPending || !stats) {
    return (
      <section
        aria-label="个人刷题概览"
        className="mt-5 rounded-2xl border border-line bg-panel px-4 py-3.5 sm:px-6"
      >
        <div className="flex flex-wrap items-center justify-between gap-3 animate-pulse">
          <div className="h-5 w-44 rounded bg-elevated" />
          <div className="h-5 w-64 rounded bg-elevated" />
          <div className="h-5 w-28 rounded bg-elevated" />
        </div>
      </section>
    )
  }

  const solved = stats.solvedProblems ?? 0
  const total = stats.totalProblems ?? 0
  const pct = total > 0 ? Math.min(100, Math.round((solved / total) * 100)) : 0
  const accepted = stats.acceptedSubmissions ?? 0
  const totalSub = stats.totalSubmissions ?? 0
  const streak = stats.currentStreakDays ?? 0
  const byDifficulty = stats.byDifficulty ?? []

  return (
    <section
      aria-label="个人刷题概览"
      className="mt-5 rounded-2xl border border-line bg-panel px-4 py-3.5 sm:px-6"
    >
      <div className="flex flex-wrap items-center justify-between gap-x-6 gap-y-3">
        <div className="flex flex-wrap items-center gap-x-5 gap-y-2.5">
          <div className="flex items-center gap-3">
            <div>
              <p className="text-[11px] font-medium text-muted">做题进度</p>
              <p className="font-mono text-sm font-semibold text-ink tabular-nums">
                {solved}
                <span className="font-normal text-muted"> / {total}</span>
              </p>
            </div>
            <div className="h-2 w-20 overflow-hidden rounded-full bg-elevated" aria-hidden="true">
              <div
                className="h-full rounded-full bg-accent transition-[width] duration-300"
                style={{ width: `${pct}%` }}
              />
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-1.5">
            {byDifficulty.map((item) => {
              const style = diffPillStyles[item.difficulty as keyof typeof diffPillStyles]
              if (!style) return null
              return (
                <span
                  key={item.difficulty}
                  className={cn(
                    'inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-xs font-medium tabular-nums',
                    style,
                  )}
                >
                  <span>{difficultyLabels[item.difficulty]}</span>
                  <span className="font-mono">
                    {item.solved ?? 0}/{item.total ?? 0}
                  </span>
                </span>
              )
            })}
          </div>

          <div className="hidden h-5 w-px bg-line sm:block" aria-hidden="true" />

          <div className="flex items-center gap-4 text-xs">
            <div>
              <span className="text-muted">通过率 </span>
              <strong className="font-mono font-semibold text-ink tabular-nums">
                {formatAcceptanceRate(accepted, totalSub)}
              </strong>
            </div>
            <div className="inline-flex items-center gap-1">
              <Flame
                className={cn('size-3.5', streak > 0 ? 'text-warning' : 'text-muted')}
                aria-hidden="true"
              />
              <span className="text-muted">连续</span>
              <strong className="font-mono font-semibold text-ink tabular-nums">{streak} 天</strong>
            </div>
          </div>
        </div>

        <Link
          to="/account"
          className="inline-flex items-center gap-1 text-xs font-medium text-accent hover:underline"
        >
          完整统计
          <ArrowRight className="size-3.5" aria-hidden="true" />
        </Link>
      </div>
    </section>
  )
}
