import { QueryClientProvider } from '@tanstack/react-query'
import {
  RouterProvider,
  createMemoryHistory,
  createRouter,
} from '@tanstack/react-router'
import { act, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { EditorView } from 'codemirror'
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

const problemDetail = {
  no: 1,
  slug: 'sum-a',
  title: '两数之和',
  difficulty: 'DIFFICULTY_EASY',
  statementMd: '求两个整数之和。',
  modes: ['stdin_stdout'],
  timeLimitMs: 1000,
  memoryLimitKb: 65536,
  samples: [{ input: '1 2', expectedOutput: '3' }],
  templates: { python: 'print(3)' },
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

describe('problem submission history UI', () => {
  it('defaults to the statement tab without fetching submissions and prompts guests to log in', async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      if (String(input) === '/v1/problems/sum-a') return json(problemDetail)
      throw new Error(`unexpected request: ${input}`)
    })
    vi.stubGlobal('fetch', fetchMock)

    renderApp('/problems/sum-a')
    const user = userEvent.setup()

    expect(await screen.findByRole('heading', { name: '两数之和' })).toBeInTheDocument()
    const statementTab = screen.getByRole('tab', { name: '题目描述' })
    const historyTab = screen.getByRole('tab', { name: '提交记录' })
    expect(statementTab).toHaveAttribute('aria-selected', 'true')
    expect(historyTab).toHaveAttribute('aria-selected', 'false')
    expect(screen.getByText('求两个整数之和。')).toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledExactlyOnceWith('/v1/problems/sum-a', expect.anything())

    await user.click(historyTab)
    expect(await screen.findByText('登录后可查看你在这道题的历史提交与代码。')).toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledTimes(1)

    await user.click(screen.getByRole('button', { name: '去登录' }))
    expect(await screen.findByRole('dialog', { name: '登录 LeetGo' })).toBeInTheDocument()
  })

  it('paginates submissions with cursor and opens detail source view on click', async () => {
    storeSession()
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      switch (String(input)) {
        case '/v1/users/me':
          return json(profile)
        case '/v1/problems/sum-a':
          return json(problemDetail)
        case '/v1/users/me/problem-statuses?slugs=sum-a':
          return json({
            statuses: [{ slug: 'sum-a', no: 1, title: '两数之和', status: 'solved', firstAcAt: '2026-01-05T12:00:00Z' }],
          })
        case '/v1/submissions?slug=sum-a':
          return json({
            submissions: [
              {
                id: 'SUB_AC_1',
                slug: 'sum-a',
                problemVersionId: 'VER1',
                language: 'go',
                mode: 'stdin_stdout',
                state: 'judged',
                verdict: 'AC',
                createdAt: '2026-01-05T12:00:00Z',
                timeMs: 12,
                memoryKb: 2048,
                passedCases: 3,
                totalCases: 3,
              },
              {
                id: 'SUB_WA_2',
                slug: 'sum-a',
                problemVersionId: 'VER1',
                language: 'python',
                mode: 'function',
                state: 'judged',
                verdict: 'WA',
                createdAt: '2026-01-05T11:55:00Z',
                timeMs: 24,
                memoryKb: 4096,
                passedCases: 1,
                totalCases: 3,
              },
              {
                id: 'SUB_QUEUED_3',
                slug: 'sum-a',
                problemVersionId: 'VER1',
                language: 'python',
                state: 'queued',
                createdAt: '2026-01-05T11:50:00Z',
              },
            ],
            nextCursor: 'CURSOR_PAGE_2',
          })
        case '/v1/submissions?slug=sum-a&cursor=CURSOR_PAGE_2':
          return json({
            submissions: [
              {
                id: 'SUB_SE_4',
                slug: 'sum-a',
                problemVersionId: 'VER1',
                language: 'go',
                state: 'failed',
                verdict: 'SE',
                createdAt: '2026-01-05T11:40:00Z',
              },
            ],
            nextCursor: '',
          })
        case '/v1/submissions/SUB_WA_2':
          return json({
            id: 'SUB_WA_2',
            mode: 'function',
            slug: 'sum-a',
            problemVersionId: 'VER1',
            language: 'python',
            state: 'judged',
            verdict: 'WA',
            source: 'a, b = map(int, input().split())\nprint(a - b)',
            createdAt: '2026-01-05T11:55:00Z',
            timeMs: 24,
            memoryKb: 4096,
            passedCases: 1,
            totalCases: 3,
            failedCase: {
              kind: 'hidden',
              ordinal: 1,
              input: '2 5',
              expected: '7',
              actual: '-3',
            },
          })
        default:
          throw new Error(`unexpected request: ${input}`)
      }
    })
    vi.stubGlobal('fetch', fetchMock)

    renderApp('/problems/sum-a')
    const user = userEvent.setup()

    expect(await screen.findByRole('heading', { name: '两数之和' })).toBeInTheDocument()
    await user.click(screen.getByRole('tab', { name: '提交记录' }))

    const panel = await screen.findByRole('tabpanel', { name: '提交记录' })
    expect(await within(panel).findByText('3/3 用例')).toBeInTheDocument()
    expect(within(panel).getByText('解答错误')).toBeInTheDocument()
    expect(within(panel).getByText('等待判题')).toBeInTheDocument()

    await user.click(within(panel).getByRole('button', { name: '加载更多' }))
    expect(await within(panel).findByText('系统错误')).toBeInTheDocument()
    expect(within(panel).queryByRole('button', { name: '加载更多' })).not.toBeInTheDocument()
    expect(within(panel).getAllByRole('listitem')).toHaveLength(4)

    await user.click(within(panel).getByText('解答错误'))

    expect(await within(panel).findByText('SUB_WA_2')).toBeInTheDocument()
    expect(await within(panel).findByText(/print\(a - b\)/)).toBeInTheDocument()
    expect(within(panel).getByText('首个失败用例 · 隐藏用例 1')).toBeInTheDocument()
    expect(within(panel).getByText('-3')).toBeInTheDocument()

    expect(within(panel).queryByRole('button', { name: '载入编辑器' })).not.toBeInTheDocument()
    await user.click(within(panel).getByRole('button', { name: '复制代码' }))
    expect(await within(panel).findByRole('button', { name: '已复制' })).toBeInTheDocument()

    await user.click(within(panel).getByRole('button', { name: '返回提交列表' }))
    expect(await within(panel).findByText('等待判题')).toBeInTheDocument()
    expect(within(panel).getAllByRole('listitem')).toHaveLength(4)
  })

  it('refreshes submission history after submitting and finishing judging from the editor', async () => {
    storeSession()
    let created = false
    let judged = false
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      if (url === '/v1/users/me') return json(profile)
      if (url === '/v1/problems/sum-a') return json(problemDetail)
      if (url === '/v1/users/me/problem-statuses?slugs=sum-a') {
        return json({
          statuses: judged
            ? [{ slug: 'sum-a', no: 1, title: '两数之和', status: 'solved', firstAcAt: '2026-01-06T08:00:00Z' }]
            : [],
        })
      }
      if (url === '/v1/submissions' && init?.method === 'POST') {
        created = true
        return json({ id: 'SUB_NEW_1', state: 'queued' })
      }
      if (url === '/v1/submissions/SUB_NEW_1') {
        judged = true
        return json({
          id: 'SUB_NEW_1',
          state: 'judged',
          verdict: 'AC',
          timeMs: 9,
          memoryKb: 1024,
          passedCases: 3,
          totalCases: 3,
          judgedAt: '2026-01-06T08:00:00Z',
        })
      }
      if (url === '/v1/submissions?slug=sum-a') {
        if (!created) return json({ submissions: [] })
        return json({
          submissions: [{
            id: 'SUB_NEW_1',
            slug: 'sum-a',
            problemVersionId: 'VER1',
            language: 'python',
            state: judged ? 'judged' : 'queued',
            verdict: judged ? 'AC' : '',
            createdAt: '2026-01-06T08:00:00Z',
            ...(judged ? { timeMs: 9, memoryKb: 1024, passedCases: 3, totalCases: 3 } : {}),
          }],
        })
      }
      throw new Error(`unexpected request: ${url}`)
    })
    vi.stubGlobal('fetch', fetchMock)

    renderApp('/problems/sum-a')
    const user = userEvent.setup()

    expect(await screen.findByRole('heading', { name: '两数之和' })).toBeInTheDocument()
    await user.click(screen.getByRole('tab', { name: '提交记录' }))
    expect(await screen.findByText('还没有这道题的提交记录。')).toBeInTheDocument()

    await user.click(await screen.findByRole('button', { name: '提交' }))
    expect(await screen.findByText(/已提交 · 通过/)).toBeInTheDocument()

    const panel = screen.getByRole('tabpanel', { name: '提交记录' })
    expect(await within(panel).findByText('3/3 用例', {}, { timeout: 3000 })).toBeInTheDocument()
    expect(within(panel).getByText('9 ms')).toBeInTheDocument()
  })

  it('restores historical submission directly when clean and prompts confirmation when dirty', async () => {
    storeSession()
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      switch (String(input)) {
        case '/v1/users/me':
          return json(profile)
        case '/v1/problems/sum-a':
          return json(problemDetail)
        case '/v1/users/me/problem-statuses?slugs=sum-a':
          return json({ statuses: [] })
        case '/v1/submissions?slug=sum-a':
          return json({
            submissions: [{
              id: 'SUB_HIST_1',
              slug: 'sum-a',
              problemVersionId: 'VER1',
              language: 'python',
              state: 'judged',
              verdict: 'WA',
              createdAt: '2026-01-05T11:55:00Z',
              passedCases: 0,
              totalCases: 1,
            }],
            nextCursor: '',
          })
        case '/v1/submissions/SUB_HIST_1':
          return json({
            id: 'SUB_HIST_1',
            slug: 'sum-a',
            problemVersionId: 'VER1',
            language: 'python',
            state: 'judged',
            verdict: 'WA',
            source: 'print("from-history")',
            createdAt: '2026-01-05T11:55:00Z',
          })
        default:
          throw new Error(`unexpected request: ${input}`)
      }
    })
    vi.stubGlobal('fetch', fetchMock)

    renderApp('/problems/sum-a')
    const user = userEvent.setup()

    expect(await screen.findByRole('heading', { name: '两数之和' })).toBeInTheDocument()
    const initialBox = await screen.findByRole('textbox', { name: 'Python 源码' })
    const initialView = EditorView.findFromDOM(initialBox)
    if (!initialView) throw new Error('找不到编辑器实例')
    expect(initialView.state.doc.toString()).toBe('print(3)')

    await user.click(screen.getByRole('tab', { name: '提交记录' }))
    const panel = await screen.findByRole('tabpanel', { name: '提交记录' })
    await user.click(await within(panel).findByText('解答错误'))
    await user.click(await within(panel).findByRole('button', { name: '载入编辑器' }))

    const restoredBox = await screen.findByRole('textbox', { name: 'Python 源码' })
    const restoredView = EditorView.findFromDOM(restoredBox)
    if (!restoredView) throw new Error('找不到恢复后的编辑器实例')
    expect(restoredView.state.doc.toString()).toBe('print("from-history")')

    // 编辑产生未保存修改后再次点击载入，应提示确认；取消后保留原稿。
    act(() => {
      restoredView.dispatch({ changes: { from: 0, to: restoredView.state.doc.length, insert: 'print("local-edit")' } })
    })
    await user.click(within(panel).getByRole('button', { name: '载入编辑器' }))
    const dialog = await within(panel).findByRole('alertdialog', { name: '确认覆盖当前代码' })
    await user.click(within(dialog).getByRole('button', { name: '取消' }))
    expect(restoredView.state.doc.toString()).toBe('print("local-edit")')

    // 确认覆盖后写入历史源码。
    await user.click(within(panel).getByRole('button', { name: '载入编辑器' }))
    const confirmDialog = await within(panel).findByRole('alertdialog', { name: '确认覆盖当前代码' })
    await user.click(within(confirmDialog).getByRole('button', { name: '确认覆盖' }))
    const overwrittenBox = await screen.findByRole('textbox', { name: 'Python 源码' })
    const overwrittenView = EditorView.findFromDOM(overwrittenBox)
    if (!overwrittenView) throw new Error('找不到覆盖后的编辑器实例')
    expect(overwrittenView.state.doc.toString()).toBe('print("from-history")')
  })
})
