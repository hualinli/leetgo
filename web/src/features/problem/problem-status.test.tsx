import { QueryClientProvider } from '@tanstack/react-query'
import {
  RouterProvider,
  createMemoryHistory,
  createRouter,
} from '@tanstack/react-router'
import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { SESSION_STORAGE_KEY } from '../auth/session'
import type { TokenPairResponse, UserProfileResponse } from '../auth/types'
import { queryClient } from '../../lib/query-client'
import { routeTree } from '../../router'

const tokens: TokenPairResponse = {
  accessToken: 'access-token',
  refreshToken: 'refresh-token',
  accessExpiresAt: new Date(Date.now() + 10 * 60_000).toISOString(),
}

const profile: UserProfileResponse = {
  id: 'user-1',
  email: 'ada@example.com',
  nickname: 'Ada',
  avatarUrl: '',
  createdAt: '2026-01-02T03:04:05Z',
  updatedAt: '2026-01-02T03:04:05Z',
}

function json(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

function storeSession() {
  window.localStorage.setItem(SESSION_STORAGE_KEY, JSON.stringify(tokens))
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

const sampleProblems = [
  { slug: 'sum-a', title: '两数之和', difficulty: 'DIFFICULTY_EASY', tags: ['数组'], no: 1 },
  { slug: 'budget-b', title: '最长预算窗口', difficulty: 'DIFFICULTY_MEDIUM', tags: ['滑窗'], no: 2 },
  { slug: 'tree-c', title: '未做过的题', difficulty: 'DIFFICULTY_HARD', tags: ['树'], no: 3 },
]

describe('problem solve status UI', () => {
  it('hides status column and solved tab for guests on the homepage', async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      if (String(input) === '/v1/problems') return json({ problems: sampleProblems })
      throw new Error(`unexpected request: ${input}`)
    })
    vi.stubGlobal('fetch', fetchMock)

    renderApp('/')

    expect(await screen.findByRole('heading', { name: '题库' })).toBeInTheDocument()
    expect(screen.queryByRole('tablist', { name: '题库视图' })).not.toBeInTheDocument()
    expect(screen.queryByRole('tab', { name: /已通过/ })).not.toBeInTheDocument()
    expect(screen.queryByRole('img', { name: '已通过' })).not.toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledExactlyOnceWith('/v1/problems', expect.anything())
  })

  it('shows Plan A status icons and AC-sorted solved tab when signed in', async () => {
    storeSession()
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      switch (String(input)) {
        case '/v1/users/me':
          return json(profile)
        case '/v1/problems':
          return json({ problems: sampleProblems })
        case '/v1/users/me/problem-statuses':
          return json({
            statuses: [
              {
                slug: 'sum-a',
                no: 1,
                title: '两数之和',
                difficulty: 'DIFFICULTY_EASY',
                status: 'solved',
                firstAcAt: '2026-01-01T10:00:00Z',
              },
              {
                slug: 'grid-d',
                no: 4,
                title: '网格最小路径和',
                difficulty: 'DIFFICULTY_HARD',
                status: 'solved',
                firstAcAt: '2026-01-05T12:00:00Z',
              },
              {
                slug: 'budget-b',
                no: 2,
                title: '最长预算窗口',
                difficulty: 'DIFFICULTY_MEDIUM',
                status: 'attempted',
              },
            ],
          })
        default:
          throw new Error(`unexpected request: ${input}`)
      }
    })
    vi.stubGlobal('fetch', fetchMock)

    renderApp('/')
    const user = userEvent.setup()

    expect(await screen.findByRole('tablist', { name: '题库视图' })).toBeInTheDocument()
    expect(await screen.findByRole('tab', { name: /已通过\s*2/ })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: '题库' }).parentElement).toHaveTextContent(/已通过 2 题\s*·\s*本页 3 题/)

    const allPanel = screen.getByRole('tabpanel', { name: '全部题目' })
    const allItems = within(allPanel).getAllByRole('listitem')
    expect(allItems).toHaveLength(3)
    expect(within(allItems[0]).getByRole('img', { name: '已通过' })).toBeInTheDocument()
    expect(within(allItems[1]).getByRole('img', { name: '尝试过' })).toBeInTheDocument()
    expect(within(allItems[2]).queryByRole('img')).not.toBeInTheDocument()

    await user.click(screen.getByRole('tab', { name: /已通过\s*2/ }))

    const solvedPanel = screen.getByRole('tabpanel', { name: /已通过/ })
    const solvedItems = within(solvedPanel).getAllByRole('listitem')
    expect(solvedItems).toHaveLength(2)
    // 最新通过的「网格最小路径和」排在前面。
    expect(within(solvedItems[0]).getByRole('link', { name: '网格最小路径和' })).toHaveAttribute('href', '/problems/grid-d')
    expect(within(solvedItems[0]).getByText('困难')).toBeInTheDocument()
    expect(within(solvedItems[1]).getByRole('link', { name: '两数之和' })).toHaveAttribute('href', '/problems/sum-a')
    expect(within(solvedPanel).queryByText('最长预算窗口')).not.toBeInTheDocument()
    expect(screen.getByRole('heading', { name: '题库' }).parentElement).toHaveTextContent(/共通过 2 题/)
  })

  it.each([
    { label: 'solved', statuses: [{ slug: 'sum-a', no: 1, title: '两数之和', status: 'solved', firstAcAt: '2026-01-05T12:00:00Z' }], expectedBadge: '已通过' },
    { label: 'attempted', statuses: [{ slug: 'sum-a', no: 1, title: '两数之和', status: 'attempted' }], expectedBadge: '尝试过' },
    { label: 'untried', statuses: [], expectedBadge: null },
  ])('renders status badge ($label) on problem detail page when signed in', async ({ statuses, expectedBadge }) => {
    storeSession()
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      switch (String(input)) {
        case '/v1/users/me':
          return json(profile)
        case '/v1/problems/sum-a':
          return json({
            no: 1,
            slug: 'sum-a',
            title: '两数之和',
            difficulty: 'DIFFICULTY_EASY',
            statementMd: '求两个整数之和。',
            mode: 'stdin_stdout',
            timeLimitMs: 1000,
            memoryLimitKb: 65536,
            samples: [{ input: '1 2', expectedOutput: '3' }],
          })
        case '/v1/users/me/problem-statuses?slugs=sum-a':
          return json({ statuses })
        default:
          throw new Error(`unexpected request: ${input}`)
      }
    })
    vi.stubGlobal('fetch', fetchMock)

    renderApp('/problems/sum-a')

    const title = await screen.findByRole('heading', { name: '两数之和' })
    const header = title.closest('header')
    if (!header) throw new Error('missing problem header')

    if (expectedBadge) {
      expect(await within(header).findByText(expectedBadge)).toBeInTheDocument()
    } else {
      await vi.waitFor(() => {
        expect(fetchMock).toHaveBeenCalledWith('/v1/users/me/problem-statuses?slugs=sum-a', expect.anything())
      })
      expect(within(header).queryByText('已通过')).not.toBeInTheDocument()
      expect(within(header).queryByText('尝试过')).not.toBeInTheDocument()
    }
  })

  it('refreshes the problem badge to solved after submission finishes judging AC', async () => {
    storeSession()
    let solved = false
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      if (url === '/v1/users/me') return json(profile)
      if (url === '/v1/problems/sum-a') {
        return json({
          no: 1,
          slug: 'sum-a',
          title: '两数之和',
          difficulty: 'DIFFICULTY_EASY',
          statementMd: '求两个整数之和。',
          mode: 'stdin_stdout',
          timeLimitMs: 1000,
          memoryLimitKb: 65536,
          samples: [{ input: '1 2', expectedOutput: '3' }],
          templates: { python: 'print(3)' },
        })
      }
      if (url === '/v1/users/me/problem-statuses?slugs=sum-a') {
        return json({
          statuses: solved
            ? [{ slug: 'sum-a', no: 1, title: '两数之和', status: 'solved', firstAcAt: '2026-01-06T08:00:00Z' }]
            : [],
        })
      }
      if (url === '/v1/submissions' && init?.method === 'POST') {
        return json({ id: 'SUBMISSION0000000000000001', state: 'queued' })
      }
      if (url === '/v1/submissions/SUBMISSION0000000000000001') {
        solved = true
        return json({
          id: 'SUBMISSION0000000000000001',
          state: 'judged',
          verdict: 'AC',
          timeMs: 18,
          memoryKb: 4096,
          passedCases: 3,
          totalCases: 3,
          judgedAt: '2026-01-06T08:00:00Z',
        })
      }
      throw new Error(`unexpected request: ${url}`)
    })
    vi.stubGlobal('fetch', fetchMock)

    renderApp('/problems/sum-a')
    const user = userEvent.setup()

    const title = await screen.findByRole('heading', { name: '两数之和' })
    const header = title.closest('header')
    if (!header) throw new Error('missing problem header')
    expect(within(header).queryByText('已通过')).not.toBeInTheDocument()

    await user.click(await screen.findByRole('button', { name: '提交' }))

    expect(await screen.findByText(/已提交 · 通过/)).toBeInTheDocument()
    expect(await within(header).findByText('已通过', {}, { timeout: 3000 })).toBeInTheDocument()
  })
})
