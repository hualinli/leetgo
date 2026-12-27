import { CheckCircle2, Sparkles, Square } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { Button } from '../../../components/ui/button'
import {
  describeDiagnosisError,
  streamWADiagnosis,
  type CompareCaseTrial,
  type DiagnoseProgress,
  type DiagnoseResult,
  type VerifiedCounterexample,
  type VerifyFixTrial,
} from '../diagnose'
import type { SubmissionFailedCase } from '../submission'

interface DiagnosisState {
  submissionId: string
  running: boolean
  progress?: DiagnoseProgress
  verifyTrials: VerifyFixTrial[]
  caseTrials: CompareCaseTrial[]
  result?: DiagnoseResult
  error: string
}

function emptyState(submissionId: string): DiagnosisState {
  return { submissionId, running: false, verifyTrials: [], caseTrials: [], error: '' }
}

export function WADiagnosisPanel({
  submissionId,
  onRerunFailedCase,
}: {
  submissionId: string
  onRerunFailedCase?: (failedCase: SubmissionFailedCase) => void
}) {
  const [state, setState] = useState<DiagnosisState>(() => emptyState(submissionId))
  const abortRef = useRef<AbortController | null>(null)

  const current = state.submissionId === submissionId ? state : emptyState(submissionId)

  useEffect(() => () => {
    abortRef.current?.abort()
    abortRef.current = null
  }, [submissionId])

  function stopDiagnosis() {
    abortRef.current?.abort()
    abortRef.current = null
    setState((prev) => (prev.submissionId === submissionId ? { ...prev, running: false } : prev))
  }

  async function startDiagnosis() {
    abortRef.current?.abort()
    const controller = new AbortController()
    abortRef.current = controller
    setState({
      submissionId,
      running: true,
      progress: { stage: 'loading', message: '正在后台分析代码并准备教学引导…' },
      verifyTrials: [],
      caseTrials: [],
      result: undefined,
      error: '',
    })

    try {
      const result = await streamWADiagnosis(
        submissionId,
        {
          onProgress: (progress) => {
            setState((prev) => (prev.submissionId === submissionId ? { ...prev, progress } : prev))
          },
          onVerifyTrial: (trial) => {
            setState((prev) => (
              prev.submissionId === submissionId
                ? { ...prev, verifyTrials: [...prev.verifyTrials, trial] }
                : prev
            ))
          },
          onCaseTrial: (trial) => {
            setState((prev) => (
              prev.submissionId === submissionId
                ? { ...prev, caseTrials: [...prev.caseTrials, trial] }
                : prev
            ))
          },
          onResult: (finalResult) => {
            setState((prev) => (
              prev.submissionId === submissionId
                ? { ...prev, result: finalResult, running: false }
                : prev
            ))
          },
        },
        controller.signal,
      )
      if (!controller.signal.aborted) {
        setState((prev) => {
          if (prev.submissionId !== submissionId) return prev
          const finalRes = result ?? prev.result
          return {
            ...prev,
            result: finalRes,
            running: false,
            error: finalRes ? prev.error : (prev.error || '诊断连接提前中断，未收到最终结论，请重试。'),
          }
        })
      }
    } catch (error) {
      if (controller.signal.aborted) return
      setState((prev) => (
        prev.submissionId === submissionId
          ? { ...prev, running: false, error: describeDiagnosisError(error) }
          : prev
      ))
    } finally {
      if (abortRef.current === controller) {
        abortRef.current = null
      }
    }
  }

  function rerunVerified(ce: VerifiedCounterexample) {
    onRerunFailedCase?.({
      kind: 'sample',
      ordinal: 0,
      input: ce.input ?? '',
      expected: ce.expected ?? '',
      actual: ce.actual ?? '',
      stderr: ce.userStderr ?? '',
      truncated: ce.truncated,
    })
  }

  const result = current.result
  const verified = result?.foundCounterexample ? result.verifiedCounterexample : undefined
  const hasLocation = Boolean(result && (result.rootCause || result.lineStart))
  const hasSuggestion = Boolean(result?.suggestion)
  const hasProcessLog = current.verifyTrials.length > 0 || current.caseTrials.length > 0

  return (
    <section aria-label="WA 辅助诊断" className="space-y-3 border-t border-line pt-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex items-center gap-1.5 text-sm font-medium text-ink">
          <Sparkles className="size-4 text-accent" aria-hidden="true" />
          <span>AI 助教排查</span>
        </div>
        {current.running ? (
          <Button type="button" variant="secondary" size="sm" onClick={stopDiagnosis}>
            <Square className="size-3.5" aria-hidden="true" />
            取消
          </Button>
        ) : (
          <Button type="button" variant="secondary" size="sm" onClick={() => { void startDiagnosis() }}>
            <Sparkles className="size-3.5" aria-hidden="true" />
            {result ? '重新排查' : '帮我排查'}
          </Button>
        )}
      </div>

      {current.running && current.progress && (
        <div role="status" className="space-y-1 rounded-lg border border-line bg-panel px-3 py-2 text-xs text-muted">
          <p className="text-ink">{current.progress.message || '正在分析…'}</p>
          {current.progress.maxRounds ? (
            <p className="font-mono text-[11px] text-muted">
              轮次 {current.progress.round ?? 0}/{current.progress.maxRounds}
              {current.progress.maxVerifyCalls ? ` · 后台验证 ${current.progress.verifyCalls ?? 0}/${current.progress.maxVerifyCalls}` : ''}
              {` · 教学用例 ${current.progress.compareCalls ?? 0}/${current.progress.maxCompareCalls ?? 0}`}
            </p>
          ) : null}
        </div>
      )}

      {current.error && (
        <p role="alert" className="text-sm text-danger">{current.error}</p>
      )}

      {result && (
        <div className="space-y-3 rounded-lg border border-line bg-panel p-3.5 text-sm">
          {/* 顶部验证徽章 */}
          <div className="flex flex-wrap items-center gap-2 text-xs">
            {result.fixVerified ? (
              <span className="inline-flex items-center gap-1 rounded-full border border-accent-line bg-accent-soft px-2 py-0.5 font-medium text-accent">
                <CheckCircle2 className="size-3.5" aria-hidden="true" />
                后台已验证最小修复 AC
              </span>
            ) : (
              <span className="inline-flex items-center rounded-full border border-warning-line bg-warning-soft px-2 py-0.5 text-warning">
                未完成后台全量修复验证
              </span>
            )}
            {(result.attemptNumber ?? 1) > 1 && (
              <span className="rounded-full bg-elevated px-2 py-0.5 text-muted">
                本题第 {result.attemptNumber} 次连续排查
              </span>
            )}
          </div>

          {/* 默认展示层：启发式思考引导（不剧透改法） */}
          <div className="space-y-1">
            <p className="text-xs font-medium text-muted">思考引导</p>
            <p className="leading-relaxed text-ink">
              {result.guidance || result.summary || '请结合下方极简用例手算排查边界条件。'}
            </p>
          </div>

          {/* 默认展示层：单个极简教学用例 + 一键重跑 */}
          {verified ? (
            <div className="space-y-2 border-t border-line pt-2.5">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="flex flex-wrap items-baseline gap-2">
                  <h4 className="text-xs font-medium text-ink">极简教学用例</h4>
                  <span className="text-xs text-muted">
                    {verified.truncated ? '输出超过 4 KiB 已截断' : '建议先用手算走一遍并尝试自己修改'}
                  </span>
                </div>
                {onRerunFailedCase && (
                  <Button type="button" variant="secondary" size="sm" onClick={() => rerunVerified(verified)}>
                    用此输入重跑
                  </Button>
                )}
              </div>
              <CounterexampleBlock label="输入" value={verified.input} />
              <div className="grid gap-2 sm:grid-cols-2">
                <CounterexampleBlock label="期望输出" value={verified.expected} />
                <CounterexampleBlock label="当前输出" value={verified.actual} />
              </div>
              {verified.userStderr && (
                <CounterexampleBlock label="标准错误" value={verified.userStderr} />
              )}
            </div>
          ) : (
            <p className="border-t border-line pt-2 text-xs text-muted">
              本次未构造出额外教学用例{result.budgetExhausted ? '（已达排查预算上限）' : ''}。
            </p>
          )}

          {/* 折叠层 1：具体问题定位（默认隐藏，防剧透） */}
          {hasLocation && (
            <details className="rounded-lg border border-line bg-canvas px-3 py-2 text-xs">
              <summary className="cursor-pointer font-medium text-ink select-none">
                查看具体问题定位（行号与错因）
              </summary>
              <div className="mt-2 space-y-1.5 border-t border-line pt-2">
                {result.lineStart ? (
                  <p className="font-mono text-accent">
                    问题行号：第 {result.lineStart}{result.lineEnd && result.lineEnd > result.lineStart ? `–${result.lineEnd}` : ''} 行
                  </p>
                ) : null}
                {result.rootCause && (
                  <p className="leading-relaxed text-ink">
                    <span className="text-muted">
                      {result.fixVerified ? '根因定位：' : '初步判断（未跑通全量验证）：'}
                    </span>
                    {result.rootCause}
                  </p>
                )}
              </div>
            </details>
          )}

          {/* 折叠层 2：修改思路（默认隐藏，防剧透） */}
          {hasSuggestion && (
            <details className="rounded-lg border border-line bg-canvas px-3 py-2 text-xs">
              <summary className="cursor-pointer font-medium text-ink select-none">
                卡住了？查看修改思路
              </summary>
              <p className="mt-2 border-t border-line pt-2 leading-relaxed text-ink">
                {result.suggestion}
              </p>
            </details>
          )}

          {/* 折叠过程日志与指标 */}
          <details className="border-t border-line pt-2 text-xs text-muted">
            <summary className="cursor-pointer font-mono select-none">
              诊断过程 · {result.roundsUsed ?? 0} 轮
              {result.verifyCallsUsed ? ` · ${result.verifyCallsUsed} 次后台验证` : ''}
              {` · ${result.compareCallsUsed ?? 0} 次对拍 · ${result.durationMs ?? 0} ms`}
              {result.totalTokens ? ` · ${result.totalTokens} tokens` : ''}
            </summary>
            {hasProcessLog && (
              <div className="mt-2 space-y-2">
                {current.verifyTrials.length > 0 && (
                  <ul aria-label="后台修复验证" className="space-y-1">
                    {current.verifyTrials.map((vt, idx) => (
                      <li key={vt.ordinal ?? idx} className="flex flex-wrap items-center justify-between gap-2 rounded border border-line bg-canvas px-2.5 py-1.5">
                        <span className="font-mono">后台验证 #{vt.ordinal ?? idx + 1}</span>
                        <span className={vt.accepted ? 'font-medium text-accent' : 'text-warning'}>
                          {vt.verdict || '-'} ({vt.passedCases ?? 0}/{vt.totalCases ?? 0})
                        </span>
                      </li>
                    ))}
                  </ul>
                )}
                {current.caseTrials.length > 0 && (
                  <ul aria-label="沙箱对拍试验" className="space-y-1">
                    {current.caseTrials.map((trial, idx) => (
                      <li key={trial.ordinal ?? idx} className="space-y-1 rounded border border-line bg-canvas px-2.5 py-1.5">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                          <span className="font-mono">对拍 #{trial.ordinal ?? idx + 1}</span>
                          {!trial.valid ? (
                            <span className="text-warning">输入不合法：{trial.validationError || '格式错误'}</span>
                          ) : trial.verifiedDiff ? (
                            <span className="font-medium text-danger">复现差异</span>
                          ) : trial.matched ? (
                            <span className="text-accent">输出一致</span>
                          ) : (
                            <span className="text-warning">非 WA 差异（用户：{trial.userVerdict || '-'} / 标程：{trial.refVerdict || '-'}）</span>
                          )}
                        </div>
                        {trial.input && (
                          <pre className="overflow-x-auto font-mono text-[11px] text-ink">{trial.input}</pre>
                        )}
                      </li>
                    ))}
                  </ul>
                )}
              </div>
            )}
          </details>
        </div>
      )}
    </section>
  )
}

function CounterexampleBlock({ label, value }: { label: string; value?: string }) {
  return (
    <div>
      <p className="text-xs text-muted">{label}</p>
      <pre className="mt-1 overflow-x-auto rounded border border-line bg-canvas px-2.5 py-1.5 font-mono text-xs text-ink">
        {value || '（空）'}
      </pre>
    </div>
  )
}
