import { act, fireEvent, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { EditorView } from 'codemirror'
import { expect, it, vi } from 'vitest'
import { ApiError } from '../../lib/http'
import { authorizedRequest } from '../auth/session'
import { CodeEditor } from './code-editor'

vi.mock('../auth/session', () => ({
  authorizedRequest: vi.fn(),
}))

const signedIn = { signedIn: true, onLoginRequired: vi.fn() }

function pythonEditor() {
  const content = screen.getByRole('textbox', { name: 'Python 源码' })
  const view = EditorView.findFromDOM(content)
  if (!view) throw new Error('找不到 Python 编辑器')
  return view
}

function replaceSource(view: EditorView, source: string) {
  act(() => view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: source } }))
}

it('runs Python source alone and displays stdout', async () => {
  vi.mocked(authorizedRequest).mockResolvedValueOnce({ verdict: 'OK', stdout: '123\n' })
  render(<CodeEditor {...signedIn} slug="first-occurrence" />)

  expect(pythonEditor().state.doc.toString()).toBe('print(123)')
  const editor = screen.getByRole('form', { name: '代码编辑器' })
  const output = screen.getByRole('region', { name: '运行与提交' })
  await userEvent.setup().click(within(editor).getByRole('button', { name: '试跑' }))

  expect(authorizedRequest).toHaveBeenCalledWith('/v1/runs', {
    signal: expect.any(AbortSignal),
    method: 'POST',
    body: { source: 'print(123)' },
  })
  expect(within(await within(output).findByRole('status', { name: '试跑结果' })).getByText('123')).toBeInTheDocument()
})

it('runs Go against all samples and renders the expected and actual output', async () => {
  vi.mocked(authorizedRequest).mockResolvedValueOnce({
    verdict: 'WA', compileMs: 321,
    cases: [{ sampleNumber: 1, verdict: 'WA', stdout: 'actual', expectedOutput: 'expected' }],
  })
  render(<CodeEditor {...signedIn} slug="first-occurrence" sampleCount={1} goSource="package main" />)
  const user = userEvent.setup()
  await user.selectOptions(screen.getByRole('combobox', { name: '语言' }), 'go')
  expect(within(screen.getByRole('textbox', { name: 'Go 源码' })).getByText('package', { selector: 'span' })).toBeInTheDocument()
  await user.click(screen.getByRole('button', { name: '试跑全部样例' }))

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
  render(<CodeEditor {...signedIn} slug="first-occurrence" sampleCount={1} goSource="package main" />)
  const user = userEvent.setup()
  await user.selectOptions(screen.getByRole('combobox', { name: '语言' }), 'go')
  await user.selectOptions(screen.getByRole('combobox', { name: '试跑方式' }), 'free')
  await user.click(screen.getByRole('button', { name: '试跑' }))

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
  render(<CodeEditor {...signedIn} slug="first-occurrence" sampleCount={2} />)
  const user = userEvent.setup()
  await user.selectOptions(screen.getByRole('combobox', { name: '试跑方式' }), '2')
  await user.click(screen.getByRole('button', { name: '试跑样例' }))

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
  const { unmount } = render(<CodeEditor {...signedIn} slug="first-occurrence" />)
  await userEvent.setup().click(screen.getByRole('button', { name: '试跑' }))
  const signal = vi.mocked(authorizedRequest).mock.lastCall?.[1]?.signal
  expect(signal?.aborted).toBe(false)

  if (event === 'unmount') {
    unmount()
  } else {
    await act(async () => { window.dispatchEvent(new Event('pagehide')) })
    expect(screen.getByRole('button', { name: '试跑' })).toBeEnabled()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  }
  expect(signal?.aborted).toBe(true)
})

it('submits the selected language and keeps the submission receipt separate from the sample output', async () => {
  const request = vi.mocked(authorizedRequest).mockClear()
  const receipt = { id: 'submission-42', state: 'queued' }
  let completeSubmission!: (response: typeof receipt) => void
  request
    .mockImplementationOnce(() => new Promise((resolve) => { completeSubmission = resolve }))
    .mockResolvedValueOnce({ verdict: 'OK', stdout: '试跑输出\n' })
  render(<CodeEditor {...signedIn} slug="first-occurrence" sampleCount={1} goSource={'package main\n'} />)
  const user = userEvent.setup()
  await user.selectOptions(screen.getByRole('combobox', { name: '语言' }), 'go')
  await user.selectOptions(screen.getByRole('combobox', { name: '试跑方式' }), 'free')
  const actions = within(screen.getByRole('group', { name: '代码操作' }))
  const play = actions.getByRole('button', { name: '试跑' })
  expect(play).toHaveAttribute('title', '试跑')
  await user.click(actions.getByRole('button', { name: '提交' }))

  const submitting = screen.getByRole('button', { name: '提交中…' })
  expect(submitting).toBeDisabled()
  expect(screen.getByRole('textbox', { name: 'Go 源码' })).toHaveAttribute('aria-readonly', 'true')
  expect(screen.queryByRole('status', { name: '提交状态' })).not.toBeInTheDocument()
  await user.click(submitting)
  await user.click(play)

  expect(request).toHaveBeenCalledTimes(2)
  expect(request).toHaveBeenNthCalledWith(1, '/v1/submissions', {
    method: 'POST', body: { slug: 'first-occurrence', language: 'go', source: 'package main\n' },
  })
  expect(request).toHaveBeenNthCalledWith(2, '/v1/runs', {
    method: 'POST', body: { language: 'go', source: 'package main\n' }, signal: expect.any(AbortSignal),
  })
  await act(async () => { completeSubmission(receipt) })

  const submissionStatus = screen.getByRole('status', { name: '提交状态' })
  expect(within(submissionStatus).getByText('已提交，等待判题')).toBeInTheDocument()
  expect(within(submissionStatus).getByText(receipt.id)).toBeInTheDocument()
  expect(within(screen.getByRole('status', { name: '试跑结果' })).getByText('试跑输出')).toBeInTheDocument()
})

it('preserves edited source when submission is rejected and allows another attempt', async () => {
  const request = vi.mocked(authorizedRequest).mockClear()
  request
    .mockRejectedValueOnce(new ApiError(400, { reason: 'ERROR_REASON_SUBMISSION_INVALID_SOURCE' }))
    .mockResolvedValueOnce({ id: 'submission-43', state: 'queued' })
  render(<CodeEditor {...signedIn} slug="first-occurrence" />)
  const user = userEvent.setup()
  const editor = pythonEditor()
  replaceSource(editor, '')
  expect(screen.getByRole('button', { name: '提交' })).toBeDisabled()
  replaceSource(editor, 'print(42)')
  await user.click(screen.getByRole('button', { name: '提交' }))

  expect(await screen.findByRole('alert')).toHaveTextContent('提交失败，源码须包含有效内容，且最多 64 KiB。')
  expect(editor.state.doc.toString()).toBe('print(42)')
  await user.click(screen.getByRole('button', { name: '提交' }))

  expect(await screen.findByText('submission-43')).toBeInTheDocument()
  expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  expect(request).toHaveBeenLastCalledWith('/v1/submissions', {
    method: 'POST', body: { slug: 'first-occurrence', language: 'python', source: 'print(42)' },
  })
})

it('submits unchanged source only once per language and enables submission after an edit', async () => {
  const request = vi.mocked(authorizedRequest).mockClear()
  request
    .mockResolvedValueOnce({ id: 'python-first', state: 'queued' })
    .mockResolvedValueOnce({ id: 'go-first', state: 'queued' })
    .mockResolvedValueOnce({ id: 'python-edited', state: 'queued' })
  render(<CodeEditor {...signedIn} slug="first-occurrence" />)
  const user = userEvent.setup()
  const language = screen.getByRole('combobox', { name: '语言' })
  await user.click(screen.getByRole('button', { name: '提交' }))

  const submitted = await screen.findByRole('button', { name: '已提交' })
  expect(submitted).toBeDisabled()
  expect(screen.getByRole('button', { name: '试跑' })).toBeEnabled()
  await user.click(submitted)
  expect(request).toHaveBeenCalledTimes(1)

  await user.selectOptions(language, 'go')
  await user.click(screen.getByRole('button', { name: '提交' }))
  expect(await screen.findByText('go-first')).toBeInTheDocument()
  await user.selectOptions(language, 'python')
  expect(screen.getByText('python-first')).toBeInTheDocument()
  expect(screen.getByRole('button', { name: '已提交' })).toBeDisabled()

  const editor = pythonEditor()
  replaceSource(editor, 'print(0)')
  replaceSource(editor, 'print(123)')
  expect(screen.getByRole('button', { name: '已提交' })).toBeDisabled()

  replaceSource(editor, 'print(456)')
  await user.click(screen.getByRole('button', { name: '提交' }))
  expect(await screen.findByText('python-edited')).toBeInTheDocument()
  expect(request).toHaveBeenCalledTimes(3)
  expect(request).toHaveBeenLastCalledWith('/v1/submissions', {
    method: 'POST', body: { slug: 'first-occurrence', language: 'python', source: 'print(456)' },
  })
})

it('offers Python completions and submits the completed source', async () => {
  const request = vi.mocked(authorizedRequest).mockClear()
  request.mockResolvedValueOnce({ id: 'completed', state: 'queued' })
  render(<CodeEditor {...signedIn} slug="first-occurrence" defaultSource={'if True:\n    pri'} />)
  const editor = pythonEditor()
  expect(within(editor.contentDOM).getByText('if', { selector: 'span' })).toBeInTheDocument()
  act(() => {
    editor.focus()
    editor.dispatch({ selection: { anchor: editor.state.doc.length } })
  })
  fireEvent.keyDown(editor.contentDOM, { key: ' ', code: 'Space', ctrlKey: true })
  await userEvent.setup().click(await screen.findByRole('option', { name: 'print' }))
  await userEvent.setup().click(screen.getByRole('button', { name: '提交' }))

  expect(await screen.findByText('completed')).toBeInTheDocument()
  expect(request).toHaveBeenCalledWith('/v1/submissions', {
    method: 'POST', body: { slug: 'first-occurrence', language: 'python', source: 'if True:\n    print' },
  })
})
