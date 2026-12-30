import { Link } from '@tanstack/react-router'
import { CalendarDays, CheckCircle2, Flame, RotateCcw, Target } from 'lucide-react'
import { useMemo, useState } from 'react'
import { Button } from '../../../components/ui/button'
import { Card } from '../../../components/ui/card'
import { cn } from '../../../lib/utils'
import { difficultyLabels } from '../../problem/difficulty'
import {
  buildHeatmapWeeks,
  formatAcceptanceRate,
  usePracticeStats,
  type HeatmapCell,
} from '../../problem/practice-stats'
import { submissionLanguageLabels, submissionVerdictLabels } from '../../problem/submission'

const HEATMAP_LEVEL_CLASSES: Record<HeatmapCell['level'], string> = {
  0: 'bg-elevated',
  1: 'bg-[var(--grass-4)]',
  2: 'bg-[var(--grass-6)]',
  3: 'bg-[var(--grass-9)]',
  4: 'bg-[var(--grass-11)]',
}

const DIFFICULTY_BAR_CLASSES = {
  DIFFICULTY_EASY: 'bg-accent',
  DIFFICULTY_MEDIUM: 'bg-[var(--amber-9)]',
  DIFFICULTY_HARD: 'bg-[var(--red-9)]',
} as const

const VERDICT_BAR_CLASSES: Record<string, string> = {
  AC: 'bg-accent',
  WA: 'bg-[var(--red-9)]',
  TLE: 'bg-[var(--amber-9)]',
  MLE: 'bg-[var(--amber-10)]',
  OLE: 'bg-[var(--amber-11)]',
  RE: 'bg-[var(--red-10)]',
  CE: 'bg-line-strong',
}

const INITIAL_TAG_COUNT = 12

export function PracticeStatsDashboard({ accountId }: { accountId: string }) {
  const query = usePracticeStats(accountId, 180)
  const [hoveredCell, setHoveredCell] = useState<HeatmapCell | null>(null)
  const [showAllTags, setShowAllTags] = useState(false)

  const stats = query.data?.stats
  const weeks = useMemo(
    () => buildHeatmapWeeks(stats?.dailyActivity, stats?.heatmapDays ?? 180),
    [stats?.dailyActivity, stats?.heatmapDays],
  )

  if (query.isPending) {
    return (
      <section id="practice-stats" aria-label="刷题统计看板" className="mt-8 space-y-4">
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
          {Array.from({ length: 4 }, (_, idx) => (
            <Card key={idx} className="p-5">
              <div className="h-4 w-20 animate-pulse rounded bg-elevated" />
              <div className="mt-3 h-7 w-28 animate-pulse rounded bg-elevated" />
            </Card>
          ))}
        </div>
        <Card className="h-44 animate-pulse p-6" />
      </section>
    )
  }

  if (query.isError || !stats) {
    return (
      <section id="practice-stats" aria-label="刷题统计看板" className="mt-8">
        <Card className="flex flex-wrap items-center justify-between gap-3 p-6">
          <p className="text-sm text-muted">暂时无法加载个人刷题统计，请稍后重试。</p>
          <Button type="button" variant="secondary" size="sm" onClick={() => { void query.refetch() }}>
            <RotateCcw className="size-3.5" aria-hidden="true" />
            重试
          </Button>
        </Card>
      </section>
    )
  }

  const solved = stats.solvedProblems ?? 0
  const totalProblems = stats.totalProblems ?? 0
  const attempted = stats.attemptedProblems ?? 0
  const totalSubmissions = stats.totalSubmissions ?? 0
  const acceptedSubmissions = stats.acceptedSubmissions ?? 0
  const activeDays = stats.activeDays ?? 0
  const currentStreak = stats.currentStreakDays ?? 0
  const longestStreak = stats.longestStreakDays ?? 0
  const heatmapDays = stats.heatmapDays ?? 180
  const byDifficulty = stats.byDifficulty ?? []
  const byLanguage = stats.byLanguage ?? []
  const byVerdict = stats.byVerdict ?? []
  const byTag = stats.byTag ?? []
  const visibleTags = showAllTags ? byTag : byTag.slice(0, INITIAL_TAG_COUNT)

  return (
    <section id="practice-stats" aria-label="刷题统计看板" className="mt-8 space-y-5">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <h2 className="text-lg font-semibold tracking-tight text-ink">刷题统计看板</h2>
        <span className="text-xs text-muted">统计口径：已发布题库与已判题提交（排除系统故障）</span>
      </div>

      {/* KPI 概览卡片 */}
      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <Card className="p-5">
          <div className="flex items-center justify-between text-xs font-medium text-muted">
            <span>已通过题目</span>
            <CheckCircle2 className="size-4 text-accent" aria-hidden="true" />
          </div>
          <p className="mt-2 font-mono text-2xl font-semibold text-ink tabular-nums">
            {solved}
            <span className="text-sm font-normal text-muted"> / {totalProblems}</span>
          </p>
          <p className="mt-1 text-xs text-muted tabular-nums">尝试中 {attempted} 题</p>
        </Card>

        <Card className="p-5">
          <div className="flex items-center justify-between text-xs font-medium text-muted">
            <span>提交通过率</span>
            <Target className="size-4 text-accent" aria-hidden="true" />
          </div>
          <p className="mt-2 font-mono text-2xl font-semibold text-ink tabular-nums">
            {formatAcceptanceRate(acceptedSubmissions, totalSubmissions)}
          </p>
          <p className="mt-1 text-xs text-muted tabular-nums">
            {acceptedSubmissions} / {totalSubmissions} 次通过
          </p>
        </Card>

        <Card className="p-5">
          <div className="flex items-center justify-between text-xs font-medium text-muted">
            <span>当前连续刷题</span>
            <Flame className={cn('size-4', currentStreak > 0 ? 'text-warning' : 'text-muted')} aria-hidden="true" />
          </div>
          <p className="mt-2 font-mono text-2xl font-semibold text-ink tabular-nums">
            {currentStreak} <span className="text-sm font-normal text-muted">天</span>
          </p>
          <p className="mt-1 text-xs text-muted tabular-nums">历史最长 {longestStreak} 天</p>
        </Card>

        <Card className="p-5">
          <div className="flex items-center justify-between text-xs font-medium text-muted">
            <span>累计活跃天数</span>
            <CalendarDays className="size-4 text-accent" aria-hidden="true" />
          </div>
          <p className="mt-2 font-mono text-2xl font-semibold text-ink tabular-nums">
            {activeDays} <span className="text-sm font-normal text-muted">天</span>
          </p>
          <p className="mt-1 text-xs text-muted tabular-nums">下方展示近 {heatmapDays} 天热力图</p>
        </Card>
      </div>

      {/* 每日提交热力图 */}
      <Card className="p-5 sm:p-6">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h3 className="text-sm font-semibold text-ink">近 {heatmapDays} 天提交热力图</h3>
            <p className="mt-0.5 text-xs text-muted">
              {hoveredCell
                ? `${hoveredCell.date}：${hoveredCell.submissions} 次提交（${hoveredCell.accepted} 次通过）`
                : '悬停或聚焦任意日期格子查看当日提交详情'}
            </p>
          </div>
          <div className="flex items-center gap-1.5 text-[11px] text-muted" aria-hidden="true">
            <span>少</span>
            {([0, 1, 2, 3, 4] as const).map((lvl) => (
              <span
                key={lvl}
                className={cn('inline-block size-3 rounded-[3px] border border-line/60', HEATMAP_LEVEL_CLASSES[lvl])}
              />
            ))}
            <span>多</span>
          </div>
        </div>

        <div className="mt-4 overflow-x-auto pb-1">
          <div className="inline-flex gap-1.5">
            <div className="flex flex-col justify-between pt-5 pb-0.5 pr-1 text-[10px] text-muted" aria-hidden="true">
              <span>一</span>
              <span>三</span>
              <span>五</span>
              <span>日</span>
            </div>
            <div className="flex gap-1" role="grid" aria-label="每日提交热力图">
              {weeks.map((week, wIdx) => (
                <div key={wIdx} className="flex flex-col gap-1" role="row">
                  <span className="h-4 text-[10px] leading-4 text-muted whitespace-nowrap">
                    {week.monthLabel ?? ''}
                  </span>
                  {week.cells.map((cell) => (
                    <button
                      key={cell.date}
                      type="button"
                      disabled={!cell.inRange}
                      aria-label={
                        cell.inRange
                          ? `${cell.date}：${cell.submissions} 次提交，${cell.accepted} 次通过`
                          : undefined
                      }
                      title={
                        cell.inRange
                          ? `${cell.date} · ${cell.submissions} 次提交（${cell.accepted} 次通过）`
                          : undefined
                      }
                      onMouseEnter={() => { if (cell.inRange) setHoveredCell(cell) }}
                      onFocus={() => { if (cell.inRange) setHoveredCell(cell) }}
                      onMouseLeave={() => setHoveredCell(null)}
                      className={cn(
                        'size-3 rounded-[3px] transition-transform focus-visible:scale-125',
                        cell.inRange
                          ? cn('border border-line/50 hover:scale-125', HEATMAP_LEVEL_CLASSES[cell.level])
                          : 'opacity-0 pointer-events-none',
                      )}
                    />
                  ))}
                </div>
              ))}
            </div>
          </div>
        </div>
      </Card>

      {/* 难度分布 + 语言与裁决分布 */}
      <div className="grid gap-5 lg:grid-cols-2">
        <Card className="p-5 sm:p-6">
          <h3 className="text-sm font-semibold text-ink">难度进度</h3>
          <div className="mt-4 space-y-4">
            {byDifficulty.map((item) => {
              const itemTotal = item.total ?? 0
              const itemSolved = item.solved ?? 0
              const itemAttempted = item.attempted ?? 0
              const solvedPct = itemTotal > 0 ? Math.min(100, (itemSolved / itemTotal) * 100) : 0
              const barClass =
                DIFFICULTY_BAR_CLASSES[item.difficulty as keyof typeof DIFFICULTY_BAR_CLASSES] ?? 'bg-accent'
              return (
                <div key={item.difficulty}>
                  <div className="flex items-baseline justify-between text-xs">
                    <span className="font-medium text-ink">{difficultyLabels[item.difficulty]}</span>
                    <span className="font-mono text-muted tabular-nums">
                      <strong className="font-semibold text-ink">{itemSolved}</strong> / {itemTotal}
                      {itemAttempted > 0 && ` · 尝试中 ${itemAttempted}`}
                    </span>
                  </div>
                  <div className="mt-1.5 h-2 overflow-hidden rounded-full bg-elevated">
                    <div
                      className={cn('h-full rounded-full transition-[width] duration-300', barClass)}
                      style={{ width: `${solvedPct}%` }}
                    />
                  </div>
                </div>
              )
            })}
          </div>

          <h4 className="mt-6 text-xs font-semibold uppercase tracking-wide text-muted">语言分布</h4>
          {byLanguage.length === 0 ? (
            <p className="mt-2 text-xs text-muted">暂无已判题提交记录。</p>
          ) : (
            <div className="mt-3 space-y-2.5">
              {byLanguage.map((item) => {
                const sub = item.submissions ?? 0
                const ac = item.accepted ?? 0
                const share = totalSubmissions > 0 ? Math.round((sub / totalSubmissions) * 100) : 0
                return (
                  <div key={item.language} className="flex items-center justify-between gap-3 text-xs">
                    <span className="font-medium text-ink">
                      {submissionLanguageLabels[item.language] ?? item.language}
                    </span>
                    <span className="font-mono text-muted tabular-nums">
                      {sub} 次（占 {share}% · 通过率 {formatAcceptanceRate(ac, sub)}）
                    </span>
                  </div>
                )
              })}
            </div>
          )}
        </Card>

        <Card className="p-5 sm:p-6">
          <h3 className="text-sm font-semibold text-ink">裁决分布</h3>
          {byVerdict.length === 0 ? (
            <p className="mt-4 text-xs text-muted">完成首次提交后，这里会展示 AC / WA / TLE 等裁决占比。</p>
          ) : (
            <div className="mt-4 space-y-3">
              {byVerdict.map((item) => {
                const sub = item.submissions ?? 0
                const pct = totalSubmissions > 0 ? Math.round((sub / totalSubmissions) * 100) : 0
                const barClass = VERDICT_BAR_CLASSES[item.verdict] ?? 'bg-line-strong'
                return (
                  <div key={item.verdict}>
                    <div className="flex items-baseline justify-between text-xs">
                      <span className="font-medium text-ink">
                        <span className="font-mono">{item.verdict}</span>
                        {submissionVerdictLabels[item.verdict] ? (
                          <span className="ml-1.5 text-muted">{submissionVerdictLabels[item.verdict]}</span>
                        ) : null}
                      </span>
                      <span className="font-mono text-muted tabular-nums">
                        {sub} 次（{pct}%）
                      </span>
                    </div>
                    <div className="mt-1.5 h-2 overflow-hidden rounded-full bg-elevated">
                      <div
                        className={cn('h-full rounded-full transition-[width] duration-300', barClass)}
                        style={{ width: `${pct}%` }}
                      />
                    </div>
                  </div>
                )
              })}
            </div>
          )}
        </Card>
      </div>

      {/* 专题标签掌握度 */}
      <Card className="p-5 sm:p-6">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h3 className="text-sm font-semibold text-ink">专题标签掌握度</h3>
            <p className="mt-0.5 text-xs text-muted">点击任意标签可直接筛选对应专题题目继续练习</p>
          </div>
          {byTag.length > INITIAL_TAG_COUNT && (
            <Button
              type="button"
              variant="ghost"
              size="sm"
              onClick={() => setShowAllTags((prev) => !prev)}
            >
              {showAllTags ? '收起标签' : `展开全部 ${byTag.length} 个标签`}
            </Button>
          )}
        </div>

        {byTag.length === 0 ? (
          <p className="mt-4 text-xs text-muted">暂无题目标签数据。</p>
        ) : (
          <div className="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {visibleTags.map((item) => {
              const tTotal = item.total ?? 0
              const tSolved = item.solved ?? 0
              const pct = tTotal > 0 ? Math.min(100, Math.round((tSolved / tTotal) * 100)) : 0
              return (
                <Link
                  key={item.tag}
                  to="/"
                  search={{ tag: item.tag }}
                  className="group rounded-xl border border-line bg-canvas/60 px-3.5 py-2.5 transition-colors hover:border-accent-line hover:bg-elevated/60"
                >
                  <div className="flex items-baseline justify-between gap-2 text-xs">
                    <span className="truncate font-medium text-ink group-hover:text-accent">{item.tag}</span>
                    <span className="shrink-0 font-mono text-muted tabular-nums">
                      {tSolved}/{tTotal}
                    </span>
                  </div>
                  <div className="mt-2 h-1.5 overflow-hidden rounded-full bg-elevated">
                    <div
                      className="h-full rounded-full bg-accent transition-[width] duration-300"
                      style={{ width: `${pct}%` }}
                    />
                  </div>
                </Link>
              )
            })}
          </div>
        )}
      </Card>
    </section>
  )
}
