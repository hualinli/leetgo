import { Button } from '../../components/ui/button'
import { isSubmissionPending, type SubmissionReceipt } from './submission'

const submissionVerdictLabels: Record<string, string> = {
  AC: '通过',
  WA: '解答错误',
  TLE: '超出时间限制',
  MLE: '超出内存限制',
  OLE: '超出输出限制',
  RE: '运行错误',
  CE: '编译错误',
  SE: '系统错误',
}

const caseKindLabels: Record<string, string> = {
  sample: '公开样例',
  hidden: '隐藏用例',
  edge: '边界用例',
}

export function OutputBlock({ label, value }: { label: string; value?: string }) {
  return (
    <div>
      <p className="text-sm text-muted">{label}</p>
      <pre className="mt-1 overflow-x-auto font-mono text-sm text-ink">{value || '（空）'}</pre>
    </div>
  )
}

export function SubmissionStatusCard({
  receipt,
  alreadySubmitted,
  pollError,
  onRetryPoll,
}: {
  receipt: SubmissionReceipt
  alreadySubmitted: boolean
  pollError?: string
  onRetryPoll?: () => void
}) {
  const pending = isSubmissionPending(receipt.state)
  const prefix = alreadySubmitted ? '已提交' : '上次提交'
  const verdict = receipt.verdict || (receipt.state === 'failed' ? 'SE' : '')
  const isFailure = !pending && (receipt.state === 'failed' || (Boolean(verdict) && verdict !== 'AC'))

  let heading = `${prefix}，判题中…`
  if (receipt.state === 'queued') {
    heading = `${prefix}，等待判题`
  } else if (!pending) {
    heading = verdict ? `${prefix} · ${submissionVerdictLabels[verdict] ?? verdict}` : `${prefix} · 判题完成`
  }

  const hasPassed = receipt.passedCases !== undefined && receipt.totalCases !== undefined
  const hasMetrics = !pending && (hasPassed || receipt.timeMs !== undefined || receipt.memoryKb !== undefined)

  return (
    <div
      role="status"
      aria-label="提交状态"
      className={isFailure
        ? 'space-y-3 rounded-xl border border-danger-line bg-danger-soft p-3'
        : 'space-y-3 rounded-xl border border-accent-line bg-accent-soft p-3'}
    >
      <div>
        <div className="flex flex-wrap items-center justify-between gap-2">
          <p className={isFailure ? 'font-medium text-danger' : 'font-medium text-accent'}>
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

      {receipt.failedCase && (
        <section className="space-y-2 border-t border-line pt-3">
          <div className="flex flex-wrap items-baseline justify-between gap-2">
            <h3 className="text-sm font-medium text-ink">
              首个失败用例 · {caseKindLabels[receipt.failedCase.kind] ?? receipt.failedCase.kind} {receipt.failedCase.ordinal}
            </h3>
            {receipt.failedCase.truncated && (
              <span className="text-xs text-muted">部分字段超过 4 KiB 已截断</span>
            )}
          </div>
          <OutputBlock label="输入" value={receipt.failedCase.input} />
          <OutputBlock label="期望输出" value={receipt.failedCase.expected} />
          <OutputBlock label="实际输出" value={receipt.failedCase.actual} />
          {receipt.failedCase.stderr && (
            <OutputBlock label="标准错误" value={receipt.failedCase.stderr} />
          )}
        </section>
      )}

      {pending && pollError && (
        <div className="flex flex-wrap items-center justify-between gap-2 border-t border-line pt-3">
          <p role="alert" className="text-sm text-danger">{pollError}</p>
          {onRetryPoll && (
            <Button type="button" variant="secondary" size="sm" onClick={onRetryPoll}>
              重新查询
            </Button>
          )}
        </div>
      )}
    </div>
  )
}
