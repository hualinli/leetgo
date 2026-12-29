import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../lib/http'
import { WADiagnosisPanel } from './components/wa-diagnosis-panel'
import * as session from '../auth/session'

function sseResponse(frames: string[]) {
  const encoder = new TextEncoder()
  const stream = new ReadableStream<Uint8Array>({
    start(controller) {
      for (const frame of frames) {
        controller.enqueue(encoder.encode(frame))
      }
      controller.close()
    },
  })
  return new Response(stream, {
    status: 200,
    headers: { 'Content-Type': 'text/event-stream' },
  })
}

describe('WADiagnosisPanel', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('streams verify_fix + minimal teaching case, keeps location/fix collapsed by default, and triggers rerun', async () => {
    const spy = vi.spyOn(session, 'authorizedEventStream').mockResolvedValueOnce(sseResponse([
      'event: progress\ndata: {"stage":"thinking","message":"第 1/5 轮推理分析中…","round":1,"maxRounds":5,"verifyCalls":0,"maxVerifyCalls":2,"compareCalls":0,"maxCompareCalls":3}\n\n',
      'event: verify\ndata: {"ordinal":1,"accepted":true,"verdict":"AC","passedCases":5,"totalCases":5}\n\n',
      'event: case\ndata: {"ordinal":1,"valid":true,"verifiedDiff":true,"input":"2 1\\n1 2\\n0 1","expected":"3\\n","actual":"1\\n"}\n\n',
      'event: result\ndata: {"submissionId":"AAAAAAAAAAAAAAAAAAAAAAAAAA","foundCounterexample":true,"fixVerified":true,"verifyCallsUsed":1,"attemptNumber":2,"guidance":"试试手算这个小例子，看看右端点元素是否被算进区间和。","summary":"右端点少算一位","rootCause":"第 12 行使用了 pref[r] 而不是 pref[r+1]","suggestion":"把查询公式改成 pref[r+1] - pref[l]","lineStart":12,"lineEnd":14,"verifiedCounterexample":{"input":"2 1\\n1 2\\n0 1","expected":"3\\n","actual":"1\\n"},"roundsUsed":2,"compareCallsUsed":1,"totalTokens":320,"durationMs":410}\n\n',
    ]))

    const onRerun = vi.fn()
    render(<WADiagnosisPanel submissionId="AAAAAAAAAAAAAAAAAAAAAAAAAA" onRerunFailedCase={onRerun} />)

    fireEvent.click(screen.getByRole('button', { name: '帮我排查' }))

    await waitFor(() => {
      expect(screen.getByText('试试手算这个小例子，看看右端点元素是否被算进区间和。')).toBeTruthy()
    })
    expect(spy).toHaveBeenCalledWith(
      '/v1/submissions/AAAAAAAAAAAAAAAAAAAAAAAAAA/diagnose',
      expect.any(AbortSignal),
      { method: 'POST' },
    )
    expect(screen.getByText('候选代码通过该版本测试')).toBeTruthy()
    expect(screen.getByText(/原因、行号和修改建议均为 AI 推测/)).toBeTruthy()
    expect(screen.queryByText(/根因定位|已验证最小修复/)).toBeNull()
    expect(screen.getByText('本题第 2 次连续排查')).toBeTruthy()

    // 定位与修改思路默认折叠隐藏（<details> 无 open 属性）。
    const locationSummary = screen.getByText('查看可能原因与建议检查的行号')
    const suggestionSummary = screen.getByText('卡住了？查看修改思路')
    expect((locationSummary.closest('details') as HTMLDetailsElement).open).toBe(false)
    expect((suggestionSummary.closest('details') as HTMLDetailsElement).open).toBe(false)

    // 展开后可看到明确行号定位与修改思路。
    expect(screen.getByText('建议检查：第 12–14 行')).toBeTruthy()
    expect(screen.getByText(/第 12 行使用了 pref\[r\]/)).toBeTruthy()
    expect(screen.getByText('把查询公式改成 pref[r+1] - pref[l]')).toBeTruthy()

    fireEvent.click(screen.getByRole('button', { name: '用此输入重跑' }))
    expect(onRerun).toHaveBeenCalledWith(expect.objectContaining({
      input: '2 1\n1 2\n0 1',
      expected: '3\n',
      actual: '1\n',
    }))
  })

  it('labels the explanation as a hypothesis even without a passing candidate', async () => {
    vi.spyOn(session, 'authorizedEventStream').mockResolvedValueOnce(sseResponse([
      'event: result\ndata: {"submissionId":"AAAAAAAAAAAAAAAAAAAAAAAAAA","fixVerified":false,"guidance":"检查边界","rootCause":"区间少了一项"}\n\n',
    ]))
    render(<WADiagnosisPanel submissionId="AAAAAAAAAAAAAAAAAAAAAAAAAA" />)
    fireEvent.click(screen.getByRole('button', { name: '帮我排查' }))
    expect(await screen.findByText(/原因、行号和修改建议均为 AI 推测/)).toBeTruthy()
    expect(screen.getByText('区间少了一项')).toBeTruthy()
  })

  it('aborts in-flight stream when user clicks cancel', async () => {
    let capturedSignal: AbortSignal | undefined
    vi.spyOn(session, 'authorizedEventStream').mockImplementationOnce((_path, signal) => {
      capturedSignal = signal
      return new Promise<Response>((_resolve, reject) => {
        signal.addEventListener('abort', () => reject(new DOMException('Aborted', 'AbortError')))
      })
    })

    render(<WADiagnosisPanel submissionId="BBBBBBBBBBBBBBBBBBBBBBBBBB" />)
    fireEvent.click(screen.getByRole('button', { name: '帮我排查' }))

    const cancelBtn = await screen.findByRole('button', { name: '取消' })
    fireEvent.click(cancelBtn)

    expect(capturedSignal?.aborted).toBe(true)
    await waitFor(() => {
      expect(screen.getByRole('button', { name: '帮我排查' })).toBeTruthy()
    })
  })

  it('shows friendly message on quota exceeded', async () => {
    vi.spyOn(session, 'authorizedEventStream').mockRejectedValueOnce(
      new ApiError(429, { reason: 'ERROR_REASON_AGENT_QUOTA_EXCEEDED', message: 'quota exceeded' }),
    )

    render(<WADiagnosisPanel submissionId="CCCCCCCCCCCCCCCCCCCCCCCCCC" />)
    fireEvent.click(screen.getByRole('button', { name: '帮我排查' }))

    await waitFor(() => {
      expect(screen.getByRole('alert').textContent).toContain('今天的 AI 诊断次数已用完')
    })
  })

  it('shows alert when SSE stream closes before delivering a result', async () => {
    vi.spyOn(session, 'authorizedEventStream').mockResolvedValueOnce(sseResponse([
      'event: progress\ndata: {"stage":"thinking","message":"分析中…"}\n\n',
    ]))

    render(<WADiagnosisPanel submissionId="DDDDDDDDDDDDDDDDDDDDDDDDDD" />)
    fireEvent.click(screen.getByRole('button', { name: '帮我排查' }))

    await waitFor(() => {
      expect(screen.getByRole('alert').textContent).toContain('未收到最终结论')
    })
  })
})
