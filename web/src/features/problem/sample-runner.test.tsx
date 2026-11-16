import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import { authorizedRequest } from '../auth/session'
import { SampleRunner } from './sample-runner'

vi.mock('../auth/session', () => ({
  authorizedRequest: vi.fn(),
}))

it('runs Python source alone and displays stdout', async () => {
  vi.mocked(authorizedRequest).mockResolvedValueOnce({ verdict: 'OK', stdout: '123\n' })
  render(<SampleRunner />)

  expect(screen.getByRole('textbox', { name: 'Python 源码' })).toHaveValue('print(123)')
  await userEvent.setup().click(screen.getByRole('button', { name: '运行' }))

  expect(authorizedRequest).toHaveBeenCalledWith('/v1/runs', {
    signal: expect.any(AbortSignal),
    method: 'POST',
    body: { source: 'print(123)' },
  })
  expect(await screen.findByText('123')).toBeInTheDocument()
})

it('runs Go against all samples and renders the expected and actual output', async () => {
  vi.mocked(authorizedRequest).mockResolvedValueOnce({
    verdict: 'WA', compileMs: 321,
    cases: [{ sampleNumber: 1, verdict: 'WA', stdout: 'actual', expectedOutput: 'expected' }],
  })
  render(<SampleRunner sampleSlug="first-occurrence" sampleCount={1} goSource="package main" />)
  const user = userEvent.setup()
  await user.selectOptions(screen.getByRole('combobox', { name: '语言' }), 'go')
  await user.click(screen.getByRole('button', { name: '运行全部样例' }))

  expect(authorizedRequest).toHaveBeenLastCalledWith('/v1/runs', {
    signal: expect.any(AbortSignal),
    method: 'POST', body: { source: 'package main', language: 'go', slug: 'first-occurrence' },
  })
  expect(await screen.findByText('编译耗时 321 ms')).toBeInTheDocument()
  expect(screen.getByText('actual')).toBeInTheDocument()
  expect(screen.getByText('expected')).toBeInTheDocument()
})

it('runs Go freely without samples', async () => {
  vi.mocked(authorizedRequest).mockResolvedValueOnce({ verdict: 'OK', stdout: '42\n', compileMs: 163 })
  render(<SampleRunner sampleSlug="first-occurrence" sampleCount={1} goSource="package main" />)
  const user = userEvent.setup()
  await user.selectOptions(screen.getByRole('combobox', { name: '语言' }), 'go')
  await user.selectOptions(screen.getByRole('combobox', { name: '运行方式' }), 'free')
  await user.click(screen.getByRole('button', { name: '运行' }))

  expect(authorizedRequest).toHaveBeenLastCalledWith('/v1/runs', {
    signal: expect.any(AbortSignal),
    method: 'POST', body: { source: 'package main', language: 'go' },
  })
  expect(await screen.findByText('运行成功')).toBeInTheDocument()
  expect(screen.getByText('编译耗时 163 ms')).toBeInTheDocument()
})

it.each([
  ['AC', '1', '样例通过'],
  ['WA', '2', '输出不匹配'],
])('shows %s and compares the selected Python sample', async (verdict, stdout, label) => {
  vi.mocked(authorizedRequest).mockResolvedValueOnce({ verdict, stdout, expectedOutput: '1' })
  render(<SampleRunner sampleSlug="first-occurrence" sampleCount={2} />)
  const user = userEvent.setup()
  await user.selectOptions(screen.getByRole('combobox', { name: '运行方式' }), '2')
  await user.click(screen.getByRole('button', { name: '运行样例' }))

  expect(authorizedRequest).toHaveBeenLastCalledWith('/v1/runs', {
    signal: expect.any(AbortSignal),
    method: 'POST',
    body: { source: 'print(123)', slug: 'first-occurrence', sampleNumber: 2 },
  })
  expect(await screen.findByText(label)).toBeInTheDocument()
  expect(screen.getByText('实际输出').nextElementSibling).toHaveTextContent(stdout)
  expect(screen.getByText('期望输出').nextElementSibling).toHaveTextContent('1')
})

it.each(['unmount', 'pagehide'] as const)('cancels an in-flight run on %s', async (event) => {
  vi.mocked(authorizedRequest).mockImplementationOnce((_path, options) =>
    new Promise((_resolve, reject) => {
      options?.signal?.addEventListener('abort', () => reject(options.signal?.reason), { once: true })
    }),
  )
  const { unmount } = render(<SampleRunner />)
  await userEvent.setup().click(screen.getByRole('button', { name: '运行' }))
  const signal = vi.mocked(authorizedRequest).mock.lastCall?.[1]?.signal
  expect(signal?.aborted).toBe(false)

  if (event === 'unmount') {
    unmount()
  } else {
    await act(async () => { window.dispatchEvent(new Event('pagehide')) })
    expect(screen.getByRole('button', { name: '运行' })).toBeEnabled()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  }
  expect(signal?.aborted).toBe(true)
})
