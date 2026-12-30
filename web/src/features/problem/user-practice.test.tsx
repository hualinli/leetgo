import { QueryClientProvider } from '@tanstack/react-query'
import { RouterProvider, createMemoryHistory, createRouter } from '@tanstack/react-router'
import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { queryClient } from '../../lib/query-client'
import { routeTree } from '../../router'
import { SESSION_STORAGE_KEY } from '../auth/session'
import type { TokenPairResponse, UserProfileResponse } from '../auth/types'

const tokens: TokenPairResponse = {
  accessToken: 'access-token',
  refreshToken: 'refresh-token',
  accessExpiresAt: new Date(Date.now() + 10 * 60_000).toISOString(),
}

const profile: UserProfileResponse = {
  id: 'user-m261',
  email: 'm261@example.com',
  nickname: 'M261',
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

describe('M2.6.1 search, favorites, and recent practice', () => {
  it('supports fuzzy title search combined with tag filter, favorites toggle/tab, and recent practice tab', async () => {
    window.localStorage.setItem(SESSION_STORAGE_KEY, JSON.stringify(tokens))
    let favorited = false
    const seenUrls: string[] = []

    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      seenUrls.push(`${init?.method ?? 'GET'} ${url}`)
      if (url === '/v1/users/me') return json(profile)
      if (url === '/v1/users/me/problem-statuses') return json({ statuses: [] })
      if (url === '/v1/users/me/favorites' && (!init?.method || init.method === 'GET')) {
        return json({
          problems: favorited
            ? [{ slug: 'two-sum', title: '两数之和', difficulty: 'DIFFICULTY_EASY', tags: ['数组'], no: 1, favoritedAt: '2026-12-30T01:00:00Z' }]
            : [],
        })
      }
      if (url === '/v1/users/me/favorites/two-sum' && init?.method === 'PUT') {
        favorited = true
        return new Response(null, { status: 204 })
      }
      if (url === '/v1/users/me/favorites/two-sum' && init?.method === 'DELETE') {
        favorited = false
        return new Response(null, { status: 204 })
      }
      if (url === '/v1/users/me/recent-problems') {
        return json({
          problems: [{
            slug: 'two-sum',
            no: 1,
            title: '两数之和',
            difficulty: 'DIFFICULTY_EASY',
            tags: ['数组'],
            lastSubmissionId: 'SUB00000000000000000000001',
            lastLanguage: 'go',
            lastMode: 'stdin_stdout',
            lastState: 'judged',
            lastVerdict: 'WA',
            lastPracticedAt: '2026-12-30T02:00:00Z',
          }],
        })
      }
      if (url.startsWith('/v1/problems')) {
        if (url.includes('query=')) {
          return json({
            problems: [{ slug: 'two-sum', title: '两数之和', difficulty: 'DIFFICULTY_EASY', tags: ['数组'], no: 1 }],
          })
        }
        return json({
          problems: [
            { slug: 'two-sum', title: '两数之和', difficulty: 'DIFFICULTY_EASY', tags: ['数组'], no: 1 },
            { slug: 'lru-cache', title: 'LRU 缓存', difficulty: 'DIFFICULTY_MEDIUM', tags: ['设计'], no: 2 },
          ],
        })
      }
      throw new Error(`unexpected request: ${init?.method ?? 'GET'} ${url}`)
    }))

    const user = userEvent.setup()
    renderApp('/')

    expect(await screen.findByText('LRU 缓存')).toBeInTheDocument()

    // 模糊搜索
    fireEvent.change(screen.getByLabelText('搜索题目'), { target: { value: '之和' } })
    await user.click(screen.getByRole('button', { name: '搜索' }))
    expect(await screen.findByText('搜索：之和')).toBeInTheDocument()
    expect(seenUrls.some((u) => u.includes('/v1/problems?query='))).toBe(true)

    // 收藏并切换到「收藏」Tab 查看
    await user.click(screen.getByRole('button', { name: '收藏 两数之和' }))
    await user.click(screen.getByRole('tab', { name: /收藏/ }))
    expect(await screen.findByText('两数之和')).toBeInTheDocument()

    // 切换到「最近练习」Tab 并显示继续做题链接
    await user.click(screen.getByRole('tab', { name: '最近练习' }))
    expect(await screen.findByRole('link', { name: /继续做题/ })).toHaveAttribute('href', '/problems/two-sum')
  })

  it('offers loading latest submission on problem page when no local draft exists', async () => {
    window.localStorage.setItem(SESSION_STORAGE_KEY, JSON.stringify(tokens))
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input)
      if (url === '/v1/users/me') return json(profile)
      if (url === '/v1/users/me/favorites') return json({ problems: [] })
      if (url === '/v1/users/me/problem-statuses?slugs=two-sum') {
        return json({ statuses: [{ slug: 'two-sum', status: 'attempted', no: 1, title: '两数之和' }] })
      }
      if (url === '/v1/problems/two-sum') {
        return json({
          slug: 'two-sum',
          no: 1,
          title: '两数之和',
          difficulty: 'DIFFICULTY_EASY',
          statementMd: '求和',
          modes: ['stdin_stdout'],
          timeLimitMs: 2000,
          memoryLimitKb: 65536,
          samples: [{ input: '1 2', expectedOutput: '3' }],
        })
      }
      if (url === '/v1/submissions?slug=two-sum') {
        return json({
          submissions: [{
            id: 'SUB00000000000000000000009',
            slug: 'two-sum',
            problemVersionId: 'VER1',
            language: 'python',
            mode: 'stdin_stdout',
            state: 'judged',
            verdict: 'WA',
            createdAt: '2026-12-30T02:00:00Z',
          }],
        })
      }
      if (url === '/v1/submissions/SUB00000000000000000000009') {
        return json({
          id: 'SUB00000000000000000000009',
          slug: 'two-sum',
          language: 'python',
          mode: 'stdin_stdout',
          state: 'judged',
          verdict: 'WA',
          source: 'print(42)\n',
        })
      }
      throw new Error(`unexpected request: ${url}`)
    }))

    const user = userEvent.setup()
    renderApp('/problems/two-sum')

    expect(await screen.findByText(/本机暂无草稿，可从历史提交继续做题/)).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: '载入最近提交' }))
    expect(await screen.findByRole('button', { name: '收藏' })).toBeInTheDocument()
  })
})
