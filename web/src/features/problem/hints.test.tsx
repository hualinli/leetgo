import { QueryClientProvider } from '@tanstack/react-query'
import { RouterProvider, createMemoryHistory, createRouter } from '@tanstack/react-router'
import { render, screen } from '@testing-library/react'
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
  id: 'user-hints',
  email: 'hints@example.com',
  nickname: 'HintUser',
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

function renderProblem() {
  queryClient.clear()
  const router = createRouter({
    routeTree,
    context: { queryClient },
    history: createMemoryHistory({ initialEntries: ['/problems/range-sum-queries'] }),
  })
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  )
}

describe('Progressive Hints (L1-L5) UI', () => {
  it('lazily loads hint state on tab click and unlocks L1 -> L2 -> L3 -> L4 -> L5 with confirmation', async () => {
    window.localStorage.setItem(SESSION_STORAGE_KEY, JSON.stringify(tokens))
    const unlockBodies: unknown[] = []
    let level = 0
    const unlockedHints: unknown[] = []

    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      if (url === '/v1/users/me') return json(profile)
      if (url === '/v1/users/me/favorites') return json({ problems: [] })
      if (url === '/v1/users/me/problem-statuses?slugs=range-sum-queries') return json({ statuses: [] })
      if (url === '/v1/problems/range-sum-queries') {
        return json({
          slug: 'range-sum-queries',
          no: 1,
          title: '区间和查询',
          difficulty: 'DIFFICULTY_EASY',
          statementMd: '求区间和',
          modes: ['stdin_stdout'],
          timeLimitMs: 2000,
          memoryLimitKb: 65536,
          templates: { python: 'print(1)\n' },
          samples: [{ input: '1 1\n5\n0 0', expectedOutput: '5' }],
        })
      }
      if (url === '/v1/problems/range-sum-queries/hints' && (!init?.method || init.method === 'GET')) {
        return json({
          state: {
            slug: 'range-sum-queries',
            problemVersionId: 'VER1',
            unlockedLevel: level,
            l5CooldownRemainingSec: 0,
            hasReferenceSolution: true,
            hints: unlockedHints,
          },
        })
      }
      if (url === '/v1/problems/range-sum-queries/hints/unlock' && init?.method === 'POST') {
        const body = JSON.parse(String(init.body)) as { level: number; source?: string; confirmL5?: boolean }
        unlockBodies.push(body)
        level = body.level
        if (level === 1) unlockedHints.push({ level: 1, title: 'L1 考点方向与复杂度目标', content: '使用前缀和' })
        if (level === 2) unlockedHints.push({ level: 2, title: 'L2 核心不变量与关键思路', content: 'pref[r+1] - pref[l]' })
        if (level === 3) {
          unlockedHints.push({
            level: 3,
            title: 'L3 代码行级微提示',
            content: '检查右端点索引',
            lineStart: 1,
            lineEnd: 1,
            rootCause: '缺少累加循环',
          })
        }
        if (level === 4) unlockedHints.push({ level: 4, title: 'L4 关键步骤骨架', content: '1. 构造 pref 数组' })
        if (level === 5) {
          unlockedHints.push({
            level: 5,
            title: 'L5 完整参考题解',
            content: '参考最优实现',
            codeLanguage: 'go',
            codeSource: 'package main\nfunc main() {}\n',
          })
        }
        return json({
          state: {
            slug: 'range-sum-queries',
            problemVersionId: 'VER1',
            unlockedLevel: level,
            l5CooldownRemainingSec: 0,
            hasReferenceSolution: true,
            hints: [...unlockedHints],
          },
        })
      }
      throw new Error(`unexpected request: ${init?.method ?? 'GET'} ${url}`)
    }))

    const user = userEvent.setup()
    renderProblem()

    expect(await screen.findByRole('heading', { name: '区间和查询' })).toBeInTheDocument()
    // 等待懒加载的代码编辑器挂载完成，确保 L3 解锁能携带实时编辑区代码快照。
    expect(await screen.findByRole('button', { name: '提交' })).toBeInTheDocument()
    await user.click(screen.getByRole('tab', { name: '渐进提示' }))

    await user.click(await screen.findByRole('button', { name: /解锁 L1/ }))
    expect(await screen.findByText('使用前缀和')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: /解锁 L2/ }))
    expect(await screen.findByText('pref[r+1] - pref[l]')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: /解锁 L3/ }))
    expect(await screen.findByText('检查右端点索引')).toBeInTheDocument()
    expect(screen.getByText('第 1 行')).toBeInTheDocument()
    expect(unlockBodies[2]).toMatchObject({ level: 3, language: 'python', source: 'print(1)\n' })

    await user.click(screen.getByRole('button', { name: /解锁 L4/ }))
    expect(await screen.findByText('构造 pref 数组')).toBeInTheDocument()

    const l5Btn = screen.getByRole('button', { name: /解锁 L5/ })
    expect(l5Btn).toBeDisabled()
    await user.click(screen.getByLabelText(/确认解锁 L5/))
    expect(l5Btn).toBeEnabled()
    await user.click(l5Btn)
    expect(await screen.findByText(/package main/)).toBeInTheDocument()
    expect(unlockBodies[4]).toEqual({ level: 5, confirmL5: true })
  })
})
