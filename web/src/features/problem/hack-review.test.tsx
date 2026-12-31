import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { HackCandidatesPanel } from '../admin/components/hack-candidates-panel'
import { SESSION_STORAGE_KEY } from '../auth/session'
import type { TokenPairResponse } from '../auth/types'
import { HackReviewPanel } from './components/hack-review-panel'

const tokens: TokenPairResponse = {
  accessToken: 'access-token',
  refreshToken: 'refresh-token',
  accessExpiresAt: new Date(Date.now() + 10 * 60_000).toISOString(),
}

function json(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

function renderWithQuery(ui: React.ReactElement) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(<QueryClientProvider client={client}>{ui}</QueryClientProvider>)
}

describe('LLM Hack Review & Admin Candidate Pool', () => {
  it('displays sandbox-verified Hack counterexample on AC submission and triggers rerun callback', async () => {
    window.localStorage.setItem(SESSION_STORAGE_KEY, JSON.stringify(tokens))
    const onRerun = vi.fn()
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      if (url === '/v1/submissions/ABCDEFGHIJKLMNOPQRSTUVWX23/hack-review' && init?.method === 'POST') {
        return json({
          result: {
            submissionId: 'ABCDEFGHIJKLMNOPQRSTUVWX23',
            problemVersionId: 'VER1',
            cached: false,
            hacked: true,
            verdict: 'WA',
            summary: '代码在负数输入边界上提前返回 0',
            complexityAnalysis: '时间复杂度 O(n)，空间复杂度 O(1)。',
            candidateId: 'CAND001',
            trialsRun: 2,
            counterexample: {
              input: '2\n-5 -3',
              expected: '-3',
              actual: '0',
            },
          },
        })
      }
      throw new Error(`unexpected request: ${init?.method ?? 'GET'} ${url}`)
    }))

    const user = userEvent.setup()
    renderWithQuery(<HackReviewPanel submissionId="ABCDEFGHIJKLMNOPQRSTUVWX23" onRerunFailedCase={onRerun} />)

    await user.click(screen.getByRole('button', { name: /挑战边界/ }))
    expect(await screen.findByText(/沙箱实证发现未覆盖边界反例（WA）/)).toBeInTheDocument()
    expect(screen.getByText('已收录管理员候选用例池')).toBeInTheDocument()
    expect(screen.getByText(/时间复杂度 O\(n\)/)).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: '用此反例重跑' }))
    expect(onRerun).toHaveBeenCalledWith(expect.objectContaining({ input: '2\n-5 -3', expected: '-3', actual: '0' }))
  })

  it('lets admins review and adopt a Hack candidate into a new problem version', async () => {
    window.localStorage.setItem(SESSION_STORAGE_KEY, JSON.stringify(tokens))
    let adopted = false
    const onAdopted = vi.fn()
    vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      if (url.startsWith('/v1/admin/hack-candidates?') && (!init?.method || init.method === 'GET')) {
        return json({
          candidates: adopted
            ? []
            : [{
                id: 'CAND0000000000000000000001',
                problemSlug: 'maximum-subarray',
                problemTitle: '最大子数组和',
                problemVersionId: 'VER1',
                submissionId: 'SUB1',
                input: '2\n-5 -3',
                expectedOutput: '-3',
                actualOutput: '0',
                userVerdict: 'WA',
                analysis: '全负数边界未覆盖',
                status: 'pending',
              }],
        })
      }
      if (url === '/v1/admin/hack-candidates/CAND0000000000000000000001/adopt' && init?.method === 'POST') {
        adopted = true
        return json({
          candidate: { id: 'CAND0000000000000000000001', problemSlug: 'maximum-subarray', status: 'adopted' },
          newProblemVersion: 2,
        })
      }
      throw new Error(`unexpected request: ${init?.method ?? 'GET'} ${url}`)
    }))

    const user = userEvent.setup()
    renderWithQuery(<HackCandidatesPanel userId={undefined} onAdopted={onAdopted} />)

    expect(await screen.findByText('最大子数组和')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /采纳并升版加入边界用例/ }))
    expect(await screen.findByText(/已自动发布 v2/)).toBeInTheDocument()
    expect(onAdopted).toHaveBeenCalledTimes(1)
  })
})
