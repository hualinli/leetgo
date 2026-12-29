import { ArrowLeft, Check, ChevronRight, Copy, RotateCcw } from 'lucide-react'
import { useEffect, useState } from 'react'
import { toast } from 'sonner'
import { Button } from '../../../components/ui/button'
import { cn, formatDateTime } from '../../../lib/utils'
import {
  isSubmissionPending,
  submissionLanguageLabels,
  submissionModeLabels,
  submissionVerdictLabels,
  verdictTone,
  type ProblemMode,
  type SubmissionFailedCase,
} from '../submission'
import { useProblemSubmissions, useSubmissionDetail } from '../submission-queries'
import type { EditorSlot } from './code-editor'
import type { Language } from './source-editor'
import { SubmissionDiagnostics } from './submission-status'

export function SubmissionHistoryPanel({
  slug,
  accountId,
  supportedModes,
  dirtySlots,
  onRestoreSubmission,
  onRerunFailedCase,
  onLoginRequired,
}: {
  slug: string
  accountId?: string
  supportedModes: readonly ProblemMode[]
  dirtySlots?: Partial<Record<EditorSlot, boolean>>
  onRestoreSubmission?: (mode: ProblemMode, language: Language, source: string) => void
  onRerunFailedCase?: (failedCase: SubmissionFailedCase) => void
  onLoginRequired: () => void
}) {
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const listQuery = useProblemSubmissions(slug, accountId, selectedId === null)

  if (!accountId) {
    return (
      <div className="flex flex-col items-start gap-3 px-5 py-8 sm:px-7">
        <p className="text-sm text-muted">登录后可查看你在这道题的历史提交与代码。</p>
        <Button type="button" variant="secondary" size="sm" onClick={onLoginRequired}>
          去登录
        </Button>
      </div>
    )
  }

  if (selectedId !== null) {
    return (
      <SubmissionDetailView
        submissionId={selectedId}
        accountId={accountId}
        supportedModes={supportedModes}
        dirtySlots={dirtySlots}
        onRestoreSubmission={onRestoreSubmission}
        onRerunFailedCase={onRerunFailedCase}
        onBack={() => setSelectedId(null)}
      />
    )
  }

  const items = listQuery.data?.pages.flatMap((page) => page.submissions ?? []) ?? []

  if (listQuery.isPending) {
    return <p role="status" className="px-5 py-10 text-center text-sm text-muted">正在加载提交记录…</p>
  }
  if (listQuery.isError && items.length === 0) {
    return (
      <div className="flex flex-col items-center gap-3 px-5 py-10 text-center">
        <p role="alert" className="text-sm text-danger">加载提交记录失败，请稍后重试。</p>
        <Button type="button" variant="secondary" size="sm" onClick={() => { void listQuery.refetch() }}>
          重新加载
        </Button>
      </div>
    )
  }
  if (items.length === 0) {
    return <p className="px-5 py-10 text-center text-sm text-muted">还没有这道题的提交记录。</p>
  }

  return (
    <div>
      <ul className="divide-y divide-line">
        {items.map((item) => {
          const badge = submissionBadgeMeta(item.state, item.verdict)
          const pending = isSubmissionPending(item.state)
          const langLabel = submissionLanguageLabels[item.language] ?? item.language
          return (
            <li key={item.id}>
              <button
                type="button"
                onClick={() => setSelectedId(item.id)}
                className="flex w-full items-center justify-between gap-3 px-5 py-3.5 text-left transition-colors hover:bg-elevated sm:px-7"
              >
                <div className="min-w-0 space-y-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className={cn('inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium', badge.className)}>
                      {badge.label}
                    </span>
                    <span className="rounded bg-elevated px-2 py-0.5 font-mono text-xs text-muted">
                      {langLabel}
                    </span>
                    {item.mode && (
                      <span className="rounded bg-elevated px-2 py-0.5 text-xs text-muted">
                        {submissionModeLabels[item.mode] ?? item.mode}
                      </span>
                    )}
                    {!pending && item.passedCases !== undefined && item.totalCases !== undefined && (
                      <span className="font-mono text-xs text-muted tabular-nums">
                        {item.passedCases}/{item.totalCases} 用例
                      </span>
                    )}
                    {!pending && item.timeMs !== undefined && (
                      <span className="font-mono text-xs text-muted tabular-nums">{item.timeMs} ms</span>
                    )}
                    {!pending && item.memoryKb !== undefined && (
                      <span className="font-mono text-xs text-muted tabular-nums">{item.memoryKb} KB</span>
                    )}
                  </div>
                  <p className="text-xs text-muted tabular-nums">
                    {formatDateTime(item.createdAt)}
                  </p>
                </div>
                <ChevronRight className="size-4 shrink-0 text-muted" aria-hidden="true" />
              </button>
            </li>
          )
        })}
      </ul>
      {(listQuery.hasNextPage || listQuery.isFetchNextPageError) && (
        <div className="flex flex-col items-center gap-2 border-t border-line bg-elevated px-5 py-3 sm:px-7">
          {listQuery.isFetchNextPageError && (
            <p role="alert" className="text-xs text-danger">加载更多记录失败，请重试。</p>
          )}
          {listQuery.hasNextPage && (
            <Button
              type="button"
              variant="secondary"
              size="sm"
              loading={listQuery.isFetchingNextPage}
              onClick={() => { void listQuery.fetchNextPage() }}
            >
              加载更多
            </Button>
          )}
        </div>
      )}
    </div>
  )
}

function SubmissionDetailView({
  submissionId,
  accountId,
  supportedModes,
  dirtySlots,
  onRestoreSubmission,
  onRerunFailedCase,
  onBack,
}: {
  submissionId: string
  accountId: string
  supportedModes: readonly ProblemMode[]
  dirtySlots?: Partial<Record<EditorSlot, boolean>>
  onRestoreSubmission?: (mode: ProblemMode, language: Language, source: string) => void
  onRerunFailedCase?: (failedCase: SubmissionFailedCase) => void
  onBack: () => void
}) {
  const detailQuery = useSubmissionDetail(submissionId, accountId)
  const [copied, setCopied] = useState(false)
  const [pendingRestore, setPendingRestore] = useState<{ mode: ProblemMode; language: Language; source: string } | null>(null)

  useEffect(() => {
    if (!copied) return
    const timer = window.setTimeout(() => setCopied(false), 1600)
    return () => window.clearTimeout(timer)
  }, [copied])

  async function copySource(source: string) {
    try {
      await navigator.clipboard.writeText(source)
      setCopied(true)
      toast.success('代码已复制')
    } catch {
      toast.error('复制失败，请手动选择代码')
    }
  }

  function applyRestore(mode: ProblemMode, language: Language, source: string) {
    onRestoreSubmission?.(mode, language, source)
    setPendingRestore(null)
    toast.success('已载入编辑器')
  }

  function requestRestore(mode: ProblemMode, language: Language, source: string) {
    const slot: EditorSlot = `${mode}:${language}`
    if (dirtySlots?.[slot]) {
      setPendingRestore({ mode, language, source })
      return
    }
    applyRestore(mode, language, source)
  }

  return (
    <div className="space-y-4 px-5 py-5 sm:px-7">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <Button type="button" variant="ghost" size="sm" onClick={onBack}>
          <ArrowLeft className="size-4" aria-hidden="true" />
          返回提交列表
        </Button>
        <code className="font-mono text-xs text-muted wrap-anywhere">{submissionId}</code>
      </div>

      {detailQuery.isPending && (
        <p role="status" className="py-8 text-center text-sm text-muted">正在加载提交详情…</p>
      )}

      {detailQuery.isError && (
        <div className="flex flex-col items-center gap-3 py-8 text-center">
          <p role="alert" className="text-sm text-danger">加载提交详情失败，请稍后重试。</p>
          <Button type="button" variant="secondary" size="sm" onClick={() => { void detailQuery.refetch() }}>
            重新加载
          </Button>
        </div>
      )}

      {detailQuery.data && (
        <div className="space-y-4">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex flex-wrap items-center gap-2">
              {(() => {
                const badge = submissionBadgeMeta(detailQuery.data.state, detailQuery.data.verdict)
                return (
                  <span className={cn('inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium', badge.className)}>
                    {badge.label}
                  </span>
                )
              })()}
              {detailQuery.data.verdict && !isSubmissionPending(detailQuery.data.state) && (
                <span className="rounded bg-elevated px-2 py-0.5 font-mono text-xs font-medium text-ink">
                  {detailQuery.data.verdict}
                </span>
              )}
              {detailQuery.data.language && (
                <span className="rounded bg-elevated px-2 py-0.5 font-mono text-xs text-muted">
                  {submissionLanguageLabels[detailQuery.data.language] ?? detailQuery.data.language}
                </span>
              )}
              {detailQuery.data.mode && (
                <span className="rounded bg-elevated px-2 py-0.5 text-xs text-muted">
                  {submissionModeLabels[detailQuery.data.mode] ?? detailQuery.data.mode}
                </span>
              )}
            </div>
            {detailQuery.data.createdAt && (
              <span className="text-xs text-muted tabular-nums">
                {formatDateTime(detailQuery.data.createdAt)}
              </span>
            )}
          </div>

          <SubmissionDiagnostics receipt={detailQuery.data} onRerunFailedCase={onRerunFailedCase} />

          <section aria-label="提交代码" className="space-y-2 border-t border-line pt-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <h2 className="text-sm font-medium text-ink">提交代码</h2>
              <div className="flex flex-wrap items-center gap-2">
                {onRestoreSubmission && supportedModes.includes(detailQuery.data.mode ?? 'stdin_stdout') && (detailQuery.data.language === 'python' || detailQuery.data.language === 'go') && detailQuery.data.source && (
                  <Button
                    type="button"
                    variant="secondary"
                    size="sm"
                    onClick={() => {
                      const lang = detailQuery.data?.language
                      const targetMode: ProblemMode = detailQuery.data?.mode === 'function' ? 'function' : 'stdin_stdout'
                      if (lang === 'python' || lang === 'go') {
                        requestRestore(targetMode, lang, detailQuery.data?.source ?? '')
                      }
                    }}
                  >
                    <RotateCcw className="size-3.5" aria-hidden="true" />
                    载入编辑器
                  </Button>
                )}
                <Button
                  type="button"
                  variant="secondary"
                  size="sm"
                  onClick={() => { void copySource(detailQuery.data?.source ?? '') }}
                >
                  {copied ? <Check className="size-3.5" aria-hidden="true" /> : <Copy className="size-3.5" aria-hidden="true" />}
                  {copied ? '已复制' : '复制代码'}
                </Button>
              </div>
            </div>
            {pendingRestore && (
              <div
                role="alertdialog"
                aria-label="确认覆盖当前代码"
                className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-warning-line bg-warning-soft px-3 py-2 text-xs text-warning"
              >
                <p>
                  当前 {submissionModeLabels[pendingRestore.mode]} · {submissionLanguageLabels[pendingRestore.language] ?? pendingRestore.language} 编辑器有未保存修改，载入后将覆盖现有内容。
                </p>
                <div className="flex items-center gap-2">
                  <Button
                    type="button"
                    variant="secondary"
                    size="sm"
                    onClick={() => setPendingRestore(null)}
                  >
                    取消
                  </Button>
                  <Button
                    type="button"
                    variant="primary"
                    size="sm"
                    onClick={() => applyRestore(pendingRestore.mode, pendingRestore.language, pendingRestore.source)}
                  >
                    确认覆盖
                  </Button>
                </div>
              </div>
            )}
            <pre className="max-h-96 overflow-auto rounded-xl border border-line bg-canvas p-3.5 font-mono text-xs leading-6 text-ink">
              <code>{detailQuery.data.source ?? ''}</code>
            </pre>
          </section>
        </div>
      )}
    </div>
  )
}

function submissionBadgeMeta(state: string, verdict?: string) {
  if (state === 'queued') {
    return { label: '等待判题', className: 'bg-elevated text-muted' }
  }
  if (state === 'compiling') {
    return { label: '编译中', className: 'bg-warning-soft text-warning' }
  }
  if (state === 'running') {
    return { label: '运行中', className: 'bg-warning-soft text-warning' }
  }
  const code = verdict || (state === 'failed' ? 'SE' : '')
  const label = code ? (submissionVerdictLabels[code] ?? code) : '判题完成'
  const tone = verdictTone(code)
  if (tone === 'accent') {
    return { label, className: 'border border-accent-line bg-accent-soft text-accent' }
  }
  if (tone === 'warning') {
    return { label, className: 'border border-warning-line bg-warning-soft text-warning' }
  }
  return { label, className: 'border border-danger-line bg-danger-soft text-danger' }
}
