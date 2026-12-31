import { AlertTriangle, CheckCircle2, Loader2, ShieldAlert, ShieldCheck } from 'lucide-react'
import { useState } from 'react'
import { Button } from '../../../components/ui/button'
import { describeHackReviewError, requestHackReview, type HackReviewResult } from '../hack-review'
import type { SubmissionFailedCase } from '../submission'

export function HackReviewPanel({
  submissionId,
  onRerunFailedCase,
}: {
  submissionId: string
  onRerunFailedCase?: (failedCase: SubmissionFailedCase) => void
}) {
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<string>()
  const [result, setResult] = useState<HackReviewResult>()

  async function handleRunReview() {
    setPending(true)
    setError(undefined)
    try {
      const resp = await requestHackReview(submissionId)
      setResult(resp.result)
    } catch (err) {
      setError(describeHackReviewError(err))
    } finally {
      setPending(false)
    }
  }

  return (
    <section aria-label="LLM Hack 边界复核" className="border-t border-line pt-3 space-y-2.5">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex items-center gap-1.5 text-xs text-muted">
          <ShieldCheck className="size-3.5 text-accent" aria-hidden="true" />
          <span>想确认代码是否漏掉隐藏边界或复杂度瓶颈？</span>
        </div>
        <Button
          type="button"
          variant="secondary"
          size="sm"
          disabled={pending}
          onClick={() => { void handleRunReview() }}
        >
          {pending ? (
            <>
              <Loader2 className="size-3.5 animate-spin" aria-hidden="true" />
              正在沙箱对拍挑战…
            </>
          ) : result ? (
            '重新复核'
          ) : (
            '挑战边界 / LLM Hack 复核'
          )}
        </Button>
      </div>

      {error && (
        <p role="alert" className="rounded-lg border border-danger-line bg-panel px-3 py-2 text-xs text-danger">
          {error}
        </p>
      )}

      {result && (
        <div
          className={
            result.hacked
              ? 'space-y-2.5 rounded-xl border border-danger-line bg-panel p-3.5 text-xs'
              : 'space-y-2 rounded-xl border border-accent-line bg-panel p-3.5 text-xs'
          }
        >
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex items-center gap-1.5 font-semibold text-ink">
              {result.hacked ? (
                <>
                  <ShieldAlert className="size-4 text-danger" aria-hidden="true" />
                  <span className="text-danger">
                    沙箱实证发现未覆盖边界反例（{result.verdict || 'WA'}）
                  </span>
                </>
              ) : (
                <>
                  <CheckCircle2 className="size-4 text-accent" aria-hidden="true" />
                  <span className="text-accent">
                    通过沙箱 Hack 挑战（实测 {result.trialsRun ?? 0} 组边界输入，未发现反例）
                  </span>
                </>
              )}
            </div>
            <div className="flex items-center gap-1.5 text-[11px] text-muted">
              {result.cached && (
                <span className="rounded-full bg-elevated px-2 py-0.5">24h 缓存命中</span>
              )}
              {result.candidateId && (
                <span className="rounded-full bg-warning-soft px-2 py-0.5 text-warning">
                  已收录管理员候选用例池
                </span>
              )}
            </div>
          </div>

          {result.summary && <p className="text-ink">{result.summary}</p>}
          {result.complexityAnalysis && (
            <p className="rounded-lg bg-canvas px-3 py-2 text-muted">
              <strong className="font-medium text-ink">复杂度与代码简评：</strong>
              {result.complexityAnalysis}
            </p>
          )}

          {result.hacked && result.counterexample && (
            <div className="space-y-2 border-t border-line pt-2.5">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <span className="inline-flex items-center gap-1 font-medium text-ink">
                  <AlertTriangle className="size-3.5 text-warning" aria-hidden="true" />
                  沙箱实证反例（已与题目标程对拍核实）
                </span>
                {onRerunFailedCase && result.counterexample.input !== undefined && (
                  <Button
                    type="button"
                    variant="secondary"
                    size="sm"
                    onClick={() =>
                      onRerunFailedCase({
                        kind: 'edge',
                        ordinal: 1,
                        input: result.counterexample?.input ?? '',
                        expected: result.counterexample?.expected ?? '',
                        actual: result.counterexample?.actual ?? '',
                        stderr: result.counterexample?.userStderr ?? '',
                        truncated: result.counterexample?.truncated ?? false,
                      })
                    }
                  >
                    用此反例重跑
                  </Button>
                )}
              </div>
              <div className="grid gap-2 sm:grid-cols-3">
                <div className="rounded-lg border border-line bg-canvas p-2">
                  <p className="text-[11px] text-muted">Hack 输入</p>
                  <pre className="mt-1 overflow-x-auto font-mono text-xs text-ink">
                    {result.counterexample.input || '（空）'}
                  </pre>
                </div>
                <div className="rounded-lg border border-line bg-canvas p-2">
                  <p className="text-[11px] text-muted">标程期望输出</p>
                  <pre className="mt-1 overflow-x-auto font-mono text-xs text-ink">
                    {result.counterexample.expected || '（空）'}
                  </pre>
                </div>
                <div className="rounded-lg border border-line bg-canvas p-2">
                  <p className="text-[11px] text-muted">你的实际输出</p>
                  <pre className="mt-1 overflow-x-auto font-mono text-xs text-ink">
                    {result.counterexample.actual || (result.counterexample.userStderr ? `stderr: ${result.counterexample.userStderr}` : '（空）')}
                  </pre>
                </div>
              </div>
            </div>
          )}
        </div>
      )}
    </section>
  )
}
