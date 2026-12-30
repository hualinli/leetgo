import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { RouterProvider, createMemoryHistory, createRouter } from '@tanstack/react-router'
import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import { routeTree } from '../../router'
import { SESSION_STORAGE_KEY } from '../auth/session'

function signInAs(userId: string) {
  const accessToken = `header.${btoa(JSON.stringify({ sub: userId }))}.signature`
  window.localStorage.setItem(SESSION_STORAGE_KEY, JSON.stringify({
    accessToken,
    refreshToken: `${userId}.secret`,
    accessExpiresAt: new Date(Date.now() + 600_000).toISOString(),
  }))
  return accessToken
}

function renderAdmin() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const router = createRouter({
    routeTree,
    context: { queryClient },
    history: createMemoryHistory({ initialEntries: ['/admin'] }),
  })
  return render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  )
}

function json(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), { status })
}

const sampleReadyJob = {
  id: 'job-ready-1',
  prompt: '出一道滑动窗口最小子数组长度题',
  difficulty: 'DIFFICULTY_MEDIUM',
  tags: ['滑动窗口', '双指针'],
  status: 'ready_for_review',
  currentStage: 'done',
  repairRounds: 1,
  draft: {
    slug: 'min-subarray-window',
    title: '最小子数组窗口',
    difficulty: 'DIFFICULTY_MEDIUM',
    tags: ['滑动窗口', '双指针'],
    statementMd: '## 题目描述\n给定正整数数组，求最小长度。\n',
    timeLimitMs: 2000,
    memoryLimitKb: 65536,
    samples: [{ input: '3 5\n1 2 3\n', expectedOutput: '2\n' }],
    hiddenCases: [{ input: '4 10\n2 3 4 5\n', expectedOutput: '3\n' }],
    edgeCases: [{ input: '1 1\n1\n', expectedOutput: '1\n' }],
    optimalLanguage: 'go',
    optimalSource: 'package main\nfunc main() {}\n',
    bruteLanguage: 'python',
    bruteSource: 'print(1)\n',
    generatorSource: 'print("small 1")\n',
  },
  report: {
    s4Passed: true,
    smallCasesMatched: 7,
    largeCasesPassed: 2,
    optimalMaxTimeMs: 14,
    totalCaseBytes: 4096,
    s6BlindPassed: true,
    s6BlindVerdict: 'AC',
    s6BlindDetail: '盲解 (go) 一次 AC',
    repairRounds: 1,
    totalTokens: 1200,
    stages: [
      { stage: 's1_contract', round: 0, status: 'ok', durationMs: 800, detail: 'slug=min-subarray-window' },
      { stage: 's4_verify', round: 1, status: 'ok', durationMs: 1200, detail: 'small_matched=7' },
    ],
  },
}

it('creates an authoring job, previews report/draft, loads into editor, publishes, and discards', async () => {
  signInAs('admin-author')
  let currentJob = structuredClone(sampleReadyJob)
  const publishBodies: unknown[] = []
  const createBodies: unknown[] = []
  const batchBodies: unknown[] = []

  const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input)
    if (url === '/v1/admin/access') return json({})
    if (url.startsWith('/v1/admin/problems')) return json({ problems: [] })
    if (url === '/v1/admin/authoring/presets' && (!init?.method || init.method === 'GET')) {
      return json({
        presets: [
          {
            rank: 1, slug: 'two-sum', title: '两数之和', category: '哈希',
            difficulty: 'DIFFICULTY_EASY', archetype: 'standard', prompt: '两数之和',
            existingProblemSlug: 'two-sum',
          },
          {
            rank: 35, slug: 'lru-cache', title: 'LRU 缓存', category: '链表',
            difficulty: 'DIFFICULTY_MEDIUM', archetype: 'design', prompt: 'LRU 缓存',
          },
        ],
      })
    }
    if (url === '/v1/admin/authoring/presets/batch' && init?.method === 'POST') {
      batchBodies.push(JSON.parse(String(init.body)))
      return json({
        createdJobs: [{ id: currentJob.id, prompt: 'LRU 缓存', status: 'queued' }],
        skippedSlugs: ['two-sum'],
      })
    }
    if (url.startsWith('/v1/admin/authoring/jobs?') && (!init?.method || init.method === 'GET')) {
      return json({
        jobs: [{
          id: currentJob.id,
          prompt: currentJob.prompt,
          status: currentJob.status,
          currentStage: currentJob.currentStage,
          draftSlug: currentJob.draft.slug,
          draftTitle: currentJob.draft.title,
          s4Passed: true,
          s6BlindPassed: true,
        }],
      })
    }
    if (url === '/v1/admin/authoring/jobs' && init?.method === 'POST') {
      createBodies.push(JSON.parse(String(init.body)))
      return json({ job: currentJob })
    }
    if (url === `/v1/admin/authoring/jobs/${currentJob.id}` && (!init?.method || init.method === 'GET')) {
      return json({ job: currentJob })
    }
    if (url === `/v1/admin/authoring/jobs/${currentJob.id}/publish` && init?.method === 'POST') {
      publishBodies.push(JSON.parse(String(init.body)))
      currentJob = { ...currentJob, status: 'published' }
      return json({
        job: currentJob,
        problem: { no: 101, slug: 'custom-window', title: '最小子数组窗口' },
      })
    }
    if (url === `/v1/admin/authoring/jobs/${currentJob.id}/discard` && init?.method === 'POST') {
      currentJob = { ...currentJob, status: 'discarded' }
      return json({ job: currentJob })
    }
    throw new Error(`unexpected fetch: ${init?.method ?? 'GET'} ${url}`)
  })
  vi.stubGlobal('fetch', fetchMock)

  const user = userEvent.setup()
  renderAdmin()

  await user.click(await screen.findByRole('button', { name: 'AI 自动出题' }))
  expect(await screen.findByText('S4 沙箱双解对拍')).toBeInTheDocument()
  expect(screen.getByText('AC 通过')).toBeInTheDocument()
  expect(screen.getByText(/给定正整数数组，求最小长度/)).toBeInTheDocument()

  // 创建新出题任务
  fireEvent.change(screen.getByLabelText('题名 / 考点需求'), { target: { value: '前缀和子数组计数' } })
  fireEvent.change(screen.getByLabelText('期望标签（逗号分隔，可选）'), { target: { value: '前缀和，哈希表' } })
  await user.click(screen.getByRole('button', { name: '开始生成题目' }))
  expect(createBodies).toHaveLength(1)
  expect(createBodies[0]).toMatchObject({
    prompt: '前缀和子数组计数',
    tags: ['前缀和', '哈希表'],
  })

  // 测试一键发布（带 Slug 覆盖）
  fireEvent.change(screen.getByLabelText('发布 Slug（可覆盖）'), { target: { value: 'custom-window' } })
  await user.click(screen.getByRole('button', { name: '一键发布' }))
  expect(await screen.findByText(/已一键发布新题/)).toBeInTheDocument()
  expect(publishBodies[0]).toEqual({ slug: 'custom-window' })

  // 测试 Hot 100 榜单模板批量投递
  await user.click(screen.getByRole('tab', { name: 'Hot 100 榜单模板' }))
  expect(await screen.findByText('LRU 缓存')).toBeInTheDocument()
  await user.click(screen.getByRole('button', { name: '一键生成全部缺失 Hot 100' }))
  expect(batchBodies).toEqual([{ all: true }])
  expect(await screen.findByText(/已投递 1 道出题任务/)).toBeInTheDocument()

  // 重置为 ready_for_review 测试「废弃」与「载入出题表单微调」
  currentJob = structuredClone(sampleReadyJob)
  await user.click(screen.getByRole('button', { name: '刷新' }))
  await user.click(await screen.findByRole('button', { name: '废弃' }))
  expect(await screen.findAllByText('已废弃')).not.toHaveLength(0)

  currentJob = structuredClone(sampleReadyJob)
  await user.click(screen.getByRole('button', { name: '刷新' }))
  await user.click(await screen.findByRole('button', { name: '载入出题表单微调' }))
  expect(await screen.findByLabelText('标题')).toHaveValue('最小子数组窗口')
  expect(screen.getByLabelText('Slug')).toHaveValue('min-subarray-window')
})
