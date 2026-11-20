import { QueryClientProvider } from '@tanstack/react-query'
import {
  RouterProvider,
  createMemoryHistory,
  createRouter,
} from '@tanstack/react-router'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { routeTree } from '../router'
import type {
  TokenPairResponse,
  UserProfileResponse,
} from '../features/auth/types'
import { SESSION_STORAGE_KEY } from '../features/auth/session'
import { queryClient } from '../lib/query-client'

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

function storeSession(session: TokenPairResponse = tokens) {
  window.localStorage.setItem(SESSION_STORAGE_KEY, JSON.stringify(session))
}

function renderApp(path = '/login') {
  // The app uses this singleton in session.ts, the route guards, and the
  // provider. A per-test client would hide sign-out cache interactions.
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

  return { queryClient, router }
}

describe('login flow', () => {
  it('submits a verification request without displaying a returned code', async () => {
    const fetchMock = vi.fn(async () => json({ simulatedCode: '004219' }))
    vi.stubGlobal('fetch', fetchMock)
    renderApp('/register')

    const user = userEvent.setup()
    await screen.findByRole('heading', { name: '创建 LeetGo 账号' })
    await user.type(screen.getByLabelText('邮箱'), 'ada@example.com')
    await user.click(screen.getByRole('button', { name: '获取验证码' }))

    expect(await screen.findByText('验证码发送请求已提交')).toBeInTheDocument()
    expect(screen.queryByText(/004219/)).not.toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledTimes(1)
  })

  it('returns to the problem list after sign-in and links to the account page', async () => {
    const fetchMock = vi.fn(
      async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input)
        if (url === '/v1/auth/login') {
          expect(init?.method).toBe('POST')
          expect(JSON.parse(String(init?.body))).toEqual({
            email: 'ada@example.com',
            password: 'correct horse',
          })
          return json(tokens)
        }
        if (url === '/v1/users/me') {
          expect(new Headers(init?.headers).get('Authorization')).toBe(
            'Bearer access-token',
          )
          return json(profile)
        }
        if (url === '/v1/problems') return json({ problems: [] })
        throw new Error(`unexpected request: ${url}`)
      },
    )
    vi.stubGlobal('fetch', fetchMock)

    const { router } = renderApp()
    const user = userEvent.setup()

    await screen.findByRole('heading', { name: '登录 LeetGo' })
    await user.type(screen.getByLabelText('邮箱'), 'ada@example.com')
    await user.type(screen.getByLabelText('密码'), 'correct horse')
    await user.click(screen.getByRole('button', { name: '登录' }))

    expect(await screen.findByRole('heading', { name: '题库' })).toBeInTheDocument()
    expect(router.state.location.pathname).toBe('/')
    await user.click(await screen.findByRole('link', { name: '我的账户' }))
    expect(
      await screen.findByRole('heading', { name: '你好，Ada' }),
    ).toBeInTheDocument()
    expect(router.state.location.pathname).toBe('/account')
    expect(screen.getAllByText('ada@example.com').length).toBeGreaterThan(0)
    expect(await screen.findByText('已登录')).toBeInTheDocument()
    expect(window.localStorage.length).toBe(1)
    expect(fetchMock.mock.calls.map(([path]) => path)).toEqual([
      '/v1/auth/login', '/v1/problems', '/v1/users/me',
    ])
  })

  it('uses the administrator destination returned by login', async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const path = String(input)
      if (path === '/v1/auth/login') return json({ ...tokens, redirectTo: '/admin' })
      if (path === '/v1/admin/access') {
        expect(new Headers(init?.headers).get('Authorization')).toBe('Bearer access-token')
        return json({})
      }
      if (path === '/v1/problems') return json({ problems: [] })
      throw new Error(`unexpected request: ${path}`)
    })
    vi.stubGlobal('fetch', fetchMock)

    const { router } = renderApp('/login?redirect=%2Fproblems')
    const user = userEvent.setup()
    await screen.findByRole('heading', { name: '登录 LeetGo' })
    await user.type(screen.getByLabelText('邮箱'), 'ada@example.com')
    await user.type(screen.getByLabelText('密码'), 'correct horse')
    await user.click(screen.getByRole('button', { name: '登录' }))

    expect(await screen.findByRole('heading', { name: '管理后台' })).toBeInTheDocument()
    expect(await screen.findByText('暂无已发布题目。')).toBeInTheDocument()
    expect(router.state.location.pathname).toBe('/admin')
    expect(fetchMock.mock.calls.map(([path]) => path)).toEqual([
      '/v1/auth/login', '/v1/admin/access', '/v1/problems',
    ])
    expect(JSON.parse(window.localStorage.getItem(SESSION_STORAGE_KEY) ?? '{}')).toEqual(tokens)
  })

  it('preserves the admin destination when a visitor needs to sign in', async () => {
    const fetchMock = vi.fn()
    vi.stubGlobal('fetch', fetchMock)
    const { router } = renderApp('/admin')

    expect(await screen.findByRole('heading', { name: '登录 LeetGo' })).toBeInTheDocument()
    expect(router.state.location.pathname).toBe('/login')
    expect(router.state.location.search).toMatchObject({ redirect: '/admin' })
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it.each([
    { status: 200, path: '/admin', heading: '管理后台' },
    { status: 403, path: '/', heading: '题库' },
    { status: 503, path: '/admin', heading: '页面加载失败' },
  ])('checks access on direct navigation to /admin ($status)', async ({ status, path, heading }) => {
    storeSession()
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input)
      if (url === '/v1/admin/access') return json({}, status)
      if (url === '/v1/users/me') return json(profile)
      if (url === '/v1/problems') return json({ problems: [] })
      throw new Error(`unexpected request: ${url}`)
    })
    vi.stubGlobal('fetch', fetchMock)

    const { router } = renderApp('/admin')

    expect(await screen.findByRole('heading', { name: heading })).toBeInTheDocument()
    expect(router.state.location.pathname).toBe(path)
    expect(fetchMock).toHaveBeenNthCalledWith(1, '/v1/admin/access', expect.anything())
    expect(window.localStorage.getItem(SESSION_STORAGE_KEY)).not.toBeNull()
  })

  it('edits the profile and changes the password from the account page', async () => {
    storeSession()
    const updated = {
      ...profile,
      nickname: 'Ada Lovelace',
      avatarUrl: 'https://example.com/ada.png',
    }
    const fetchMock = vi.fn(
      async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input)
        const method = init?.method ?? 'GET'
        if (url === '/v1/users/me' && method === 'GET') return json(profile)
        if (url === '/v1/users/me' && method === 'PATCH') {
          expect(JSON.parse(String(init?.body))).toEqual({
            updateMask: 'nickname,avatarUrl',
            nickname: 'Ada Lovelace',
            avatarUrl: 'https://example.com/ada.png',
          })
          return json(updated)
        }
        if (url === '/v1/auth/change-password') {
          expect(JSON.parse(String(init?.body))).toEqual({
            oldPassword: 'old-password',
            newPassword: 'new-password',
          })
          return json({})
        }
        throw new Error(`unexpected request: ${method} ${url}`)
      },
    )
    vi.stubGlobal('fetch', fetchMock)

    renderApp('/account')
    const user = userEvent.setup()
    expect(
      await screen.findByRole('heading', { name: '你好，Ada' }),
    ).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: '编辑资料' }))
    await user.clear(screen.getByLabelText('昵称'))
    await user.type(screen.getByLabelText('昵称'), 'Ada Lovelace')
    await user.type(
      screen.getByLabelText('头像地址'),
      'https://example.com/ada.png',
    )
    await user.click(screen.getByRole('button', { name: '保存' }))

    expect(
      await screen.findByRole('heading', { name: '你好，Ada Lovelace' }),
    ).toBeInTheDocument()
    expect(screen.getByText('资料已更新')).toBeInTheDocument()

    await user.type(screen.getByLabelText('当前密码'), 'old-password')
    await user.type(screen.getByLabelText('新密码'), 'new-password')
    await user.type(screen.getByLabelText('确认新密码'), 'new-password')
    await user.click(screen.getByRole('button', { name: '更新密码' }))

    expect(
      await screen.findByRole('heading', { name: '登录 LeetGo' }),
    ).toBeInTheDocument()
    expect(window.localStorage.getItem(SESSION_STORAGE_KEY)).toBeNull()
  })

  it('does not save an unchanged profile form', async () => {
    storeSession()
    let patches = 0
    const fetchMock = vi.fn(
      async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input)
        const method = init?.method ?? 'GET'
        if (url === '/v1/users/me' && method === 'GET') return json(profile)
        if (url === '/v1/users/me' && method === 'PATCH') {
          patches += 1
          return json(profile)
        }
        throw new Error(`unexpected request: ${method} ${url}`)
      },
    )
    vi.stubGlobal('fetch', fetchMock)

    renderApp('/account')
    const user = userEvent.setup()
    expect(
      await screen.findByRole('heading', { name: '你好，Ada' }),
    ).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: '编辑资料' }))
    await user.click(screen.getByRole('button', { name: '保存' }))

    await screen.findByRole('button', { name: '编辑资料' })
    expect(patches).toBe(0)
  })

  it('shows the public problem list on the homepage without requiring login', async () => {
    const fetchMock = vi.fn(async () => json({
      problems: [{
        slug: 'range-sum-queries',
        title: '区间和查询',
        difficulty: 'DIFFICULTY_EASY',
        tags: ['数组', '前缀和'],
        no: 2,
      }],
      nextAfterNo: 2,
    }))
    vi.stubGlobal('fetch', fetchMock)
    const { router } = renderApp('/')

    expect(await screen.findByRole('heading', { name: '题库' })).toBeInTheDocument()
    expect(router.state.location.pathname).toBe('/')
    expect(await screen.findByRole('link', { name: '登录' })).toHaveAttribute('href', '/login')
    expect(fetchMock).toHaveBeenCalledTimes(1)
    expect(fetchMock).toHaveBeenCalledWith('/v1/problems', expect.anything())
    expect(screen.getByRole('link', { name: /区间和查询/ })).toHaveAttribute('href', '/problems/range-sum-queries')
    expect(screen.getByRole('link', { name: '前缀和' })).toHaveAttribute('href', '/?tag=%E5%89%8D%E7%BC%80%E5%92%8C')
    expect(screen.getByRole('link', { name: '下一页' })).toHaveAttribute('href', '/?afterNo=2')
    expect(screen.getByText('2', { selector: 'span' })).toBeInTheDocument()
    await userEvent.setup().click(screen.getByRole('link', { name: '前缀和' }))
    expect(await screen.findByText('标签：前缀和')).toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledWith('/v1/problems?tag=%E5%89%8D%E7%BC%80%E5%92%8C', expect.anything())
    expect(screen.getByRole('link', { name: '下一页' }).getAttribute('href')).toContain('tag=%E5%89%8D%E7%BC%80%E5%92%8C')
  })

  it('preserves the cursor and tag from legacy problem list links', async () => {
    const fetchMock = vi.fn(async () => json({ problems: [] }))
    vi.stubGlobal('fetch', fetchMock)
    const { router } = renderApp('/problems?afterNo=2&tag=arrays')

    expect(await screen.findByRole('heading', { name: '题库' })).toBeInTheDocument()
    expect(router.state.location.pathname).toBe('/')
    expect(router.state.location.search).toMatchObject({ afterNo: 2, tag: 'arrays' })
    expect(fetchMock).toHaveBeenCalledTimes(1)
    expect(fetchMock).toHaveBeenCalledWith('/v1/problems?afterNo=2&tag=arrays', expect.anything())
  })

  it('shows the public problem and prompts anonymous visitors to sign in before running or submitting', async () => {
    const fetchMock = vi.fn(async () => json({
      no: 1,
      slug: 'first-occurrence',
      title: '有序数组中目标值的第一个下标',
      difficulty: 'DIFFICULTY_EASY',
      statementMd: '返回目标值第一次出现的下标。',
      timeLimitMs: 1000,
      memoryLimitKb: 65536,
      samples: [{ input: '5 2\n1 2 2 2 4', expectedOutput: '1' }],
    }))
    vi.stubGlobal('fetch', fetchMock)
    renderApp('/problems/first-occurrence')

    expect(await screen.findByRole('heading', { name: '有序数组中目标值的第一个下标' })).toBeInTheDocument()
    expect(screen.getByText('1', { selector: 'dd' })).toBeInTheDocument()
    expect(screen.getByText('返回目标值第一次出现的下标。')).toBeInTheDocument()
    expect(screen.getByText('1', { selector: 'pre' })).toBeInTheDocument()
    expect(await screen.findByRole('link', { name: '登录后试跑或提交代码' })).toHaveAttribute(
      'href', '/login?redirect=%2Fproblems%2Ffirst-occurrence',
    )
    expect(screen.queryByRole('textbox', { name: 'Python 源码' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '提交' })).not.toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledWith('/v1/problems/first-occurrence', expect.anything())
  })

  it('shows a friendly error for invalid credentials', async () => {
    const fetchMock = vi.fn(
      async () =>
        json(
          {
            code: 401,
            reason: 'AUTH_UNAUTHENTICATED',
            message: 'invalid credentials',
          },
          401,
        ),
    )
    vi.stubGlobal('fetch', fetchMock)

    renderApp()
    const user = userEvent.setup()

    await screen.findByRole('heading', { name: '登录 LeetGo' })
    await user.type(screen.getByLabelText('邮箱'), 'ada@example.com')
    await user.type(screen.getByLabelText('密码'), 'wrong password')
    await user.click(screen.getByRole('button', { name: '登录' }))

    expect(await screen.findByRole('alert')).toHaveTextContent(
      '邮箱或密码不正确。',
    )
    expect(window.localStorage.length).toBe(0)
  })

  it('resets a password with the reset verification purpose', async () => {
    const fetchMock = vi.fn(
      async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input)
        if (url === '/v1/auth/verification-code') {
          expect(init?.method).toBe('POST')
          expect(JSON.parse(String(init?.body))).toEqual({
            email: 'ada@example.com',
            purpose: 2,
          })
          return json({})
        }
        if (url === '/v1/auth/reset-password') {
          expect(init?.method).toBe('POST')
          expect(JSON.parse(String(init?.body))).toEqual({
            email: 'ada@example.com',
            code: '123456',
            newPassword: 'new-password',
          })
          return json({})
        }
        throw new Error(`unexpected request: ${url}`)
      },
    )
    vi.stubGlobal('fetch', fetchMock)

    renderApp('/forgot-password')
    const user = userEvent.setup()

    await screen.findByRole('heading', { name: '重置密码' })
    await user.type(screen.getByLabelText('邮箱'), 'ada@example.com')
    await user.click(screen.getByRole('button', { name: '获取验证码' }))
    // The countdown starts only after the send succeeds; using it instead of
    // the toast keeps this test independent of toasts left by earlier cases.
    expect(
      await screen.findByRole('button', { name: /后重发/ }),
    ).toBeInTheDocument()

    await user.type(screen.getByLabelText('验证码'), '123456')
    await user.type(screen.getByLabelText('新密码'), 'new-password')
    await user.type(screen.getByLabelText('确认新密码'), 'new-password')
    await user.click(screen.getByRole('button', { name: '重置密码' }))

    expect(
      await screen.findByRole('heading', { name: '登录 LeetGo' }),
    ).toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledTimes(2)
  })

  it('redirects anonymous visitors to login and returns to the target after sign-in', async () => {
    const fetchMock = vi.fn(
      async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input)
        if (url === '/v1/auth/login') {
          expect(init?.method).toBe('POST')
          return json(tokens)
        }
        if (url === '/v1/users/me') return json(profile)
        throw new Error(`unexpected request: ${url}`)
      },
    )
    vi.stubGlobal('fetch', fetchMock)

    const { router } = renderApp('/account')

    expect(
      await screen.findByRole('heading', { name: '登录 LeetGo' }),
    ).toBeInTheDocument()
    expect(router.state.location.pathname).toBe('/login')
    expect(router.state.location.search).toMatchObject({ redirect: '/account' })
    expect(fetchMock).not.toHaveBeenCalled()

    const user = userEvent.setup()
    await user.type(screen.getByLabelText('邮箱'), 'ada@example.com')
    await user.type(screen.getByLabelText('密码'), 'correct horse')
    await user.click(screen.getByRole('button', { name: '登录' }))

    expect(
      await screen.findByRole('heading', { name: '你好，Ada' }),
    ).toBeInTheDocument()
    expect(router.state.location.pathname).toBe('/account')
  })

  it('restores a persisted session without visiting the login page', async () => {
    storeSession()

    const fetchMock = vi.fn(
      async (input: RequestInfo | URL, init?: RequestInit) => {
        expect(String(input)).toBe('/v1/users/me')
        expect(new Headers(init?.headers).get('Authorization')).toBe(
          'Bearer access-token',
        )
        return json(profile)
      },
    )
    vi.stubGlobal('fetch', fetchMock)

    renderApp('/account')

    expect(
      await screen.findByRole('heading', { name: '你好，Ada' }),
    ).toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledTimes(1)
  })
})
