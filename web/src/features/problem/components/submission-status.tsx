import { Button } from '../../../components/ui/button'
import { cn } from '../../../lib/utils'
import {
  isSubmissionPending,
  submissionCaseKindLabels,
  submissionVerdictLabels,
  verdictTone,
  type SubmissionFailedCase,
  type SubmissionReceipt,
  type VerdictTone,
} from '../submission'
import { HackReviewPanel } from './hack-review-panel'
import { WADiagnosisPanel } from './wa-diagnosis-panel'

export function OutputBlock({ label, value }: { label: string; value?: string }) {
  return (
    <div>
      <p className="text-sm text-muted">{label}</p>
      <pre className="mt-1 overflow-x-auto font-mono text-sm text-ink">{value || '（空）'}</pre>
    </div>
  )
}

export function SubmissionDiagnostics({ receipt, onRerunFailedCase }: {
  receipt: SubmissionReceipt
  onRerunFailedCase?: (failedCase: SubmissionFailedCase) => void
}) {
  const pending = isSubmissionPending(receipt.state)
  const hasPassed = receipt.passedCases !== undefined && receipt.totalCases !== undefined
  const hasMetrics = !pending && (hasPassed || receipt.timeMs !== undefined || receipt.memoryKb !== undefined)
  const failedCase = receipt.failedCase

  return (
    <>
      {hasMetrics && (
        <dl className="flex flex-wrap gap-x-5 gap-y-2 border-t border-line pt-3 text-sm">
          {hasPassed && (
            <div className="flex gap-2">
              <dt className="text-muted">通过用例</dt>
              <dd className="font-mono text-ink">{receipt.passedCases} / {receipt.totalCases}</dd>
            </div>
          )}
          {receipt.timeMs !== undefined && (
            <div className="flex gap-2">
              <dt className="text-muted">运行耗时</dt>
              <dd className="font-mono text-ink">{receipt.timeMs} ms</dd>
            </div>
          )}
          {receipt.memoryKb !== undefined && (
            <div className="flex gap-2">
              <dt className="text-muted">峰值内存</dt>
              <dd className="font-mono text-ink">{receipt.memoryKb} KB</dd>
            </div>
          )}
        </dl>
      )}

      {receipt.compileOutput && (
        <section className="border-t border-line pt-3">
          <OutputBlock label="编译诊断" value={receipt.compileOutput} />
        </section>
      )}

      {failedCase && (
        <section className="space-y-2 border-t border-line pt-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex flex-wrap items-baseline gap-2">
              <h3 className="text-sm font-medium text-ink">
                首个失败用例 · {submissionCaseKindLabels[failedCase.kind] ?? failedCase.kind} {failedCase.ordinal}
              </h3>
              {failedCase.truncated && (
                <span className="text-xs text-muted">部分字段超过 4 KiB 已截断</span>
              )}
            </div>
            {onRerunFailedCase && (
              <Button type="button" variant="secondary" size="sm" onClick={() => onRerunFailedCase(failedCase)}>
                用此输入重跑
              </Button>
            )}
          </div>
          <OutputBlock label="输入" value={failedCase.input} />
          <OutputBlock label="期望输出" value={failedCase.expected} />
          <OutputBlock label="实际输出" value={failedCase.actual} />
          {failedCase.stderr && (
            <OutputBlock label="标准错误" value={failedCase.stderr} />
          )}
        </section>
      )}

      {!pending && receipt.state === 'judged' && receipt.verdict === 'WA' && receipt.id && (
        <WADiagnosisPanel submissionId={receipt.id} onRerunFailedCase={onRerunFailedCase} />
      )}

      {!pending && receipt.state === 'judged' && receipt.verdict === 'AC' && receipt.id && (
        <HackReviewPanel submissionId={receipt.id} onRerunFailedCase={onRerunFailedCase} />
      )}
    </>
  )
}

const statusCardStyles: Record<VerdictTone, string> = {
  accent: 'border-accent-line bg-accent-soft',
  danger: 'border-danger-line bg-danger-soft',
  warning: 'border-warning-line bg-warning-soft',
  neutral: 'border-line bg-canvas',
}

const statusHeadingStyles: Record<VerdictTone, string> = {
  accent: 'text-accent',
  danger: 'text-danger',
  warning: 'text-warning',
  neutral: 'text-ink',
}

export function SubmissionStatusCard({
  receipt,
  alreadySubmitted,
  statusError,
  onRetryStatus,
  onRerunFailedCase,
}: {
  receipt: SubmissionReceipt
  alreadySubmitted: boolean
  statusError?: string
  onRetryStatus?: () => void
  onRerunFailedCase?: (failedCase: SubmissionFailedCase) => void
}) {
  const pending = isSubmissionPending(receipt.state)
  const prefix = alreadySubmitted ? '已提交' : '上次提交'
  const verdict = receipt.verdict || (receipt.state === 'failed' ? 'SE' : '')
  const tone: VerdictTone = pending ? 'accent' : verdictTone(verdict)

  let heading = `${prefix}，判题中…`
  if (receipt.state === 'queued') {
    heading = `${prefix}，等待判题`
  } else if (!pending) {
    heading = verdict ? `${prefix} · ${submissionVerdictLabels[verdict] ?? verdict}` : `${prefix} · 判题完成`
  }

  return (
    <div
      role="status"
      aria-label="提交状态"
      className={cn('space-y-3 rounded-xl border p-3', statusCardStyles[tone])}
    >
      <div>
        <div className="flex flex-wrap items-center justify-between gap-2">
          <p className={cn('font-medium', statusHeadingStyles[tone])}>
            {heading}
          </p>
          {!pending && verdict && (
            <span className="rounded bg-panel px-2 py-0.5 font-mono text-xs font-medium text-ink">
              {verdict}
            </span>
          )}
        </div>
        <p className="mt-1 flex flex-wrap items-baseline gap-x-2 text-sm text-muted">
          提交 ID <code className="font-mono wrap-anywhere text-ink">{receipt.id}</code>
        </p>
      </div>

      <SubmissionDiagnostics receipt={receipt} onRerunFailedCase={onRerunFailedCase} />

      {pending && statusError && (
        <div className="flex flex-wrap items-center justify-between gap-2 border-t border-line pt-3">
          <p role="alert" className="text-sm text-danger">{statusError}</p>
          {onRetryStatus && (
            <Button type="button" variant="secondary" size="sm" onClick={onRetryStatus}>
              重新查询
            </Button>
          )}
        </div>
      )}
    </div>
  )
}
