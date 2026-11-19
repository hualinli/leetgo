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

it('restores an account-scoped draft, preserves it on conflict, and clears it on publication', async () => {
  const token = signInAs('admin-a')
  const createRequests: unknown[] = []
  const published = { no: 2, slug: 'add-pair', title: '两数相加', difficulty: 'DIFFICULTY_MEDIUM', tags: ['数学', '入门'] }
  const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const path = String(input)
    if (path === '/v1/admin/access') return json({})
    if (path === '/v1/problems') {
      return json({ problems: createRequests.length >= 2 ? [published] : [] })
    }
    if (path === '/v1/admin/problems') {
      expect(init?.method).toBe('POST')
      expect(new Headers(init?.headers).get('Authorization')).toBe(`Bearer ${token}`)
      createRequests.push(JSON.parse(String(init?.body)))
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
  await user.click(screen.getByRole('button', { name: '发布题目' }))
  expect(await screen.findByText('此 Slug 已被使用，请换一个。')).toBeInTheDocument()
  expect(screen.getByLabelText('Slug')).toHaveValue('sum')
  expect(window.localStorage.getItem('leetgo.admin.problem-draft.v1:admin-a')).not.toBeNull()
  expect(createRequests[0]).toEqual({
    title: '两数相加', slug: 'sum', difficulty: 'DIFFICULTY_MEDIUM', tags: ['数学', '入门'],
    statementMd: '# 题面\n求和。', timeLimitMs: 2000, memoryLimitKb: 65536,
    samples: [{ input: ' 1 2\n', expectedOutput: '3\n' }, { input: '7 8\n', expectedOutput: '15\n' }],
    templates: { python: 'import sys\n' },
  })

  fireEvent.change(screen.getByLabelText('Slug'), { target: { value: 'add-pair' } })
  await user.click(screen.getByRole('button', { name: '发布题目' }))

  expect(await screen.findByRole('link', { name: '查看新题详情' })).toHaveAttribute('href', '/problems/add-pair')
  expect(await screen.findByRole('link', { name: '两数相加' })).toBeInTheDocument()
  expect(createRequests[1]).toMatchObject({ slug: 'add-pair' })
  expect(window.localStorage.getItem('leetgo.admin.problem-draft.v1:admin-a')).toBeNull()
})

it('lists published problems and follows the existing number cursor', async () => {
  signInAs('admin-a')
  const first = { no: 30, slug: 'on-page-one', title: '第一页的题目', difficulty: 'DIFFICULTY_EASY' }
  const second = { no: 31, slug: 'on-page-two', title: '第二页的题目', difficulty: 'DIFFICULTY_HARD' }
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    switch (String(input)) {
      case '/v1/admin/access': return json({})
      case '/v1/problems': return json({ problems: [first], nextAfterNo: 30 })
      case '/v1/problems?afterNo=30': return json({ problems: [second] })
      default: throw new Error(`unexpected request: ${input}`)
    }
  }))

  renderAdmin()
  const user = userEvent.setup()
  expect(await screen.findByRole('link', { name: '第一页的题目' })).toHaveAttribute('href', '/problems/on-page-one')
  await user.click(screen.getByRole('button', { name: '下一页' }))
  expect(await screen.findByRole('link', { name: '第二页的题目' })).toBeInTheDocument()
  await user.click(screen.getByRole('button', { name: '上一页' }))
  expect(await screen.findByRole('link', { name: '第一页的题目' })).toBeInTheDocument()
})

it('loads the current content and sends only edited fields when saving a version', async () => {
  const token = signInAs('admin-a')
  let problem = {
    no: 9, slug: 'edit-me', title: '待编辑题目', difficulty: 'DIFFICULTY_EASY',
    statementMd: '原题面。', samples: [{ input: '1 2\n', expectedOutput: '3\n' }],
  }
  const updates: unknown[] = []
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    switch (String(input)) {
      case '/v1/admin/access': return json({})
      case '/v1/problems': return json({ problems: [problem] })
      case '/v1/problems/edit-me': return json(problem)
      case '/v1/admin/problems/edit-me': {
        expect(init?.method).toBe('PATCH')
        expect(new Headers(init?.headers).get('Authorization')).toBe(`Bearer ${token}`)
        const patch: Partial<typeof problem> = JSON.parse(String(init?.body))
        updates.push(patch)
        if (updates.length === 1) return json({ message: '暂时无法保存' }, 503)
        problem = { ...problem, ...patch }
        return json(problem)
      }
      default: throw new Error(`unexpected request: ${input}`)
    }
  }))

  renderAdmin()
  const user = userEvent.setup()
  await user.click(await screen.findByRole('button', { name: '编辑 待编辑题目' }))
  const statement = await screen.findByLabelText('题面 Markdown')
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
  fireEvent.change(screen.getByLabelText('样例 1 预期输出'), { target: { value: '3' } })
  await user.click(screen.getByRole('button', { name: '保存新版本' }))
  expect(await screen.findByRole('link', { name: '查看更新后的题目' })).toBeInTheDocument()
  expect(updates[2]).toEqual({ samples: [{ input: '1 2\n', expectedOutput: '3' }], updateMask: 'samples' })
})

it('requires confirmation to archive and refreshes the published list on success', async () => {
  const token = signInAs('admin-a')
  const problem = { no: 12, slug: 'archive-me', title: '待下架题目', difficulty: 'DIFFICULTY_EASY' }
  let requests = 0
  let archived = false
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    switch (String(input)) {
      case '/v1/admin/access': return json({})
      case '/v1/problems': return json({ problems: archived ? [] : [problem] })
      case '/v1/admin/problems/archive-me':
        expect(init?.method).toBe('DELETE')
        expect(new Headers(init?.headers).get('Authorization')).toBe(`Bearer ${token}`)
        expect(init?.body).toBeUndefined()
        requests += 1
        if (requests === 1) return json({ message: '暂时无法下架' }, 503)
        archived = true
        return json({})
      default: throw new Error(`unexpected request: ${input}`)
    }
  }))

  renderAdmin()
  const user = userEvent.setup()
  const archive = await screen.findByRole('button', { name: '下架 待下架题目' })
  await user.click(archive)
  expect(screen.getByText('下架「待下架题目」？')).toBeInTheDocument()
  expect(requests).toBe(0)
  await user.click(screen.getByRole('button', { name: '取消' }))
  expect(screen.queryByRole('button', { name: '确认下架' })).not.toBeInTheDocument()
  expect(requests).toBe(0)

  await user.click(archive)
  await user.click(screen.getByRole('button', { name: '确认下架' }))
  expect(await screen.findByText('暂时无法下架')).toBeInTheDocument()
  expect(screen.getByRole('link', { name: '待下架题目' })).toBeInTheDocument()
  await user.click(screen.getByRole('button', { name: '确认下架' }))
  expect(await screen.findByText('暂无已发布题目。')).toBeInTheDocument()
  expect(screen.getByRole('status')).toHaveTextContent('已下架 12. 待下架题目')
  expect(screen.queryByRole('link', { name: '待下架题目' })).not.toBeInTheDocument()
  expect(requests).toBe(2)
})
