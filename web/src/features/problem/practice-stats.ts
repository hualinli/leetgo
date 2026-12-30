import { useQuery, type QueryClient } from '@tanstack/react-query'
import { authorizedRequest } from '../auth/session'
import type { difficultyLabels } from './difficulty'

export type ProblemDifficulty = keyof typeof difficultyLabels

export type DifficultyProgress = {
  difficulty: ProblemDifficulty
  solved?: number
  attempted?: number
  total?: number
}

export type DailyActivity = {
  date: string
  submissions?: number
  accepted?: number
}

export type TagProgress = {
  tag: string
  solved?: number
  total?: number
}

export type LanguageBreakdown = {
  language: string
  submissions?: number
  accepted?: number
}

export type VerdictBreakdown = {
  verdict: string
  submissions?: number
}

export type PracticeStats = {
  totalProblems?: number
  solvedProblems?: number
  attemptedProblems?: number
  byDifficulty?: DifficultyProgress[]
  totalSubmissions?: number
  acceptedSubmissions?: number
  activeDays?: number
  currentStreakDays?: number
  longestStreakDays?: number
  heatmapDays?: number
  dailyActivity?: DailyActivity[]
  byTag?: TagProgress[]
  byLanguage?: LanguageBreakdown[]
  byVerdict?: VerdictBreakdown[]
}

export type GetPracticeStatsResponse = {
  stats?: PracticeStats
}

export const practiceStatsKeys = {
  all: ['practice-stats'] as const,
  detail: (accountId: string, days: number) => ['practice-stats', accountId, days] as const,
}

export function getLocalTzOffsetMinutes(): number {
  const offset = -new Date().getTimezoneOffset()
  return Math.max(-720, Math.min(840, Math.trunc(offset)))
}

export function fetchPracticeStats(days = 180, signal?: AbortSignal) {
  const params = new URLSearchParams({
    days: String(days),
    tzOffsetMinutes: String(getLocalTzOffsetMinutes()),
  })
  return authorizedRequest<GetPracticeStatsResponse>(`/v1/users/me/practice-stats?${params.toString()}`, { signal })
}

export function usePracticeStats(accountId: string | undefined, days = 180) {
  return useQuery({
    queryKey: accountId ? practiceStatsKeys.detail(accountId, days) : ['practice-stats', 'guest', days],
    enabled: Boolean(accountId),
    queryFn: ({ signal }) => fetchPracticeStats(days, signal),
    staleTime: 30_000,
  })
}

export function invalidatePracticeStats(queryClient: QueryClient) {
  return queryClient.invalidateQueries({ queryKey: practiceStatsKeys.all })
}

export function formatAcceptanceRate(accepted: number, total: number): string {
  if (total <= 0) return '—'
  const pct = (accepted / total) * 100
  return `${pct.toFixed(pct === 100 || pct === 0 ? 0 : 1)}%`
}

export type HeatmapCell = {
  date: string
  submissions: number
  accepted: number
  level: 0 | 1 | 2 | 3 | 4
  inRange: boolean
}

export type HeatmapWeek = {
  cells: HeatmapCell[]
  monthLabel?: string
}

function formatDateUTC(date: Date): string {
  const y = date.getUTCFullYear()
  const m = String(date.getUTCMonth() + 1).padStart(2, '0')
  const d = String(date.getUTCDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}

function todayLocalDateUTC(): Date {
  const now = new Date()
  return new Date(Date.UTC(now.getFullYear(), now.getMonth(), now.getDate()))
}

function activityLevel(submissions: number): 0 | 1 | 2 | 3 | 4 {
  if (submissions <= 0) return 0
  if (submissions === 1) return 1
  if (submissions <= 3) return 2
  if (submissions <= 6) return 3
  return 4
}

/**
 * 将后端返回的非零日期提交明细展开为按周（周一至周日）排列的热力图网格。
 */
export function buildHeatmapWeeks(
  dailyActivity: readonly DailyActivity[] | undefined,
  heatmapDays = 180,
  endDateOverride?: string,
): HeatmapWeek[] {
  const clampedDays = Math.max(7, Math.min(365, Math.trunc(heatmapDays || 180)))
  const end = endDateOverride
    ? new Date(`${endDateOverride}T00:00:00Z`)
    : todayLocalDateUTC()
  const start = new Date(end)
  start.setUTCDate(start.getUTCDate() - clampedDays + 1)

  // 对齐到周一作为每列起点（getUTCDay(): Sun=0, Mon=1..Sat=6）
  const startDow = (start.getUTCDay() + 6) % 7
  const gridStart = new Date(start)
  gridStart.setUTCDate(gridStart.getUTCDate() - startDow)

  const endDow = (end.getUTCDay() + 6) % 7
  const gridEnd = new Date(end)
  gridEnd.setUTCDate(gridEnd.getUTCDate() + (6 - endDow))

  const byDate = new Map<string, { submissions: number; accepted: number }>()
  for (const item of dailyActivity ?? []) {
    if (!item.date) continue
    byDate.set(item.date, {
      submissions: item.submissions ?? 0,
      accepted: item.accepted ?? 0,
    })
  }

  const weeks: HeatmapWeek[] = []
  let prevMonth = -1
  const cursor = new Date(gridStart)
  while (cursor <= gridEnd) {
    const cells: HeatmapCell[] = []
    let monthLabel: string | undefined
    for (let row = 0; row < 7; row++) {
      const current = new Date(cursor)
      const dateStr = formatDateUTC(current)
      const inRange = current >= start && current <= end
      const found = inRange ? byDate.get(dateStr) : undefined
      const submissions = found?.submissions ?? 0
      const accepted = found?.accepted ?? 0
      if (inRange && monthLabel === undefined && current.getUTCMonth() !== prevMonth && (current.getUTCDate() <= 7 || prevMonth === -1)) {
        monthLabel = `${current.getUTCMonth() + 1}月`
        prevMonth = current.getUTCMonth()
      }
      cells.push({
        date: dateStr,
        submissions,
        accepted,
        level: inRange ? activityLevel(submissions) : 0,
        inRange,
      })
      cursor.setUTCDate(cursor.getUTCDate() + 1)
    }
    weeks.push({ cells, monthLabel })
  }
  return weeks
}
