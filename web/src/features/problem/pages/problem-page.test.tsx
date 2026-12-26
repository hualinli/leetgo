import { QueryClientProvider } from '@tanstack/react-query'
import { RouterProvider, createMemoryHistory, createRouter } from '@tanstack/react-router'
import { fireEvent, render, screen } from '@testing-library/react'
import { expect, it, vi } from 'vitest'
import { queryClient } from '../../../lib/query-client'
import { routeTree } from '../../../router'

const problemDetail = {
  slug: 'two-sum',
  no: 1,
  title: '两数之和',
  difficulty: 'DIFFICULTY_EASY',
  statementMd: '求两个整数之和。',
  modes: ['stdin_stdout'],
  timeLimitMs: 1000,
  memoryLimitKb: 262144,
  samples: [{ input: '1 2', expectedOutput: '3' }],
  templates: { python: 'print(1)' },
}

function renderProblemPage() {
  queryClient.clear()
  const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
    if (String(input) === '/v1/problems/two-sum') {
      return new Response(JSON.stringify(problemDetail), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      })
    }
    throw new Error(`unexpected request: ${input}`)
  })
  vi.stubGlobal('fetch', fetchMock)

  const router = createRouter({
    routeTree,
    context: { queryClient },
    history: createMemoryHistory({ initialEntries: ['/problems/two-sum'] }),
  })
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  )
}

it('persists resizable split width via keyboard and pointer drag', async () => {
  window.localStorage.setItem('leetgo:problem-split', '55')
  renderProblemPage()

  const separator = await screen.findByRole('separator', { name: '调整题目与编辑器宽度' })
  expect(separator).toHaveAttribute('aria-valuenow', '55')

  fireEvent.keyDown(separator, { key: 'ArrowRight' })
  expect(separator).toHaveAttribute('aria-valuenow', '57')
  expect(window.localStorage.getItem('leetgo:problem-split')).toBe('57')

  fireEvent.keyDown(separator, { key: 'Home' })
  expect(separator).toHaveAttribute('aria-valuenow', '25')
  expect(window.localStorage.getItem('leetgo:problem-split')).toBe('25')

  const container = separator.parentElement!
  vi.spyOn(container, 'getBoundingClientRect').mockReturnValue({
    x: 0,
    y: 0,
    left: 0,
    top: 0,
    right: 1000,
    bottom: 800,
    width: 1000,
    height: 800,
    toJSON: () => ({}),
  })

  fireEvent.pointerDown(separator, { button: 0, pointerId: 1, clientX: 250 })
  fireEvent.pointerMove(separator, { pointerId: 1, clientX: 600 })
  fireEvent.pointerUp(separator, { pointerId: 1, clientX: 600 })

  expect(separator).toHaveAttribute('aria-valuenow', '60')
  expect(window.localStorage.getItem('leetgo:problem-split')).toBe('60')
})
