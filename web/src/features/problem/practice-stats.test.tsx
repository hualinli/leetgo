import { QueryClientProvider } from '@tanstack/react-query'
import { RouterProvider, createMemoryHistory, createRouter } from '@tanstack/react-router'
import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { queryClient } from '../../lib/query-client'
import { routeTree } from '../../router'
import { SESSION_STORAGE_KEY } from '../auth/session'
import type { TokenPairResponse, UserProfileResponse } from '../auth/types'
import { buildHeatmapWeeks, formatAcceptanceRate, type PracticeStats } from './practice-stats'

const tokens: TokenPairResponse = {
  accessToken: 'access-token',
  refreshToken: 'refresh-token',
  accessExpiresAt: new Date(Date.now() + 10 * 60_000).toISOString(),
}

const profile: UserProfileResponse = {
  id: 'user-stats',
  email: 'stats@example.com',
  nickname: 'StatsUser',
  avatarUrl: '',
  createdAt: '2026-01-02T03:04:05Z',
  updatedAt: '2026-01-02T03:04:05Z',
}

const sampleStats: PracticeStats = {
  totalProblems: 30,
  solvedProblems: 8,
  attemptedProblems: 3,
  byDifficulty: [
    { difficulty: 'DIFFICULTY_EASY', solved: 5, attempted: 1, total: 10 },
    { difficulty: 'DIFFICULTY_MEDIUM', solved: 2, attempted: 2, total: 15 },
    { difficulty: 'DIFFICULTY_HARD', solved: 1, attempted: 0, total: 5 },
  ],
  totalSubmissions: 16,
  acceptedSubmissions: 10,
  activeDays: 9,
  currentStreakDays: 4,
  longestStreakDays: 6,
  heatmapDays: 180,
  dailyActivity: [
    { date: '2026-12-29', submissions: 2, accepted: 1 },
    { date: '2026-12-30', submissions: 5, accepted: 3 },
  ],
  byTag: [
    { tag: '数组', solved: 4, total: 8 },
    { tag: '动态规划', solved: 2, total: 6 },
  ],
  byLanguage: [
    { language: 'go', submissions: 10, accepted: 7 },
    { language: 'python', submissions: 6, accepted: 3 },
  ],
  byVerdict: [
    { verdict: 'AC', submissions: 10 },
    { verdict: 'WA', submissions: 4 },
    { verdict: 'TLE', submissions: 2 },
  ],
}

function json(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

function renderApp(path: string) {
  queryClient.clear()
  const router = createRouter({
    routeTree,
    context: { queryClient },
    history: createMemoryHistory({ initialEntries: [path] }),
  })
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  )
  return { router }
}

describe('practice stats helpers', () => {
  it('formats acceptance rate cleanly', () => {
    expect(formatAcceptanceRate(0, 0)).toBe('—')
    expect(formatAcceptanceRate(0, 5)).toBe('0%')
    expect(formatAcceptanceRate(5, 5)).toBe('100%')
    expect(formatAcceptanceRate(10, 16)).toBe('62.5%')
  })

  it('expands daily activity into aligned calendar weeks with intensity levels', () => {
    const weeks = buildHeatmapWeeks(
      [
        { date: '2026-12-24', submissions: 1, accepted: 1 },
        { date: '2026-12-30', submissions: 7, accepted: 4 },
      ],
      14,
      '2026-12-30',
    )
    const inRangeCells = weeks.flatMap((w) => w.cells).filter((c) => c.inRange)
    expect(inRangeCells).toHaveLength(14)
    expect(inRangeCells[0]?.date).toBe('2026-12-17')
    expect(inRangeCells[13]?.date).toBe('2026-12-30')
    expect(inRangeCells.find((c) => c.date === '2026-12-24')?.level).toBe(1)
    expect(inRangeCells.find((c) => c.date === '2026-12-30')?.level).toBe(4)
  })
})

describe('practice stats UI', () => {
  it('shows compact stats strip on homepage and navigates to full dashboard on /account', async () => {
    window.localStorage.setItem(SESSION_STORAGE_KEY, JSON.stringify(tokens))
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input)
      if (url === '/v1/users/me') return json(profile)
      if (url === '/v1/users/me/problem-statuses') return json({ statuses: [] })
      if (url === '/v1/users/me/favorites') return json({ problems: [] })
      if (url.startsWith('/v1/users/me/practice-stats')) return json({ stats: sampleStats })
      if (url.startsWith('/v1/problems')) {
        return json({
          problems: [{ slug: 'two-sum', title: '两数之和', difficulty: 'DIFFICULTY_EASY', tags: ['数组'], no: 1 }],
        })
      }
      throw new Error(`unexpected request: ${url}`)
    }))

    const user = userEvent.setup()
    const { router } = renderApp('/')

    expect(await screen.findByText('62.5%')).toBeInTheDocument()
    const strip = screen.getByRole('region', { name: '个人刷题概览' })
    expect(within(strip).getByText('4 天')).toBeInTheDocument()
    expect(within(strip).getByText('5/10')).toBeInTheDocument()

    await user.click(within(strip).getByRole('link', { name: /完整统计/ }))
    expect(await screen.findByRole('heading', { name: '刷题统计看板' })).toBeInTheDocument()
    expect(router.state.location.pathname).toBe('/account')

    const dashboard = screen.getByRole('region', { name: '刷题统计看板' })
    expect(within(dashboard).getByText('历史最长 6 天')).toBeInTheDocument()
    expect(within(dashboard).getByText('10 / 16 次通过')).toBeInTheDocument()
    expect(within(dashboard).getByText('10 次（占 63% · 通过率 70.0%）')).toBeInTheDocument()
    expect(within(dashboard).getByRole('grid', { name: '每日提交热力图' })).toBeInTheDocument()
    expect(within(dashboard).getByRole('link', { name: /数组\s*4\/8/ })).toBeInTheDocument()
  })
})
