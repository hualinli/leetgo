import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { RouterProvider, createMemoryHistory, createRouter } from '@tanstack/react-router'
import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import { routeTree } from '../../../router'
import { SESSION_STORAGE_KEY } from '../../auth/session'

function signInAs(userId: string) {
  const accessToken = `header.${btoa(JSON.stringify({ sub: userId }))}.signature`
  window.localStorage.setItem(SESSION_STORAGE_KEY, JSON.stringify({
    accessToken,
    refreshToken: `${userId}.secret`,
    accessExpiresAt: new Date(Date.now() + 600_000).toISOString(),
  }))
  return accessToken
}

function renderAdmin(initialEntry = '/admin', defaultStaleTime?: number) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const router = createRouter({
    routeTree,
    context: { queryClient },
    history: createMemoryHistory({ initialEntries: [initialEntry] }),
    defaultStaleTime,
  })

  return {
    router,
    ...render(
      <QueryClientProvider client={queryClient}>
        <RouterProvider router={router} />
      </QueryClientProvider>,
    ),
  }
}

function json(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), { status })
}

it('restores an account-scoped draft with hidden and edge cases, preserves it on conflict, and clears it on publication', async () => {
  const token = signInAs('admin-a')
  const createRequests: unknown[] = []
  const published = {
    no: 2, slug: 'add-pair', title: '两数相加', difficulty: 'DIFFICULTY_MEDIUM',
    tags: ['数学', '入门'], status: 'PROBLEM_STATUS_PUBLISHED',
  }
  const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const path = String(input)
    if (path === '/v1/admin/access') return json({})
    if (path === '/v1/admin/problems') {
      if (!init?.method || init.method === 'GET') {
        expect(new Headers(init?.headers).get('Authorization')).toBe(`Bearer ${token}`)
        return json({ problems: createRequests.length >= 2 ? [published] : [] })
      }
      expect(init.method).toBe('POST')
      expect(new Headers(init.headers).get('Authorization')).toBe(`Bearer ${token}`)
      createRequests.push(JSON.parse(String(init.body)))
      return createRequests.length === 1
        ? json({ reason: 'PROBLEM_SLUG_EXISTS' }, 409)
        : json(published)
    }
    throw new Error(`unexpected request: ${path}`)
  })
  vi.stubGlobal('fetch', fetchMock)

  const user = userEvent.setup()
  const first = renderAdmin()
  expect(await screen.findByRole('link', { name: '题库管理' })).toHaveAttribute('aria-current', 'page')
  await user.click(await screen.findByRole('button', { name: '新建题目' }))
  await user.click(screen.getByRole('button', { name: '发布题目' }))
  expect(await screen.findByText('请输入题面。')).toBeInTheDocument()
  expect(createRequests).toHaveLength(0)

  fireEvent.change(screen.getByLabelText('标题'), { target: { value: '两数相加' } })
  fireEvent.change(screen.getByLabelText('Slug'), { target: { value: 'sum' } })
  await user.selectOptions(screen.getByLabelText('难度'), 'DIFFICULTY_MEDIUM')
  fireEvent.change(screen.getByLabelText('标签'), { target: { value: '数学，入门' } })
  fireEvent.change(screen.getByLabelText('题面 Markdown'), { target: { value: '# 题面\n求和。' } })
  fireEvent.change(screen.getByLabelText('样例 1 输入'), { target: { value: ' 1 2\n' } })
  fireEvent.change(screen.getByLabelText('样例 1 预期输出'), { target: { value: '3\n' } })
  await user.click(screen.getByRole('button', { name: '添加样例' }))
  fireEvent.change(screen.getByLabelText('样例 2 输入'), { target: { value: '7 8\n' } })
  fireEvent.change(screen.getByLabelText('样例 2 预期输出'), { target: { value: '15\n' } })

  await user.click(screen.getByRole('tab', { name: /隐藏用例/ }))
  expect(screen.getByText(/暂无隐藏用例/)).toBeInTheDocument()
  await user.click(screen.getByRole('button', { name: '添加隐藏用例' }))
  fireEvent.change(screen.getByLabelText('隐藏用例 1 输入'), { target: { value: '100 200\n' } })
  fireEvent.change(screen.getByLabelText('隐藏用例 1 预期输出'), { target: { value: '300\n' } })

  await user.click(screen.getByRole('tab', { name: /边界用例/ }))
  await user.click(screen.getByRole('button', { name: '添加边界用例' }))
  fireEvent.change(screen.getByLabelText('边界用例 1 输入'), { target: { value: '-1 1\n' } })
  fireEvent.change(screen.getByLabelText('边界用例 1 预期输出'), { target: { value: '0\n' } })

  await user.click(screen.getByText('起始代码模板（可选）'))
  fireEvent.change(screen.getByLabelText('Python 模板'), { target: { value: 'import sys\n' } })
  expect(await screen.findByText('草稿已保存在此浏览器')).toBeInTheDocument()
  first.unmount()

  signInAs('admin-b')
  const otherAccount = renderAdmin()
  expect(await screen.findByRole('button', { name: '新建题目' })).toBeInTheDocument()
  expect(screen.queryByLabelText('标题')).not.toBeInTheDocument()
  otherAccount.unmount()

  signInAs('admin-a')
  renderAdmin()
  expect(await screen.findByLabelText('标题')).toHaveValue('两数相加')
  expect(screen.getByLabelText('样例 2 预期输出')).toHaveValue('15\n')
  await user.click(screen.getByRole('tab', { name: /隐藏用例/ }))
  expect(screen.getByLabelText('隐藏用例 1 输入')).toHaveValue('100 200\n')
  await user.click(screen.getByRole('tab', { name: /边界用例/ }))
  expect(screen.getByLabelText('边界用例 1 预期输出')).toHaveValue('0\n')

  await user.click(screen.getByRole('button', { name: '发布题目' }))
  expect(await screen.findByText('此 Slug 已被使用，请换一个。')).toBeInTheDocument()
  expect(screen.getByLabelText('Slug')).toHaveValue('sum')
  expect(window.localStorage.getItem('leetgo.admin.problem-draft.v1:admin-a')).not.toBeNull()
  expect(createRequests[0]).toEqual({
    title: '两数相加', slug: 'sum', enableFunctionMode: false, difficulty: 'DIFFICULTY_MEDIUM', tags: ['数学', '入门'],
    statementMd: '# 题面\n求和。', timeLimitMs: 2000, memoryLimitKb: 65536,
    samples: [{ input: ' 1 2\n', expectedOutput: '3\n' }, { input: '7 8\n', expectedOutput: '15\n' }],
    hiddenCases: [{ input: '100 200\n', expectedOutput: '300\n' }],
    edgeCases: [{ input: '-1 1\n', expectedOutput: '0\n' }],
    templates: { python: 'import sys\n' },
  })

  fireEvent.change(screen.getByLabelText('Slug'), { target: { value: 'add-pair' } })
  await user.click(screen.getByRole('button', { name: '发布题目' }))

  expect(await screen.findByRole('link', { name: '查看新题详情' })).toHaveAttribute('href', '/problems/add-pair')
  expect(await screen.findByRole('link', { name: '两数相加' })).toBeInTheDocument()
  expect(createRequests[1]).toMatchObject({ slug: 'add-pair' })
  expect(window.localStorage.getItem('leetgo.admin.problem-draft.v1:admin-a')).toBeNull()
})

it('restores legacy localStorage drafts without hiddenCases or edgeCases', async () => {
  signInAs('admin-legacy')
  window.localStorage.setItem('leetgo.admin.problem-draft.v1:admin-legacy', JSON.stringify({
    title: '旧草稿题目',
    slug: 'legacy-draft',
    difficulty: 'DIFFICULTY_EASY',
    tags: '',
    statementMd: '旧题面。',
    timeLimitMs: '1000',
    memoryLimitKb: '65536',
    samples: [{ input: '1\n', expectedOutput: '2\n' }],
    pythonTemplate: '',
    goTemplate: '',
  }))
  const createRequests: unknown[] = []
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    switch (String(input)) {
      case '/v1/admin/access': return json({})
      case '/v1/admin/problems':
        if (!init?.method || init.method === 'GET') return json({ problems: [] })
        createRequests.push(JSON.parse(String(init.body)))
        return json({ no: 5, slug: 'legacy-draft', title: '旧草稿题目', difficulty: 'DIFFICULTY_EASY', status: 'PROBLEM_STATUS_PUBLISHED' })
      default: throw new Error(`unexpected request: ${input}`)
    }
  }))

  const user = userEvent.setup()
  renderAdmin()
  expect(await screen.findByLabelText('标题')).toHaveValue('旧草稿题目')
  await user.click(screen.getByRole('button', { name: '发布题目' }))
  expect(await screen.findByRole('link', { name: '查看新题详情' })).toBeInTheDocument()
  expect(createRequests[0]).toMatchObject({
    slug: 'legacy-draft',
    hiddenCases: [],
    edgeCases: [],
  })
})

it('keeps case values intact when collapsing and expanding cards', async () => {
  signInAs('admin-collapse')
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    switch (String(input)) {
      case '/v1/admin/access': return json({})
      case '/v1/admin/problems': return json({ problems: [] })
      default: throw new Error(`unexpected request: ${input}`)
    }
  }))

  const user = userEvent.setup()
  renderAdmin()
  await user.click(await screen.findByRole('button', { name: '新建题目' }))
  fireEvent.change(screen.getByLabelText('样例 1 输入'), { target: { value: 'keep-me\n' } })
  await user.click(screen.getByRole('button', { name: '收起样例 1' }))
  expect(screen.getByLabelText('样例 1 输入')).not.toBeVisible()
  await user.click(screen.getByRole('button', { name: '展开样例 1' }))
  expect(screen.getByLabelText('样例 1 输入')).toBeVisible()
  expect(screen.getByLabelText('样例 1 输入')).toHaveValue('keep-me\n')
})

it('lists admin problems and follows the existing number cursor', async () => {
  signInAs('admin-a')
  const first = { no: 30, slug: 'on-page-one', title: '第一页的题目', difficulty: 'DIFFICULTY_EASY', status: 'PROBLEM_STATUS_PUBLISHED' }
  const second = { no: 31, slug: 'on-page-two', title: '第二页的题目', difficulty: 'DIFFICULTY_HARD', status: 'PROBLEM_STATUS_ARCHIVED' }
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    switch (String(input)) {
      case '/v1/admin/access': return json({})
      case '/v1/admin/problems': return json({ problems: [first], nextAfterNo: 30 })
      case '/v1/admin/problems?afterNo=30': return json({ problems: [second] })
      default: throw new Error(`unexpected request: ${input}`)
    }
  }))

  renderAdmin()
  const user = userEvent.setup()
  expect(await screen.findByRole('link', { name: '第一页的题目' })).toHaveAttribute('href', '/problems/on-page-one')
  await user.click(screen.getByRole('button', { name: '下一页' }))
  expect(await screen.findByText('第二页的题目')).toBeInTheDocument()
  expect(screen.queryByRole('link', { name: '第二页的题目' })).not.toBeInTheDocument()
  await user.click(screen.getByRole('button', { name: '上一页' }))
  expect(await screen.findByRole('link', { name: '第一页的题目' })).toBeInTheDocument()
})

it('loads admin problem details and sends minimal field-masked patches for statement, samples, hidden and edge cases', async () => {
  const token = signInAs('admin-a')
  let problem = {
    no: 9, slug: 'edit-me', title: '待编辑题目', difficulty: 'DIFFICULTY_EASY', version: 2,
    status: 'PROBLEM_STATUS_PUBLISHED',
    statementMd: '原题面。',
    samples: [{ input: '1 2\n', expectedOutput: '3\n' }],
    hiddenCases: [{ input: '10 20\n', expectedOutput: '30\n' }],
    edgeCases: [{ input: '0 0\n', expectedOutput: '0\n' }],
  }
  const updates: unknown[] = []
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    switch (String(input)) {
      case '/v1/admin/access': return json({})
      case '/v1/admin/problems': return json({ problems: [problem] })
      case '/v1/admin/problems/edit-me': {
        expect(new Headers(init?.headers).get('Authorization')).toBe(`Bearer ${token}`)
        if (!init?.method || init.method === 'GET') {
          return json(problem)
        }
        expect(init.method).toBe('PATCH')
        const patch: Partial<typeof problem> = JSON.parse(String(init.body))
        updates.push(patch)
        if (updates.length === 1) return json({ message: '暂时无法保存' }, 503)
        problem = { ...problem, ...patch, version: problem.version + 1 }
        return json(problem)
      }
      default: throw new Error(`unexpected request: ${input}`)
    }
  }))

  renderAdmin()
  const user = userEvent.setup()
  await user.click(await screen.findByRole('button', { name: '编辑 待编辑题目' }))
  const statement = await screen.findByLabelText('题面 Markdown')
  expect(screen.getByText('v2')).toBeInTheDocument()
  expect(statement).toHaveValue('原题面。')
  expect(screen.getByLabelText('样例 1 输入')).toHaveValue('1 2\n')
  expect(screen.queryByLabelText('Slug')).not.toBeInTheDocument()
  expect(screen.queryByLabelText('难度')).not.toBeInTheDocument()
  expect(screen.getByRole('button', { name: '保存新版本' })).toBeDisabled()

  fireEvent.change(statement, { target: { value: '  ' } })
  await user.click(screen.getByRole('button', { name: '保存新版本' }))
  expect(await screen.findByText('请输入题面。')).toBeInTheDocument()
  expect(updates).toHaveLength(0)

  fireEvent.change(statement, { target: { value: '新题面。\n' } })
  await user.click(screen.getByRole('button', { name: '保存新版本' }))
  expect(await screen.findByText('暂时无法保存')).toBeInTheDocument()
  expect(statement).toHaveValue('新题面。\n')
  expect(updates[0]).toEqual({ statementMd: '新题面。\n', updateMask: 'statementMd' })
  await user.click(screen.getByRole('button', { name: '保存新版本' }))
  expect(await screen.findByRole('link', { name: '查看更新后的题目' })).toHaveAttribute('href', '/problems/edit-me')

  await user.click(await screen.findByRole('button', { name: '编辑 待编辑题目' }))
  expect(await screen.findByLabelText('题面 Markdown')).toHaveValue('新题面。\n')
  expect(screen.getByText('v3')).toBeInTheDocument()
  await user.click(screen.getByRole('tab', { name: /隐藏用例/ }))
  fireEvent.change(screen.getByLabelText('隐藏用例 1 预期输出'), { target: { value: '30' } })
  await user.click(screen.getByRole('button', { name: '保存新版本' }))
  expect(await screen.findByRole('link', { name: '查看更新后的题目' })).toBeInTheDocument()
  expect(updates[2]).toEqual({ hiddenCases: [{ input: '10 20\n', expectedOutput: '30' }], updateMask: 'hiddenCases' })

  await user.click(await screen.findByRole('button', { name: '编辑 待编辑题目' }))
  expect(await screen.findByText('v4')).toBeInTheDocument()
  await user.click(screen.getByRole('tab', { name: /边界用例/ }))
  await user.click(screen.getByRole('button', { name: '删除边界用例 1' }))
  await user.click(screen.getByRole('button', { name: '保存新版本' }))
  expect(await screen.findByRole('link', { name: '查看更新后的题目' })).toBeInTheDocument()
  expect(updates[3]).toEqual({ edgeCases: [], updateMask: 'edgeCases' })
})

it('filters archived problems, supports editing while archived, restores them, and clears public list cache', async () => {
  const token = signInAs('admin-a')
  let problem = {
    no: 12,
    slug: 'archive-me',
    title: '待下架题目',
    difficulty: 'DIFFICULTY_EASY',
    status: 'PROBLEM_STATUS_PUBLISHED',
    version: 1,
    statementMd: '初始题面。',
    samples: [{ input: '1 2\n', expectedOutput: '3\n' }],
    hiddenCases: [],
    edgeCases: [],
  }
  let archiveRequests = 0
  let restoreRequests = 0
  let publicListFetches = 0

  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input)
    if (url === '/v1/admin/access') return json({})
    if (url === '/v1/users/me/problem-statuses') return json({ statuses: [] })
    if (url === '/v1/problems') {
      publicListFetches += 1
      return json({ problems: problem.status === 'PROBLEM_STATUS_PUBLISHED' ? [problem] : [] })
    }
    if (url === '/v1/admin/problems') {
      return json({ problems: [problem] })
    }
    if (url === '/v1/admin/problems?status=PROBLEM_STATUS_PUBLISHED') {
      return json({ problems: problem.status === 'PROBLEM_STATUS_PUBLISHED' ? [problem] : [] })
    }
    if (url === '/v1/admin/problems?status=PROBLEM_STATUS_ARCHIVED') {
      return json({ problems: problem.status === 'PROBLEM_STATUS_ARCHIVED' ? [problem] : [] })
    }
    if (url === '/v1/admin/problems/archive-me') {
      expect(new Headers(init?.headers).get('Authorization')).toBe(`Bearer ${token}`)
      if (!init?.method || init.method === 'GET') {
        return json(problem)
      }
      if (init.method === 'PATCH') {
        const patch = JSON.parse(String(init.body)) as Partial<typeof problem>
        problem = { ...problem, ...patch, version: problem.version + 1 }
        return json(problem)
      }
      if (init.method === 'DELETE') {
        expect(init.body).toBeUndefined()
        archiveRequests += 1
        if (archiveRequests === 1) return json({ message: '暂时无法下架' }, 503)
        problem = { ...problem, status: 'PROBLEM_STATUS_ARCHIVED' }
        return json({})
      }
    }
    if (url === '/v1/admin/problems/archive-me/restore') {
      expect(init?.method).toBe('POST')
      expect(new Headers(init?.headers).get('Authorization')).toBe(`Bearer ${token}`)
      expect(init?.body).toBeUndefined()
      restoreRequests += 1
      if (restoreRequests === 1) return json({ message: '暂时无法上架' }, 503)
      problem = { ...problem, status: 'PROBLEM_STATUS_PUBLISHED' }
      return json({})
    }
    throw new Error(`unexpected request: ${url}`)
  }))

  const { router } = renderAdmin('/', 60_000)
  const user = userEvent.setup()
  expect(await screen.findByRole('link', { name: '待下架题目' })).toBeInTheDocument()
  const fetchesBeforeAdmin = publicListFetches

  await router.navigate({ to: '/admin' })
  const archive = await screen.findByRole('button', { name: '下架 待下架题目' })
  await user.click(archive)
  expect(screen.getByText('下架「待下架题目」？')).toBeInTheDocument()
  await user.click(screen.getByRole('button', { name: '取消' }))
  expect(screen.queryByRole('button', { name: '确认下架' })).not.toBeInTheDocument()

  await user.click(archive)
  await user.click(screen.getByRole('button', { name: '确认下架' }))
  expect(await screen.findByText('暂时无法下架')).toBeInTheDocument()
  await user.click(screen.getByRole('button', { name: '确认下架' }))
  expect(await screen.findByRole('status')).toHaveTextContent('已下架 12. 待下架题目')
  expect(screen.queryByRole('link', { name: '待下架题目' })).not.toBeInTheDocument()
  expect(screen.getByText('待下架题目')).toBeInTheDocument()
  expect(screen.getByRole('button', { name: '重新上架 待下架题目' })).toBeInTheDocument()

  // 状态筛选：已发布列表为空，已下架列表可查看该题。
  await user.click(screen.getByRole('tab', { name: '已发布' }))
  expect(await screen.findByText('暂无已发布题目。')).toBeInTheDocument()
  await user.click(screen.getByRole('tab', { name: '已下架' }))
  expect(await screen.findByText('待下架题目')).toBeInTheDocument()

  // 下架期间仍可编辑并生成新版本，保存后仍维持已下架状态。
  await user.click(screen.getByRole('button', { name: '编辑 待下架题目' }))
  const statement = await screen.findByLabelText('题面 Markdown')
  expect(screen.getByText('已下架')).toBeInTheDocument()
  fireEvent.change(statement, { target: { value: '下架期更新后的题面。\n' } })
  await user.click(screen.getByRole('button', { name: '保存新版本' }))
  expect(await screen.findByRole('status')).toHaveTextContent('已更新 12. 待下架题目（当前仍为已下架状态）')
  expect(screen.queryByRole('link', { name: '查看更新后的题目' })).not.toBeInTheDocument()

  // 重新上架：先失败再成功，恢复为已发布并清理公开首页缓存。
  await user.click(screen.getByRole('button', { name: '重新上架 待下架题目' }))
  expect(await screen.findByText('暂时无法上架')).toBeInTheDocument()
  await user.click(screen.getByRole('button', { name: '重新上架 待下架题目' }))
  expect(await screen.findByRole('status')).toHaveTextContent('已上架 12. 待下架题目')
  expect(screen.getByRole('link', { name: '查看公开题目' })).toHaveAttribute('href', '/problems/archive-me')

  await user.click(screen.getByRole('tab', { name: '已发布' }))
  expect(await screen.findByRole('link', { name: '待下架题目' })).toBeInTheDocument()

  await user.click(screen.getByRole('link', { name: '公开题库' }))
  expect(await screen.findByRole('link', { name: '待下架题目' })).toBeInTheDocument()
  expect(publicListFetches).toBeGreaterThan(fetchesBeforeAdmin)
})

it('creates and edits a dual-mode problem with templates and drivers', async () => {
  const user = userEvent.setup()
  signInAs('admin-fn-1')
  const adminAccount = { id: 'admin-fn-1', email: 'admin@example.com', nickname: '管理员', role: 'admin' }
  let createdBody: Record<string, unknown> | undefined
  let patchedBody: Record<string, unknown> | undefined
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(String(input), 'http://localhost')
    const method = init?.method ?? 'GET'
    if (url.pathname === '/v1/admin/access') return json({ allowed: true })
    if (url.pathname === '/v1/auth/me') return json(adminAccount)
    if (url.pathname === '/v1/admin/problems' && method === 'GET') {
      return json(createdBody ? {
        problems: [{ slug: 'fn-demo', title: '核心代码演示', difficulty: 'DIFFICULTY_EASY', no: 31, status: 'PROBLEM_STATUS_PUBLISHED' }],
      } : { problems: [] })
    }
    if (url.pathname === '/v1/admin/problems' && method === 'POST') {
      createdBody = JSON.parse(String(init?.body))
      return json({ ...createdBody, modes: ['stdin_stdout', 'function'], no: 31 })
    }
    if (url.pathname === '/v1/admin/problems/fn-demo' && method === 'GET') {
      return json({
        slug: 'fn-demo',
        title: '核心代码演示',
        difficulty: 'DIFFICULTY_EASY',
        modes: ['stdin_stdout', 'function'],
        statementMd: '原题面',
        timeLimitMs: 2000,
        memoryLimitKb: 65536,
        no: 31,
        version: 1,
        status: 'PROBLEM_STATUS_PUBLISHED',
        samples: [{ input: '2\n1 2', expectedOutput: '3' }],
        hiddenCases: [],
        edgeCases: [],
        templates: { python: 'class Solution:\n    pass', go: 'func add(a []int) int { return 0 }' },
        drivers: { python: 'def run(m, s): return "3"', go: 'package main\nfunc leetgoRun(s string) (string, error) { return "3", nil }' },
      })
    }
    if (url.pathname === '/v1/admin/problems/fn-demo' && method === 'PATCH') {
      patchedBody = JSON.parse(String(init?.body))
      return json({
        slug: 'fn-demo',
        title: '核心代码演示',
        difficulty: 'DIFFICULTY_EASY',
        modes: ['stdin_stdout', 'function'],
        statementMd: '原题面',
        timeLimitMs: 2000,
        memoryLimitKb: 65536,
        no: 31,
      })
    }
    return json({})
  }))

  renderAdmin('/admin')
  await user.click(await screen.findByRole('button', { name: '新建题目' }))
  await user.type(screen.getByLabelText('标题'), '核心代码演示')
  await user.type(screen.getByLabelText('Slug'), 'fn-demo')
  await user.click(screen.getByLabelText('同时开启核心代码（LeetCode）模式'))
  await user.type(screen.getByLabelText('题面 Markdown'), '计算和。')
  fireEvent.change(screen.getByLabelText('样例 1 输入'), { target: { value: '2\n1 2' } })
  fireEvent.change(screen.getByLabelText('样例 1 预期输出'), { target: { value: '3' } })

  // 缺少模板和 Driver 时拦截提交。
  await user.click(screen.getByRole('button', { name: '发布题目' }))
  expect(await screen.findByText('核心代码模式需要填写 Python 起始模板。')).toBeInTheDocument()
  expect(screen.getByText('核心代码模式需要填写 Go Driver。')).toBeInTheDocument()

  fireEvent.change(screen.getByLabelText('Python 模板'), { target: { value: 'class Solution:\n    pass' } })
  fireEvent.change(screen.getByLabelText('Go 模板'), { target: { value: 'func add(a []int) int { return 0 }' } })
  fireEvent.change(screen.getByLabelText('Python Driver'), { target: { value: 'def run(m, s): return "3"' } })
  fireEvent.change(screen.getByLabelText('Go Driver'), { target: { value: 'package main\nfunc leetgoRun(s string) (string, error) { return "3", nil }' } })
  await user.click(screen.getByRole('button', { name: '发布题目' }))
  expect(await screen.findByRole('status')).toHaveTextContent('已发布 31. 核心代码演示')
  expect(createdBody).toMatchObject({
    enableFunctionMode: true,
    templates: { python: 'class Solution:\n    pass', go: 'func add(a []int) int { return 0 }' },
    drivers: { python: 'def run(m, s): return "3"', go: 'package main\nfunc leetgoRun(s string) (string, error) { return "3", nil }' },
  })

  await user.click(screen.getByRole('button', { name: '编辑 核心代码演示' }))
  const pyDriverEdit = await screen.findByLabelText('Python Driver')
  expect(screen.getByText('核心代码 / ACM')).toBeInTheDocument()
  fireEvent.change(pyDriverEdit, { target: { value: 'def run(m, s): return "updated"' } })
  await user.click(screen.getByRole('button', { name: '保存新版本' }))
  expect(await screen.findByRole('status')).toHaveTextContent('已更新 31. 核心代码演示')
  expect(patchedBody).toMatchObject({
    updateMask: 'drivers',
    drivers: { python: 'def run(m, s): return "updated"' },
  })
})
