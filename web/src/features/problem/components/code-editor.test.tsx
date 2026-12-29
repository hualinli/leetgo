import { act, fireEvent, render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { EditorView } from 'codemirror'
import { beforeEach, expect, it, vi } from 'vitest'
import { ApiError, NetworkError } from '../../../lib/http'
import { authorizedEventStream, authorizedRequest } from '../../auth/session'
import { loadCodeDraft, saveCodeDraft } from '../code-draft'
import { CodeEditor } from './code-editor'

vi.mock('../../auth/session', () => ({
  authorizedRequest: vi.fn(),
  authorizedEventStream: vi.fn(),
}))

const stream = vi.mocked(authorizedEventStream)

function mockDisconnectedStream() {
  stream.mockImplementation(async () => new Response(null, {
    headers: { 'Content-Type': 'text/event-stream' },
  }))
}

beforeEach(() => {
  vi.mocked(authorizedRequest).mockReset()
  stream.mockReset().mockImplementation((_path, signal) => new Promise((_resolve, reject) => {
    signal.addEventListener('abort', () => reject(signal.reason), { once: true })
  }))
})

const signedIn = { signedIn: true, onLoginRequired: vi.fn() }

function radioOption(groupName: string, optionName: string) {
  return within(screen.getByRole('radiogroup', { name: groupName })).getByRole('radio', { name: optionName })
}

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
    body: { source: 'print(123)', mode: 'stdin_stdout' },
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
  await user.click(radioOption('语言', 'Go'))
  expect(within(screen.getByRole('textbox', { name: 'Go 源码' })).getByText('package', { selector: 'span' })).toBeInTheDocument()
  await user.click(screen.getByRole('button', { name: '试跑全部样例' }))

  expect(authorizedRequest).toHaveBeenLastCalledWith('/v1/runs', {
    signal: expect.any(AbortSignal),
    method: 'POST', body: { source: 'package main', language: 'go', slug: 'first-occurrence', mode: 'stdin_stdout' },
  })
  expect(await screen.findByText('编译耗时 321 ms')).toBeInTheDocument()
  expect(screen.getByText('actual')).toBeInTheDocument()
  expect(screen.getByText('expected')).toBeInTheDocument()
})

it('runs Go freely without samples', async () => {
  vi.mocked(authorizedRequest).mockResolvedValueOnce({ verdict: 'OK', stdout: '42\n', compileMs: 163 })
  render(<CodeEditor {...signedIn} slug="first-occurrence" sampleCount={1} goSource="package main" />)
  const user = userEvent.setup()
  await user.click(radioOption('语言', 'Go'))
  await user.click(radioOption('试跑方式', '自由运行'))
  await user.click(screen.getByRole('button', { name: '试跑' }))

  expect(authorizedRequest).toHaveBeenLastCalledWith('/v1/runs', {
    signal: expect.any(AbortSignal),
    method: 'POST', body: { source: 'package main', language: 'go', mode: 'stdin_stdout' },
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
  await user.click(radioOption('试跑方式', '样例 2'))
  await user.click(screen.getByRole('button', { name: '试跑样例' }))

  expect(authorizedRequest).toHaveBeenLastCalledWith('/v1/runs', {
    signal: expect.any(AbortSignal),
    method: 'POST',
    body: { source: 'print(123)', slug: 'first-occurrence', mode: 'stdin_stdout', sampleNumber: 2 },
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

it('shares the output panel exclusively between trial runs and submissions', async () => {
  const request = vi.mocked(authorizedRequest).mockClear()
  const receipt = { id: 'submission-42', state: 'queued' }
  let completeSubmission!: (response: typeof receipt) => void
  request
    .mockResolvedValueOnce({ verdict: 'OK', stdout: '试跑输出 1\n' })
    .mockImplementationOnce(() => new Promise((resolve) => { completeSubmission = resolve }))
    .mockResolvedValueOnce({ verdict: 'OK', stdout: '试跑输出 2\n' })
  render(<CodeEditor {...signedIn} slug="first-occurrence" sampleCount={1} goSource={'package main\n'} />)
  const user = userEvent.setup()
  await user.click(radioOption('语言', 'Go'))
  await user.click(radioOption('试跑方式', '自由运行'))
  const actions = within(screen.getByRole('group', { name: '代码操作' }))
  const play = actions.getByRole('button', { name: '试跑' })
  expect(play).toHaveAttribute('title', '试跑（⌘/Ctrl+Enter）')

  // 先试跑：只显示试跑结果，不显示提交状态。
  await user.click(play)
  expect(within(await screen.findByRole('status', { name: '试跑结果' })).getByText('试跑输出 1')).toBeInTheDocument()
  expect(screen.queryByRole('status', { name: '提交状态' })).not.toBeInTheDocument()

  // 再点击提交：提交面板立刻完全覆盖试跑结果。
  await user.click(actions.getByRole('button', { name: '提交' }))
  expect(screen.queryByRole('status', { name: '试跑结果' })).not.toBeInTheDocument()
  const submitting = screen.getByRole('button', { name: '提交中…' })
  expect(submitting).toBeDisabled()
  expect(screen.getByRole('textbox', { name: 'Go 源码' })).toHaveAttribute('aria-readonly', 'true')

  await act(async () => { completeSubmission(receipt) })
  const submissionStatus = screen.getByRole('status', { name: '提交状态' })
  expect(within(submissionStatus).getByText('已提交，等待判题')).toBeInTheDocument()
  expect(within(submissionStatus).getByText(receipt.id)).toBeInTheDocument()
  expect(screen.queryByRole('status', { name: '试跑结果' })).not.toBeInTheDocument()

  // 再次试跑：试跑结果完全覆盖提交面板，同时提交按钮仍保持「已提交」。
  await user.click(play)
  expect(within(await screen.findByRole('status', { name: '试跑结果' })).getByText('试跑输出 2')).toBeInTheDocument()
  expect(screen.queryByRole('status', { name: '提交状态' })).not.toBeInTheDocument()
  expect(screen.getByRole('button', { name: '已提交' })).toBeDisabled()
  expect(request).toHaveBeenCalledTimes(3)
})

it('displays sample input, expected output, and actual output during Python and Go sample runs', async () => {
  const request = vi.mocked(authorizedRequest).mockClear()
  const samples = [
    { input: '1 2\n', expectedOutput: '3\n' },
    { input: '4 5\n', expectedOutput: '9\n' },
  ]
  request
    .mockResolvedValueOnce({ verdict: 'WA', stdout: '0\n', expectedOutput: '3\n' })
    .mockResolvedValueOnce({
      verdict: 'WA',
      compileMs: 120,
      cases: [
        { sampleNumber: 1, verdict: 'AC', stdout: '3\n', expectedOutput: '3\n' },
        { sampleNumber: 2, verdict: 'WA', stdout: '0\n', expectedOutput: '9\n' },
      ],
    })

  render(<CodeEditor {...signedIn} slug="range-sum-queries" samples={samples} goSource="package main" />)
  const user = userEvent.setup()

  await user.click(screen.getByRole('button', { name: '试跑样例' }))
  const pyRun = await screen.findByRole('status', { name: '试跑结果' })
  expect(within(pyRun).getByText('试跑结果 · 样例 1')).toBeInTheDocument()
  expect(within(pyRun).getByText('输出不匹配')).toBeInTheDocument()
  expect(within(pyRun).getByText('输入').nextElementSibling).toHaveTextContent('1 2')
  expect(within(pyRun).getByText('期望输出').nextElementSibling).toHaveTextContent('3')
  expect(within(pyRun).getByText('实际输出').nextElementSibling).toHaveTextContent('0')

  await user.click(radioOption('语言', 'Go'))
  await user.click(screen.getByRole('button', { name: '试跑全部样例' }))
  const goRun = await screen.findByRole('status', { name: '试跑结果' })
  const inputLabels = within(goRun).getAllByText('输入')
  expect(inputLabels).toHaveLength(2)
  expect(inputLabels[0].nextElementSibling).toHaveTextContent('1 2')
  expect(inputLabels[1].nextElementSibling).toHaveTextContent('4 5')
  expect(within(goRun).getAllByText('期望输出')[1].nextElementSibling).toHaveTextContent('9')
  expect(within(goRun).getAllByText('实际输出')[1].nextElementSibling).toHaveTextContent('0')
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
    method: 'POST', body: { slug: 'first-occurrence', mode: 'stdin_stdout', language: 'python', source: 'print(42)', requestId: expect.any(String) },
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
  await user.click(screen.getByRole('button', { name: '提交' }))

  const submitted = await screen.findByRole('button', { name: '已提交' })
  expect(submitted).toBeDisabled()
  expect(screen.getByRole('button', { name: '试跑' })).toBeEnabled()
  await user.click(submitted)
  expect(request).toHaveBeenCalledTimes(1)

  await user.click(radioOption('语言', 'Go'))
  await user.click(screen.getByRole('button', { name: '提交' }))
  expect(await screen.findByText('go-first')).toBeInTheDocument()
  await user.click(radioOption('语言', 'Python'))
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
    method: 'POST', body: { slug: 'first-occurrence', mode: 'stdin_stdout', language: 'python', source: 'print(456)', requestId: expect.any(String) },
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
    method: 'POST', body: { slug: 'first-occurrence', mode: 'stdin_stdout', language: 'python', source: 'if True:\n    print', requestId: expect.any(String) },
  })
})

it.each([
  ['text/event-stream', '\n'],
  ['Text/Event-Stream ; charset=utf-8', '\n'],
  ['text/event-stream', '\r\n'],
])('reads split SSE with content type %s and line break %j', async (contentType, newline) => {
  const request = vi.mocked(authorizedRequest).mockClear()
  request.mockResolvedValueOnce({ id: 'sub-ac', state: 'queued' })
  let events!: ReadableStreamDefaultController<Uint8Array>
  const body = new ReadableStream<Uint8Array>({ start(controller) { events = controller } })
  stream.mockResolvedValueOnce(new Response(body, { headers: { 'Content-Type': contentType } }))

  render(<CodeEditor {...signedIn} slug="range-sum-queries" />)
  await act(async () => { fireEvent.click(screen.getByRole('button', { name: '提交' })) })
  expect(screen.getByText('已提交，等待判题')).toBeInTheDocument()
  expect(stream).toHaveBeenCalledWith('/v1/submissions/sub-ac/events', expect.any(AbortSignal))

  const encode = new TextEncoder()
  const result = JSON.stringify({ id: 'sub-ac', state: 'judged', verdict: 'AC', timeMs: 0, memoryKb: 2048, passedCases: 5, totalCases: 5 })
  await act(async () => {
    events.enqueue(encode.encode(`: heartbeat${newline}${newline}event: terminal${newline.slice(0, -1)}`))
    events.enqueue(encode.encode(`\ndata: ${result}${newline}${newline.slice(0, -1)}`))
    events.enqueue(encode.encode('\n'))
    events.close()
  })

  const status = screen.getByRole('status', { name: '提交状态' })
  expect(within(status).getByText('已提交 · 通过')).toBeInTheDocument()
  expect(within(status).getByText('AC')).toBeInTheDocument()
  expect(within(status).getByText('5 / 5')).toBeInTheDocument()
  expect(within(status).getByText('0 ms')).toBeInTheDocument()
  expect(within(status).getByText('2048 KB')).toBeInTheDocument()
  expect(request).toHaveBeenCalledTimes(1)
  expect(stream).toHaveBeenCalledTimes(1)
})

it('renders WA verdict with first failed hidden case and truncation notice', async () => {
  mockDisconnectedStream()
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
  try {
    const request = vi.mocked(authorizedRequest).mockClear()
    request
      .mockResolvedValueOnce({ id: 'sub-wa', state: 'queued' })
      .mockResolvedValueOnce({
        id: 'sub-wa', state: 'judged', verdict: 'WA',
        timeMs: 18, memoryKb: 4096, passedCases: 1, totalCases: 5,
        failedCase: {
          kind: 'hidden',
          ordinal: 2,
          input: '1 2',
          expected: '3',
          actual: '4',
          stderr: 'trace msg',
          truncated: true,
        },
      })

    render(<CodeEditor {...signedIn} slug="range-sum-queries" />)
    await act(async () => { fireEvent.click(screen.getByRole('button', { name: '提交' })) })
    await act(async () => { await vi.advanceTimersByTimeAsync(600) })

    const status = screen.getByRole('status', { name: '提交状态' })
    expect(within(status).getByText('已提交 · 解答错误')).toBeInTheDocument()
    expect(within(status).getByText('1 / 5')).toBeInTheDocument()
    expect(within(status).getByText('首个失败用例 · 隐藏用例 2')).toBeInTheDocument()
    expect(within(status).getByText('部分字段超过 4 KiB 已截断')).toBeInTheDocument()
    expect(within(status).getByText('输入').nextElementSibling).toHaveTextContent('1 2')
    expect(within(status).getByText('期望输出').nextElementSibling).toHaveTextContent('3')
    expect(within(status).getByText('实际输出').nextElementSibling).toHaveTextContent('4')
    expect(within(status).getByText('标准错误').nextElementSibling).toHaveTextContent('trace msg')
  } finally {
    vi.useRealTimers()
  }
})

it('notifies submission history when SSE ends with a system error', async () => {
  vi.mocked(authorizedRequest).mockResolvedValueOnce({ id: 'sub-se', state: 'queued' })
  stream.mockResolvedValueOnce(new Response(
    'event: terminal\ndata: {"id":"sub-se","state":"failed","verdict":"SE"}\n\n',
    { headers: { 'Content-Type': 'text/event-stream' } },
  ))
  const terminal = vi.fn()
  render(<CodeEditor {...signedIn} slug="terminal-se" onSubmissionJudged={terminal} />)
  await act(async () => { fireEvent.click(screen.getByRole('button', { name: '提交' })) })
  expect(terminal).toHaveBeenCalledWith(expect.objectContaining({ id: 'sub-se', verdict: 'SE' }))
})

it('renders CE compile diagnostics without run metrics and handles failed/SE', async () => {
  mockDisconnectedStream()
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
  try {
    const request = vi.mocked(authorizedRequest).mockClear()
    request
      .mockResolvedValueOnce({ id: 'sub-ce', state: 'queued' })
      .mockResolvedValueOnce({
        id: 'sub-ce', state: 'judged', verdict: 'CE',
        passedCases: 0, totalCases: 3, compileOutput: 'syntax error near :',
      })
      .mockResolvedValueOnce({ id: 'sub-se', state: 'queued' })
      .mockResolvedValueOnce({ id: 'sub-se', state: 'failed', verdict: 'SE' })

    render(<CodeEditor {...signedIn} slug="range-sum-queries" />)
    await act(async () => { fireEvent.click(screen.getByRole('button', { name: '提交' })) })
    await act(async () => { await vi.advanceTimersByTimeAsync(600) })

    const status = screen.getByRole('status', { name: '提交状态' })
    expect(within(status).getByText('已提交 · 编译错误')).toBeInTheDocument()
    expect(within(status).getByText('0 / 3')).toBeInTheDocument()
    expect(within(status).getByText('编译诊断').nextElementSibling).toHaveTextContent('syntax error near :')
    expect(within(status).queryByText('运行耗时')).not.toBeInTheDocument()
    expect(within(status).queryByText('峰值内存')).not.toBeInTheDocument()

    replaceSource(pythonEditor(), 'print(999)')
    await act(async () => { fireEvent.click(screen.getByRole('button', { name: '提交' })) })
    await act(async () => { await vi.advanceTimersByTimeAsync(600) })

    expect(within(screen.getByRole('status', { name: '提交状态' })).getByText('已提交 · 系统错误')).toBeInTheDocument()
  } finally {
    vi.useRealTimers()
  }
})

it('recovers from transient disconnects, supports manual retry, and stops on 401', async () => {
  mockDisconnectedStream()
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
  try {
    const onLoginRequired = vi.fn()
    const request = vi.mocked(authorizedRequest).mockClear()
    request
      .mockResolvedValueOnce({ id: 'sub-retry', state: 'queued' })
      .mockRejectedValueOnce(new NetworkError()) // 第 1 次失败，自动恢复
      .mockResolvedValueOnce({ id: 'sub-retry', state: 'running' })
      .mockRejectedValueOnce(new NetworkError()) // 连续 5 次失败触发暂停并显示手动重试
      .mockRejectedValueOnce(new NetworkError())
      .mockRejectedValueOnce(new NetworkError())
      .mockRejectedValueOnce(new NetworkError())
      .mockRejectedValueOnce(new NetworkError())
      .mockResolvedValueOnce({
        id: 'sub-retry', state: 'judged', verdict: 'AC', timeMs: 5, memoryKb: 512, passedCases: 2, totalCases: 2,
      })

    render(<CodeEditor signedIn onLoginRequired={onLoginRequired} slug="range-sum-queries" />)
    await act(async () => { fireEvent.click(screen.getByRole('button', { name: '提交' })) })

    expect(request).toHaveBeenNthCalledWith(2, '/v1/submissions/sub-retry', { signal: expect.any(AbortSignal) })
    await act(async () => { await vi.advanceTimersByTimeAsync(1000) })
    expect(stream).toHaveBeenCalledTimes(2)

    for (const delay of [2000, 4000, 8000, 8000, 8000]) {
      await act(async () => { await vi.advanceTimersByTimeAsync(delay) })
    }
    expect(screen.getByRole('alert')).toHaveTextContent('暂无法刷新判题状态，请稍后重试。')
    const retryButton = screen.getByRole('button', { name: '重新查询' })

    await act(async () => { fireEvent.click(retryButton) })
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    expect(screen.getByText('已提交 · 通过')).toBeInTheDocument()

    // 验证 401 时停止重连并回调登录。
    request
      .mockResolvedValueOnce({ id: 'sub-401', state: 'queued' })
      .mockRejectedValueOnce(new ApiError(401))
    replaceSource(pythonEditor(), 'print(2)')
    await act(async () => { fireEvent.click(screen.getByRole('button', { name: '提交' })) })
    expect(onLoginRequired).toHaveBeenCalledTimes(1)
    const callsAt401 = request.mock.calls.length
    await act(async () => { await vi.advanceTimersByTimeAsync(5000) })
    expect(request).toHaveBeenCalledTimes(callsAt401)
  } finally {
    vi.useRealTimers()
  }
})

it('aborts the SSE request on language switch and unmount', async () => {
  vi.mocked(authorizedRequest).mockResolvedValueOnce({ id: 'sub-py', state: 'queued' })
  stream.mockImplementation((_path, signal) => new Promise((_resolve, reject) => {
    signal.addEventListener('abort', () => reject(signal.reason), { once: true })
  }))

  const { unmount } = render(<CodeEditor {...signedIn} slug="range-sum-queries" goSource="package main" />)
  await act(async () => { fireEvent.click(screen.getByRole('button', { name: '提交' })) })
  const firstSignal = stream.mock.lastCall?.[1]
  expect(firstSignal?.aborted).toBe(false)
  fireEvent.click(radioOption('语言', 'Go'))
  expect(firstSignal?.aborted).toBe(true)

  fireEvent.click(radioOption('语言', 'Python'))
  const secondSignal = stream.mock.lastCall?.[1]
  expect(secondSignal?.aborted).toBe(false)
  unmount()
  expect(secondSignal?.aborted).toBe(true)
})

it('shows friendly messages when submission returns 429 duplicate or rate-limit errors', async () => {
  const request = vi.mocked(authorizedRequest).mockClear()
  request.mockRejectedValueOnce(new ApiError(429, { reason: 'ERROR_REASON_SUBMISSION_DUPLICATE' }))
  render(<CodeEditor {...signedIn} slug="range-sum-queries" />)
  const user = userEvent.setup()

  await user.click(screen.getByRole('button', { name: '提交' }))
  expect(await screen.findByRole('alert')).toHaveTextContent('相同代码刚刚已提交，请稍后再试。')

  request.mockRejectedValueOnce(new ApiError(429, { reason: 'ERROR_REASON_SUBMISSION_RATE_LIMITED' }))
  await user.click(screen.getByRole('button', { name: '提交' }))
  expect(await screen.findByRole('alert')).toHaveTextContent('提交过于频繁，请稍后再试。')
})

it('sends custom stdin for Python and Go free runs', async () => {
  const request = vi.mocked(authorizedRequest).mockClear()
  request
    .mockResolvedValueOnce({ verdict: 'OK', stdout: 'hi, alice\n' })
    .mockResolvedValueOnce({ verdict: 'OK', stdout: '99\n', compileMs: 120 })
  render(<CodeEditor {...signedIn} slug="first-occurrence" sampleCount={1} goSource="package main" />)
  const user = userEvent.setup()

  await user.click(radioOption('试跑方式', '自由运行'))
  fireEvent.change(screen.getByLabelText('自定义输入'), { target: { value: 'alice\n' } })
  await user.click(screen.getByRole('button', { name: '试跑' }))

  expect(request).toHaveBeenNthCalledWith(1, '/v1/runs', {
    signal: expect.any(AbortSignal),
    method: 'POST',
    body: { source: 'print(123)', mode: 'stdin_stdout', stdin: 'alice\n' },
  })
  const result = await screen.findByRole('status', { name: '试跑结果' })
  expect(within(result).getByText('输入').nextElementSibling).toHaveTextContent('alice')
  expect(within(result).getByText('实际输出').nextElementSibling).toHaveTextContent('hi, alice')

  await user.click(radioOption('语言', 'Go'))
  await user.click(radioOption('试跑方式', '自由运行'))
  fireEvent.change(screen.getByLabelText('自定义输入'), { target: { value: '99' } })
  await user.click(screen.getByRole('button', { name: '试跑' }))

  expect(request).toHaveBeenNthCalledWith(2, '/v1/runs', {
    signal: expect.any(AbortSignal),
    method: 'POST',
    body: { source: 'package main', language: 'go', mode: 'stdin_stdout', stdin: '99' },
  })
})

it('reruns a failed submission case in free-run mode after editing source', async () => {
  mockDisconnectedStream()
  const request = vi.mocked(authorizedRequest).mockClear()
  request
    .mockResolvedValueOnce({
      id: 'sub-wa',
      state: 'judged',
      verdict: 'WA',
      passedCases: 1,
      totalCases: 2,
      failedCase: {
        kind: 'hidden',
        ordinal: 2,
        input: '10 20\n',
        expected: '30\n',
        actual: '29\n',
        truncated: false,
      },
    })
    .mockResolvedValueOnce({ verdict: 'OK', stdout: '30\n' })

  render(<CodeEditor {...signedIn} slug="range-sum-queries" sampleCount={1} />)
  const user = userEvent.setup()

  await user.click(screen.getByRole('button', { name: '提交' }))
  expect(await screen.findByRole('button', { name: '用此输入重跑' })).toBeInTheDocument()

  replaceSource(pythonEditor(), 'print(30)')
  await user.click(screen.getByRole('button', { name: '用此输入重跑' }))

  expect(radioOption('试跑方式', '自由运行')).toHaveAttribute('aria-checked', 'true')
  expect(screen.getByLabelText('自定义输入')).toHaveValue('10 20\n')
  expect(request).toHaveBeenNthCalledWith(2, '/v1/runs', {
    signal: expect.any(AbortSignal),
    method: 'POST',
    body: { source: 'print(30)', mode: 'stdin_stdout', stdin: '10 20\n' },
  })
  const result = await screen.findByRole('status', { name: '试跑结果' })
  expect(within(result).getByText('输入').nextElementSibling).toHaveTextContent('10 20')
  expect(within(result).getByText('参考期望输出').nextElementSibling).toHaveTextContent('30')
  expect(within(result).getByText('实际输出').nextElementSibling).toHaveTextContent('30')
})

it('warns when rerunning a truncated failed case and clears hint on manual edit', async () => {
  mockDisconnectedStream()
  const request = vi.mocked(authorizedRequest).mockClear()
  request
    .mockResolvedValueOnce({
      id: 'sub-trunc',
      state: 'judged',
      verdict: 'WA',
      passedCases: 0,
      totalCases: 1,
      failedCase: {
        kind: 'edge',
        ordinal: 1,
        input: 'big-input...',
        expected: 'big-expected...',
        actual: '0',
        truncated: true,
      },
    })
    .mockResolvedValueOnce({ verdict: 'OK', stdout: '1\n' })

  render(<CodeEditor {...signedIn} slug="range-sum-queries" sampleCount={1} />)
  const user = userEvent.setup()

  await user.click(screen.getByRole('button', { name: '提交' }))
  await user.click(await screen.findByRole('button', { name: '用此输入重跑' }))

  expect(screen.getByText('该失败输入超过 4 KiB 已截断，重跑结果仅供参考。')).toBeInTheDocument()
  const result = await screen.findByRole('status', { name: '试跑结果' })
  expect(within(result).queryByText('参考期望输出')).not.toBeInTheDocument()

  fireEvent.change(screen.getByLabelText('自定义输入'), { target: { value: '1 2\n' } })
  expect(screen.queryByText('该失败输入超过 4 KiB 已截断，重跑结果仅供参考。')).not.toBeInTheDocument()
})

it('runs with Mod-Enter and submits with Mod-Shift-Enter inside the editor', async () => {
  const request = vi.mocked(authorizedRequest).mockClear()
  request
    .mockResolvedValueOnce({ verdict: 'OK', stdout: 'shortcut-run\n' })
    .mockResolvedValueOnce({ id: 'sub-shortcut', state: 'queued' })
  render(<CodeEditor {...signedIn} slug="first-occurrence" />)

  const editor = pythonEditor()
  const modKey = /Mac/.test(navigator.platform) ? { metaKey: true } : { ctrlKey: true }

  act(() => { editor.focus() })
  fireEvent.keyDown(editor.contentDOM, { key: 'Enter', ...modKey })
  expect(await screen.findByText('shortcut-run')).toBeInTheDocument()
  expect(request).toHaveBeenNthCalledWith(1, '/v1/runs', {
    signal: expect.any(AbortSignal),
    method: 'POST',
    body: { source: 'print(123)', mode: 'stdin_stdout' },
  })

  fireEvent.keyDown(editor.contentDOM, { key: 'Enter', shiftKey: true, ...modKey })
  expect(await screen.findByText('sub-shortcut')).toBeInTheDocument()
  expect(request).toHaveBeenNthCalledWith(2, '/v1/submissions', {
    method: 'POST',
    body: { slug: 'first-occurrence', mode: 'stdin_stdout', language: 'python', source: 'print(123)', requestId: expect.any(String) },
  })
})

it('persists code drafts per account and problem, isolating different accounts', async () => {
  const { unmount } = render(<CodeEditor {...signedIn} accountId="user-a" slug="two-sum" defaultSource="print(0)" />)
  replaceSource(pythonEditor(), 'print("saved-by-a")')
  unmount()

  const remountA = render(<CodeEditor {...signedIn} accountId="user-a" slug="two-sum" defaultSource="print(0)" />)
  expect(pythonEditor().state.doc.toString()).toBe('print("saved-by-a")')
  remountA.unmount()

  render(<CodeEditor {...signedIn} accountId="user-b" slug="two-sum" defaultSource="print(0)" />)
  expect(pythonEditor().state.doc.toString()).toBe('print(0)')
})

it('blocks duplicate submission while queued and allows exact resubmit after SE', async () => {
  mockDisconnectedStream()
  let resolveSE!: (value: unknown) => void
  const sePromise = new Promise((resolve) => { resolveSE = resolve })
  const request = vi.mocked(authorizedRequest).mockClear()
  request
    .mockResolvedValueOnce({ id: 'sub-se-1', state: 'queued' })
    .mockImplementationOnce(() => sePromise)
    .mockResolvedValueOnce({ id: 'sub-se-2', state: 'queued' })

  vi.useFakeTimers()
  try {
    render(<CodeEditor {...signedIn} accountId="user-se" slug="range-sum-queries" defaultSource="print(42)" />)
    await act(async () => { fireEvent.click(screen.getByRole('button', { name: '提交' })) })
    expect(screen.getByRole('button', { name: '已提交' })).toBeDisabled()

    await act(async () => {
      resolveSE({ id: 'sub-se-1', state: 'failed', verdict: 'SE' })
      await sePromise
    })
    expect(within(screen.getByRole('status', { name: '提交状态' })).getByText('已提交 · 系统错误')).toBeInTheDocument()
    expect(pythonEditor().state.doc.toString()).toBe('print(42)')
    const retryBtn = screen.getByRole('button', { name: '重新提交' })
    expect(retryBtn).toBeEnabled()

    await act(async () => { fireEvent.click(retryBtn) })
    expect(request).toHaveBeenNthCalledWith(3, '/v1/submissions', {
      method: 'POST',
      body: { slug: 'range-sum-queries', mode: 'stdin_stdout', language: 'python', source: 'print(42)', requestId: expect.any(String) },
    })
    expect(screen.getByRole('button', { name: '已提交' })).toBeDisabled()
  } finally {
    vi.useRealTimers()
  }
})

it('shows Retry-After countdown on 429 duplicate error and re-enables submit when expired', async () => {
  vi.useFakeTimers()
  try {
    const request = vi.mocked(authorizedRequest).mockClear()
    request.mockRejectedValueOnce(new ApiError(429, {
      reason: 'ERROR_REASON_SUBMISSION_DUPLICATE',
      retryAfterSeconds: 3,
    }))
    render(<CodeEditor {...signedIn} accountId="user-cd" slug="range-sum-queries" defaultSource="print(7)" />)

    await act(async () => { fireEvent.click(screen.getByRole('button', { name: '提交' })) })
    expect(screen.getByRole('alert')).toHaveTextContent('相同代码刚刚已提交，请等待 3 秒后重试。')
    expect(screen.getByRole('button', { name: '3s 后重试' })).toBeDisabled()

    await act(async () => { await vi.advanceTimersByTimeAsync(1000) })
    expect(screen.getByRole('alert')).toHaveTextContent('请等待 2 秒后重试。')
    expect(screen.getByRole('button', { name: '2s 后重试' })).toBeDisabled()

    await act(async () => { await vi.advanceTimersByTimeAsync(2000) })
    expect(screen.getByRole('button', { name: '提交' })).toBeEnabled()
  } finally {
    vi.useRealTimers()
  }
})

it('inserts Tab at cursor or indents full/multi-line selections with Tab and outdents with Shift-Tab', async () => {
  render(
    <CodeEditor
      {...signedIn}
      slug="tab-indent-test"
      defaultSource={'a = 1\nb = 2'}
      goSource={'package main\n\nfunc main() {\n\ta := 1\n}'}
    />,
  )

  const pressTab = (target: HTMLElement, shiftKey = false) => {
    const event = new KeyboardEvent('keydown', { key: 'Tab', shiftKey, bubbles: true, cancelable: true })
    act(() => { target.dispatchEvent(event) })
    expect(event.defaultPrevented).toBe(true)
  }

  const pyEditor = pythonEditor()
  // 行首按 Tab 插入 4 个空格，Shift-Tab 取消缩进。
  act(() => {
    pyEditor.focus()
    pyEditor.dispatch({ selection: { anchor: 0 } })
  })
  pressTab(pyEditor.contentDOM)
  expect(pyEditor.state.doc.toString()).toBe('    a = 1\nb = 2')
  pressTab(pyEditor.contentDOM, true)
  expect(pyEditor.state.doc.toString()).toBe('a = 1\nb = 2')

  // 行尾（第 5 列）按 Tab 在光标处补齐到第 8 列，不再改动行首。
  act(() => { pyEditor.dispatch({ selection: { anchor: 5 } }) })
  pressTab(pyEditor.contentDOM)
  expect(pyEditor.state.doc.toString()).toBe('a = 1   \nb = 2')
  expect(pyEditor.state.selection.main.head).toBe(8)

  // 2 空格后按 Tab 补齐到第 4 列。
  replaceSource(pyEditor, '  x')
  act(() => { pyEditor.dispatch({ selection: { anchor: 2 } }) })
  pressTab(pyEditor.contentDOM)
  expect(pyEditor.state.doc.toString()).toBe('    x')
  expect(pyEditor.state.selection.main.head).toBe(4)

  // 单行内局部选中按 Tab 替换选区为对齐空格。
  replaceSource(pyEditor, 'a = 1')
  act(() => { pyEditor.dispatch({ selection: { anchor: 2, head: 3 } }) })
  pressTab(pyEditor.contentDOM)
  expect(pyEditor.state.doc.toString()).toBe('a    1')
  expect(pyEditor.state.selection.main.head).toBe(4)

  // 多行选区按 Tab / Shift-Tab 整块缩进与取消缩进。
  replaceSource(pyEditor, 'a = 1\nb = 2')
  act(() => { pyEditor.dispatch({ selection: { anchor: 0, head: pyEditor.state.doc.length } }) })
  pressTab(pyEditor.contentDOM)
  expect(pyEditor.state.doc.toString()).toBe('    a = 1\n    b = 2')
  pressTab(pyEditor.contentDOM, true)
  expect(pyEditor.state.doc.toString()).toBe('a = 1\nb = 2')

  // Go 模式下行首和行尾按 Tab 均在光标处插入 \t，Shift-Tab 取消行首缩进。
  await userEvent.setup().click(radioOption('语言', 'Go'))
  const goContent = screen.getByRole('textbox', { name: 'Go 源码' })
  const goEditor = EditorView.findFromDOM(goContent)
  if (!goEditor) throw new Error('找不到 Go 编辑器')
  const braceLine = goEditor.state.doc.line(5)
  act(() => {
    goEditor.focus()
    goEditor.dispatch({ selection: { anchor: braceLine.from } })
  })
  pressTab(goEditor.contentDOM)
  expect(goEditor.state.doc.toString()).toBe('package main\n\nfunc main() {\n\ta := 1\n\t}')
  pressTab(goEditor.contentDOM, true)
  expect(goEditor.state.doc.toString()).toBe('package main\n\nfunc main() {\n\ta := 1\n}')

  const codeLine = goEditor.state.doc.line(4)
  act(() => { goEditor.dispatch({ selection: { anchor: codeLine.to } }) })
  pressTab(goEditor.contentDOM)
  expect(goEditor.state.doc.toString()).toBe('package main\n\nfunc main() {\n\ta := 1\t\n}')
  pressTab(goEditor.contentDOM, true)
  expect(goEditor.state.doc.toString()).toBe('package main\n\nfunc main() {\na := 1\t\n}')
})

it('uses customInput with slug in function mode for custom runs and failed case reruns', async () => {
  const request = vi.mocked(authorizedRequest).mockClear()
  request
    .mockResolvedValueOnce({ verdict: 'OK', stdout: '[0,1]' })
    .mockResolvedValueOnce({
      id: 'sub-fn-wa',
      state: 'judged',
      verdict: 'WA',
      passedCases: 0,
      totalCases: 2,
      failedCase: { kind: 'sample', ordinal: 1, input: '[3,2,4]\n6', expected: '[1,2]', actual: '[0,1]' },
    })
    .mockResolvedValueOnce({ verdict: 'OK', stdout: '[1,2]' })

  render(
    <CodeEditor
      {...signedIn}
      slug="two-sum"
      modes={['stdin_stdout', 'function']}
      defaultSource={'class Solution:\n    def twoSum(self, nums, target): return [0, 1]'}
      goSource="func twoSum(nums []int, target int) []int { return nil }"
      samples={[{ input: '4 9\n2 7 11 15', expectedOutput: '0 1' }]}
    />,
  )

  const user = userEvent.setup()
  expect(radioOption('模式', '核心代码')).toHaveAttribute('aria-checked', 'true')
  await user.click(radioOption('试跑方式', '自定义输入'))
  const stdinBox = screen.getByLabelText('自定义输入')
  expect(stdinBox).toHaveAttribute('placeholder', '输入测试参数（格式同样例输入）')
  fireEvent.change(stdinBox, { target: { value: '2 9\n2 7' } })
  await user.click(screen.getByRole('button', { name: '试跑' }))

  expect(request).toHaveBeenNthCalledWith(1, '/v1/runs', {
    signal: expect.any(AbortSignal),
    method: 'POST',
    body: {
      source: 'class Solution:\n    def twoSum(self, nums, target): return [0, 1]',
      language: 'python',
      slug: 'two-sum',
      mode: 'function',
      customInput: true,
      stdin: '2 9\n2 7',
    },
  })
  expect(await screen.findByText('[0,1]')).toBeInTheDocument()

  await user.click(screen.getByRole('button', { name: '提交' }))
  await user.click(await screen.findByRole('button', { name: '用此输入重跑' }))
  expect(request).toHaveBeenNthCalledWith(3, '/v1/runs', {
    signal: expect.any(AbortSignal),
    method: 'POST',
    body: {
      source: 'class Solution:\n    def twoSum(self, nums, target): return [0, 1]',
      language: 'python',
      slug: 'two-sum',
      mode: 'function',
      customInput: true,
      stdin: '[3,2,4]\n6',
    },
  })

  // 切换到 ACM 模式后使用独立代码草稿与提交状态，提交按钮应重新可用。
  await user.click(radioOption('模式', 'ACM'))
  expect(pythonEditor().state.doc.toString()).toContain('import sys')
  expect(screen.getByRole('button', { name: '提交' })).toBeEnabled()
  await user.click(radioOption('模式', '核心代码'))
  expect(pythonEditor().state.doc.toString()).toContain('class Solution:')
})

it('reuses requestId on network retry and rotates it on code edit or SE resubmit', async () => {
  const request = vi.mocked(authorizedRequest).mockClear()
  request
    .mockRejectedValueOnce(new NetworkError('offline'))
    .mockResolvedValueOnce({ id: 'sub-se-1', state: 'failed', verdict: 'SE' })
    .mockResolvedValueOnce({ id: 'sub-ok-2', state: 'judged', verdict: 'AC' })
    .mockResolvedValueOnce({ id: 'sub-ok-3', state: 'judged', verdict: 'AC' })

  render(<CodeEditor {...signedIn} slug="range-sum-queries" defaultSource="print(1)" />)
  const submitButton = () => screen.getByRole('button', { name: /^(提交|重新提交)$/ })

  // 第 1 次：网络错误；第 2 次重试须复用同一个 requestId。
  await act(async () => { fireEvent.click(submitButton()) })
  expect(screen.getByRole('alert')).toHaveTextContent('将复用同一次请求标识')
  await act(async () => { fireEvent.click(submitButton()) })

  const firstBody = request.mock.calls[0]?.[1]?.body as { requestId: string }
  const retryBody = request.mock.calls[1]?.[1]?.body as { requestId: string }
  expect(firstBody.requestId).toBeTruthy()
  expect(retryBody.requestId).toBe(firstBody.requestId)

  // SE 后主动点「重新提交」必须使用新的 requestId。
  await act(async () => { fireEvent.click(submitButton()) })
  const seRetryBody = request.mock.calls[2]?.[1]?.body as { requestId: string }
  expect(seRetryBody.requestId).toBeTruthy()
  expect(seRetryBody.requestId).not.toBe(firstBody.requestId)

  // 修改代码后提交使用新的 requestId。
  replaceSource(pythonEditor(), 'print(2)')
  await act(async () => { fireEvent.click(submitButton()) })
  const editedBody = request.mock.calls[3]?.[1]?.body as { requestId: string }
  expect(editedBody.requestId).toBeTruthy()
  expect(editedBody.requestId).not.toBe(seRetryBody.requestId)
})

it.each([true, false])('preserves conflicting guest and account drafts (initial login %s)', (initialLogin) => {
  const slug = 'conflicting-drafts'
  saveCodeDraft('alice', slug, 'stdin_stdout', 'python', 'account', '')
  saveCodeDraft(undefined, slug, 'stdin_stdout', 'python', 'guest', '')
  const editor = <CodeEditor {...signedIn} accountId="alice" slug={slug} />
  const { rerender } = render(initialLogin ? editor : <CodeEditor {...signedIn} signedIn={false} slug={slug} />)
  if (!initialLogin) rerender(editor)
  expect(pythonEditor().state.doc.toString()).toBe('account')
  expect(loadCodeDraft('alice', slug, 'stdin_stdout', 'python')).toBe('account')
  expect(loadCodeDraft(undefined, slug, 'stdin_stdout', 'python')).toBe('guest')
})

it.each([true, false])('clears the guest draft only after successful migration (write succeeds %s)', (success) => {
  const slug = 'guest-migration'
  const { rerender } = render(<CodeEditor {...signedIn} signedIn={false} slug={slug} />)
  replaceSource(pythonEditor(), 'guest')
  const write = vi.spyOn(Storage.prototype, 'setItem')
  if (!success) write.mockImplementation(() => { throw new Error('storage full') })
  try {
    rerender(<CodeEditor {...signedIn} accountId="alice" slug={slug} />)
    expect(loadCodeDraft('alice', slug, 'stdin_stdout', 'python')).toBe(success ? 'guest' : undefined)
    expect(loadCodeDraft(undefined, slug, 'stdin_stdout', 'python')).toBe(success ? undefined : 'guest')
  } finally {
    write.mockRestore()
  }
})

it('never restores an unavailable mode into the ACM draft', () => {
  const slug = 'retired-mode'
  saveCodeDraft('alice', slug, 'stdin_stdout', 'python', 'ACM work', '')
  render(<CodeEditor {...signedIn} accountId="alice" slug={slug} modes={['stdin_stdout']}
    restoreRequest={{ token: 1, mode: 'function', language: 'python', source: 'old function' }} />)
  expect(pythonEditor().state.doc.toString()).toBe('ACM work')
  expect(loadCodeDraft('alice', slug, 'stdin_stdout', 'python')).toBe('ACM work')
})
