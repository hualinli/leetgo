import { QueryClientProvider } from '@tanstack/react-query'
import { RouterProvider, createMemoryHistory, createRouter } from '@tanstack/react-router'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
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
  id: 'user-tier1',
  email: 'tier1@example.com',
  nickname: 'Tier1',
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

describe('Tier 1 UX: difficulty filter, Hot 100 tab, random pick, prev/next nav, and notes', () => {
  it('filters by difficulty, renders grouped Hot 100 progress, and navigates via random pick', async () => {
    window.localStorage.setItem(SESSION_STORAGE_KEY, JSON.stringify(tokens))
    const seenUrls: string[] = []

    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      seenUrls.push(`${init?.method ?? 'GET'} ${url}`)
      if (url === '/v1/users/me') return json(profile)
      if (url.startsWith('/v1/users/me/practice-stats')) {
        return json({
          totalPublished: 2,
          solvedTotal: 1,
          attemptedTotal: 0,
          totalSubmissions: 1,
          acceptedSubmissions: 1,
          activeDays: 1,
          currentStreakDays: 1,
          longestStreakDays: 1,
          difficulties: [],
          languages: [],
          verdicts: [],
          tags: [],
          dailyActivity: [],
        })
      }
      if (url === '/v1/users/me/problem-statuses') {
        return json({
          statuses: [
            { slug: 'two-sum', status: 'solved', firstAcAt: '2026-12-30T01:00:00Z', title: '两数之和', no: 1, difficulty: 'DIFFICULTY_EASY' },
          ],
        })
      }
      if (url === '/v1/users/me/favorites') return json({ problems: [] })
      if (url === '/v1/problem-sets/hot100') {
        return json({
          problems: [
            { rank: 1, category: '哈希', slug: 'two-sum', title: '两数之和', difficulty: 'DIFFICULTY_EASY', tags: ['哈希表'], no: 1, available: true },
            { rank: 4, category: '双指针', slug: 'move-zeroes', title: '移动零', difficulty: 'DIFFICULTY_EASY', tags: ['双指针'], no: 4, available: true },
            { rank: 11, category: '双指针', slug: 'trapping-rain-water', title: '接雨水', difficulty: 'DIFFICULTY_HARD', tags: ['双指针'], no: 11, available: true },
          ],
        })
      }
      if (url.startsWith('/v1/problem-sets/random')) {
        return json({ slug: 'trapping-rain-water', title: '接雨水', difficulty: 'DIFFICULTY_HARD', no: 11 })
      }
      if (url === '/v1/problems/trapping-rain-water') {
        return json({
          slug: 'trapping-rain-water',
          title: '接雨水',
          difficulty: 'DIFFICULTY_HARD',
          statementMd: '给定柱子高度，求接水量。',
          timeLimitMs: 1000,
          memoryLimitKb: 65536,
          no: 11,
          modes: ['stdin_stdout'],
          samples: [{ input: '1\n0\n', expectedOutput: '0\n' }],
          prevSlug: 'move-zeroes',
          nextSlug: '',
        })
      }
      if (url.startsWith('/v1/problems')) {
        if (url.includes('difficulty=DIFFICULTY_HARD')) {
          return json({
            problems: [{ slug: 'trapping-rain-water', title: '接雨水', difficulty: 'DIFFICULTY_HARD', tags: ['双指针'], no: 11 }],
          })
        }
        return json({
          problems: [
            { slug: 'two-sum', title: '两数之和', difficulty: 'DIFFICULTY_EASY', tags: ['哈希表'], no: 1 },
            { slug: 'trapping-rain-water', title: '接雨水', difficulty: 'DIFFICULTY_HARD', tags: ['双指针'], no: 11 },
          ],
        })
      }
      throw new Error(`unexpected request: ${init?.method ?? 'GET'} ${url}`)
    }))

    const user = userEvent.setup()
    renderApp('/')

    expect(await screen.findByText('两数之和')).toBeInTheDocument()

    // 难度筛选：点击「困难」
    await user.click(screen.getByRole('button', { name: '困难' }))
    expect(seenUrls.some((u) => u.includes('/v1/problems?difficulty=DIFFICULTY_HARD'))).toBe(true)

    // 切换到 Hot 100 专题 Tab
    await user.click(screen.getByRole('tab', { name: /Hot 100/ }))
    expect(await screen.findByRole('heading', { name: 'Hot 100 经典算法专题' })).toBeInTheDocument()
    expect(screen.getByRole('region', { name: '专题 哈希' })).toBeInTheDocument()
    expect(screen.getByRole('region', { name: '专题 双指针' })).toBeInTheDocument()
    expect(screen.getByText('移动零')).toBeInTheDocument()

    // 顶部「随机一题」直接跳转到抽取结果
    const randomButtons = screen.getAllByRole('button', { name: '随机一题' })
    await user.click(randomButtons[0])
    expect(await screen.findByRole('heading', { name: '接雨水' })).toBeInTheDocument()
    expect(seenUrls.some((u) => u.includes('/v1/problem-sets/random'))).toBe(true)
  })

  function renderNotesPage(saveGate?: Promise<void>) {
    window.localStorage.setItem(SESSION_STORAGE_KEY, JSON.stringify(tokens))
    let savedContent = '## 初始笔记\n双指针维护左右最大高度。'

    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      if (url === '/v1/users/me') return json(profile)
      if (url === '/v1/users/me/problem-statuses') return json({ statuses: [] })
      if (url === '/v1/users/me/favorites') return json({ problems: [] })
      if (url === '/v1/problems/three-sum') {
        return json({
          slug: 'three-sum',
          title: '三数之和',
          difficulty: 'DIFFICULTY_MEDIUM',
          statementMd: '找出所有和为 0 的三元组。',
          timeLimitMs: 1000,
          memoryLimitKb: 65536,
          no: 3,
          modes: ['stdin_stdout'],
          samples: [{ input: '3\n-1 0 1\n', expectedOutput: '-1 0 1\n' }],
          prevSlug: 'two-sum',
          nextSlug: 'trapping-rain-water',
        })
      }
      if (url === '/v1/users/me/notes/three-sum' && (!init?.method || init.method === 'GET')) {
        return json({
          note: {
            slug: 'three-sum',
            content: savedContent,
            ...(savedContent ? { updatedAt: '2026-12-31T08:00:00Z' } : {}),
          },
        })
      }
      if (url === '/v1/users/me/notes/three-sum' && init?.method === 'PUT') {
        await saveGate
        const body = JSON.parse(String(init.body ?? '{}')) as { content?: string }
        savedContent = (body.content ?? '').trim() ? (body.content ?? '') : ''
        return json({
          note: {
            slug: 'three-sum',
            content: savedContent,
            ...(savedContent ? { updatedAt: '2026-12-31T09:00:00Z' } : {}),
          },
        })
      }
      throw new Error(`unexpected request: ${init?.method ?? 'GET'} ${url}`)
    }))

    const user = userEvent.setup()
    renderApp('/problems/three-sum')

    return { user, saved: () => savedContent }
  }

  it('keeps the note draft and autosaves while reading the statement', async () => {
    const { user, saved } = renderNotesPage()
    await user.click(await screen.findByRole('tab', { name: '个人笔记' }, { timeout: 10000 }))
    const textarea = await screen.findByLabelText('个人笔记正文')
    fireEvent.change(textarea, { target: { value: '切换前的笔记' } })
    await user.click(screen.getByRole('tab', { name: '题目描述' }))
    expect(screen.queryByRole('textbox', { name: '个人笔记正文' })).toBeNull()
    await waitFor(() => expect(saved()).toBe('切换前的笔记'), { timeout: 2500 })
    await user.click(screen.getByRole('tab', { name: '个人笔记' }))
    expect(await screen.findByLabelText('个人笔记正文')).toHaveValue('切换前的笔记')
  })

  it.each(['保存', '清空'])('keeps edits made while %s is pending', async (action) => {
    let release!: () => void
    const gate = new Promise<void>((resolve) => { release = resolve })
    const { user, saved } = renderNotesPage(gate)
    await user.click(await screen.findByRole('tab', { name: '个人笔记' }, { timeout: 10000 }))
    const textarea = await screen.findByLabelText('个人笔记正文')
    fireEvent.change(textarea, { target: { value: '第一版' } })
    await user.click(screen.getByRole('button', { name: action }))
    await screen.findByText('正在保存…')
    fireEvent.change(textarea, { target: { value: '第二版' } })
    release()
    await waitFor(() => expect(screen.queryByText('正在保存…')).toBeNull())
    expect(textarea).toHaveValue('第二版')
    await waitFor(() => expect(saved()).toBe('第二版'), { timeout: 2500 })
  })

  it('shows prev/next navigation and supports reading, previewing, saving, and clearing personal notes', async () => {
    const { user, saved } = renderNotesPage()
    expect(await screen.findByRole('heading', { name: '三数之和' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: '上一题' })).toHaveAttribute('href', '/problems/two-sum')
    expect(screen.getByRole('link', { name: '下一题' })).toHaveAttribute('href', '/problems/trapping-rain-water')

    // 切换到「个人笔记」Tab，校验加载、编辑、预览、保存与清空
    await user.click(screen.getByRole('tab', { name: '个人笔记' }))
    const textarea = await screen.findByLabelText('个人笔记正文')
    expect(textarea).toHaveValue('## 初始笔记\n双指针维护左右最大高度。')

    fireEvent.change(textarea, { target: { value: '## 复盘\n排序后去重，避免重复三元组。' } })
    await user.click(screen.getByRole('button', { name: '保存' }))
    expect(await screen.findByText(/已保存/)).toBeInTheDocument()
    expect(saved()).toBe('## 复盘\n排序后去重，避免重复三元组。')

    await user.click(screen.getByRole('button', { name: '预览' }))
    expect(await screen.findByText('排序后去重，避免重复三元组。')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: '清空' }))
    expect(await screen.findByText('尚未保存笔记')).toBeInTheDocument()
    expect(saved()).toBe('')
  })
})
