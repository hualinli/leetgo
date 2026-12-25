import { Check, Play, RotateCcw, Send, Terminal } from 'lucide-react'
import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Button } from '../../../components/ui/button'
import { ApiError, NetworkError } from '../../../lib/http'
import { authorizedRequest } from '../../auth/session'
import { clearCodeDraft, loadCodeDraft, saveCodeDraft } from '../code-draft'
import { isSubmissionPending, type SubmissionFailedCase, type SubmissionReceipt } from '../submission'
import { describeSubmissionError } from '../submission-errors'
import { RunOptions } from './run-options'
import { RunResultCard, type RunDisplay, type RunResult, type SampleItem } from './run-result'
import { SourceEditor, type Language } from './source-editor'
import { SubmissionStatusCard } from './submission-status'
import { useSubmissionTracker } from './use-submission-tracker'

export type CodeRestoreRequest = {
  token: number
  language: Language
  source: string
}

type SubmitCooldown = {
  until: number
  kind: 'duplicate' | 'rate_limit'
  cause: ApiError
}

function generateRequestId(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID()
  }
  return `req-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 12)}`
}

type PendingRequest = {
  id: string
  accountId?: string
  slug: string
  source: string
}

export function CodeEditor({
  slug,
  mode,
  accountId,
  defaultSource,
  goSource,
  sampleCount = 0,
  samples,
  signedIn,
  restoreRequest,
  onDirtyLanguagesChange,
  onLoginRequired,
  onSubmissionCreated,
  onSubmissionJudged,
}: {
  slug: string
  mode?: string
  accountId?: string
  defaultSource?: string
  goSource?: string
  sampleCount?: number
  samples?: SampleItem[]
  signedIn: boolean
  restoreRequest?: CodeRestoreRequest | null
  onDirtyLanguagesChange?: (dirty: Record<Language, boolean>) => void
  onLoginRequired: () => void
  onSubmissionCreated?: (receipt: SubmissionReceipt) => void
  onSubmissionJudged?: (receipt: SubmissionReceipt) => void
}) {
  const isFunctionMode = mode === 'function'
  const defaultPython = defaultSource?.trim() ? defaultSource : 'print(123)'
  const defaultGo = goSource?.trim() ? goSource : 'package main\n\nfunc main() {\n}\n'
  const totalSamples = samples ? samples.length : sampleCount
  const hasSamples = totalSamples > 0
  const [sampleNumber, setSampleNumber] = useState(hasSamples ? 1 : 0)
  const [language, setLanguage] = useState<Language>('python')
  const [goMode, setGoMode] = useState<'free' | 'all'>('all')
  const [python, setPython] = useState(() => loadCodeDraft(accountId, slug, 'python') ?? defaultPython)
  const [go, setGo] = useState(() => loadCodeDraft(accountId, slug, 'go') ?? defaultGo)
  const [cleanSources, setCleanSources] = useState<Record<Language, string>>(() => ({
    python: defaultPython,
    go: defaultGo,
  }))
  const [sourceRevision, setSourceRevision] = useState(0)
  const source = language === 'go' ? go : python
  const [activePanel, setActivePanel] = useState<'run' | 'submit'>('run')
  const [customInput, setCustomInput] = useState('')
  const [customInputMeta, setCustomInputMeta] = useState<{ expected?: string; truncated?: boolean }>()
  const [pending, setPending] = useState(false)
  const [result, setResult] = useState<RunDisplay>()
  const [error, setError] = useState('')
  const activeRun = useRef<AbortController | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [latestSubmissions, setLatestSubmissions] = useState<Partial<Record<Language, SubmissionReceipt & { source: string }>>>({})
  const [submissionError, setSubmissionError] = useState('')
  const [cooldowns, setCooldowns] = useState<Partial<Record<Language, SubmitCooldown>>>({})
  const [nowMs, setNowMs] = useState(() => Date.now())
  const [statusErrorState, setStatusErrorState] = useState<{ id: string; message: string }>()
  const [streamGeneration, setStreamGeneration] = useState(0)
  const [syncedAccountId, setSyncedAccountId] = useState(accountId)
  const [appliedRestoreToken, setAppliedRestoreToken] = useState<number | null>(null)
  const activeSubmission = useRef(false)
  const pendingRequests = useRef<Partial<Record<Language, PendingRequest>>>({})
  const pythonDirty = python !== cleanSources.python
  const goDirty = go !== cleanSources.go
  const receipt = latestSubmissions[language]
  const isSystemError = Boolean(receipt && (receipt.state === 'failed' || receipt.verdict === 'SE'))
  const alreadySubmitted = receipt?.source === source && !isSystemError
  const canRetrySystemError = isSystemError && receipt?.source === source
  const activeCooldown = cooldowns[language]
  const cooldownSeconds = activeCooldown ? Math.max(0, Math.ceil((activeCooldown.until - nowMs) / 1000)) : 0
  const displayedSubmissionError = cooldownSeconds > 0 && activeCooldown
    ? describeSubmissionError(activeCooldown.cause, cooldownSeconds)
    : submissionError
  const pendingSubmissionId = receipt && isSubmissionPending(receipt.state) ? receipt.id : undefined
  const activeStatusError = statusErrorState && statusErrorState.id === receipt?.id ? statusErrorState.message : ''
  const canSend = Boolean(source.trim())
  const canSubmit = canSend && !alreadySubmitted && cooldownSeconds === 0
  const runSample = hasSamples && sampleNumber > 0
  const runAllSamples = hasSamples && goMode === 'all'
  const isFreeRun = !hasSamples || (language === 'go' ? goMode === 'free' : sampleNumber === 0)
  const runLabel = language === 'go'
    ? runAllSamples ? '试跑全部样例' : '试跑'
    : runSample ? '试跑样例' : '试跑'
  const SubmitIcon = alreadySubmitted ? Check : canRetrySystemError ? RotateCcw : Send
  const submitLabel = submitting
    ? '提交中…'
    : cooldownSeconds > 0
      ? `${cooldownSeconds}s 后重试`
      : alreadySubmitted
        ? '已提交'
        : canRetrySystemError
          ? '重新提交'
          : '提交'

  // 访客原地登录时，对未编辑的语言自动恢复该账号已有草稿；副作用迁移放在 effect 中。
  if (syncedAccountId !== accountId) {
    setSyncedAccountId(accountId)
    if (syncedAccountId === undefined && accountId !== undefined) {
      let refreshed = false
      const guestPython = loadCodeDraft(undefined, slug, 'python')
      if (python === defaultPython && guestPython === undefined) {
        const savedPython = loadCodeDraft(accountId, slug, 'python')
        if (savedPython !== undefined) {
          setPython(savedPython)
          refreshed = true
        }
      }
      const guestGo = loadCodeDraft(undefined, slug, 'go')
      if (go === defaultGo && guestGo === undefined) {
        const savedGo = loadCodeDraft(accountId, slug, 'go')
        if (savedGo !== undefined) {
          setGo(savedGo)
          refreshed = true
        }
      }
      if (refreshed) setSourceRevision((n) => n + 1)
    }
  }

  if (restoreRequest && restoreRequest.token !== appliedRestoreToken) {
    setAppliedRestoreToken(restoreRequest.token)
    const { language: nextLang, source: nextSource } = restoreRequest
    setLanguage(nextLang)
    if (nextLang === 'go') setGo(nextSource)
    else setPython(nextSource)
    setCleanSources((prev) => ({ ...prev, [nextLang]: nextSource }))
    setSourceRevision((n) => n + 1)
    setResult(undefined)
    setError('')
    setSubmissionError('')
    setCooldowns((prev) => {
      if (prev[nextLang]?.kind !== 'duplicate') return prev
      const next = { ...prev }
      delete next[nextLang]
      return next
    })
  }

  useEffect(() => {
    onDirtyLanguagesChange?.({ python: pythonDirty, go: goDirty })
  }, [goDirty, onDirtyLanguagesChange, pythonDirty])

  useEffect(() => {
    if (!accountId) return
    const guestPython = loadCodeDraft(undefined, slug, 'python')
    if (guestPython !== undefined) {
      saveCodeDraft(accountId, slug, 'python', guestPython, defaultPython)
      clearCodeDraft(undefined, slug, 'python')
    }
    const guestGo = loadCodeDraft(undefined, slug, 'go')
    if (guestGo !== undefined) {
      saveCodeDraft(accountId, slug, 'go', guestGo, defaultGo)
      clearCodeDraft(undefined, slug, 'go')
    }
  }, [accountId, defaultGo, defaultPython, slug])

  useEffect(() => {
    if (!restoreRequest) return
    const defaultForLang = restoreRequest.language === 'go' ? defaultGo : defaultPython
    saveCodeDraft(accountId, slug, restoreRequest.language, restoreRequest.source, defaultForLang)
  }, [accountId, defaultGo, defaultPython, restoreRequest, slug])

  const hasActiveCooldown = Object.values(cooldowns).some((entry) => entry && entry.until > nowMs)
  useEffect(() => {
    if (!hasActiveCooldown) return
    const timer = window.setInterval(() => {
      const now = Date.now()
      setNowMs(now)
      setCooldowns((prev) => {
        let changed = false
        const next: Partial<Record<Language, SubmitCooldown>> = {}
        for (const key of Object.keys(prev) as Language[]) {
          const entry = prev[key]
          if (entry && entry.until > now) next[key] = entry
          else if (entry) changed = true
        }
        return changed ? next : prev
      })
    }, 1000)
    return () => window.clearInterval(timer)
  }, [hasActiveCooldown])

  useEffect(() => {
    const abortRun = () => activeRun.current?.abort()
    window.addEventListener('pagehide', abortRun)
    return () => {
      window.removeEventListener('pagehide', abortRun)
      const controller = activeRun.current
      activeRun.current = null
      controller?.abort()
    }
  }, [])

  useSubmissionTracker({
    pendingSubmissionId,
    signedIn,
    streamGeneration,
    onResult: (id, next) => {
      setStatusErrorState((previous) => (previous?.id === id ? undefined : previous))
      setLatestSubmissions((previous) => {
        const updated = { ...previous }
        for (const key of Object.keys(updated) as Language[]) {
          const entry = updated[key]
          if (entry?.id === id) updated[key] = { ...next, source: entry.source }
        }
        return updated
      })
      if (next.state === 'judged') onSubmissionJudged?.(next)
    },
    onStatusError: (id, message) => setStatusErrorState({ id, message }),
    onLoginRequired,
  })

  function requireSignIn() {
    if (signedIn) return true
    onLoginRequired()
    return false
  }

  async function executeRun(overrides?: { free?: boolean; stdin?: string; expected?: string }) {
    if (activeRun.current || !canSend || !requireSignIn()) return
    const controller = new AbortController()
    activeRun.current = controller
    const free = overrides?.free ?? false
    const stdin = overrides?.stdin ?? customInput
    const isPythonSample = !free && language === 'python' && runSample
    const isGoSamples = !free && language === 'go' && runAllSamples
    const freeRun = free || (language === 'go' ? !isGoSamples : !isPythonSample)
    const targetSample = isPythonSample ? sampleNumber : undefined
    const targetInput = targetSample ? samples?.[targetSample - 1]?.input : undefined
    const customExpected = overrides ? overrides.expected : customInputMeta?.expected
    const body = language === 'go'
      ? isGoSamples
        ? { source, language, slug }
        : isFunctionMode
          ? { source, language, slug, customInput: true, ...(stdin !== '' ? { stdin } : {}) }
          : stdin !== ''
            ? { source, language, stdin }
            : { source, language }
      : isPythonSample
        ? { source, slug, sampleNumber }
        : isFunctionMode
          ? { source, language, slug, customInput: true, ...(stdin !== '' ? { stdin } : {}) }
          : stdin !== ''
            ? { source, stdin }
            : { source }
    setActivePanel('run')
    setPending(true)
    setResult(undefined)
    setError('')
    try {
      const response = await authorizedRequest<RunResult>('/v1/runs', {
        method: 'POST',
        body,
        signal: controller.signal,
      })
      if (!controller.signal.aborted) {
        setResult({
          ...response,
          ranSampleNumber: targetSample,
          sampleInput: targetInput,
          ...(freeRun && (stdin !== '' || customExpected !== undefined) ? { customInput: stdin } : {}),
          ...(freeRun && customExpected !== undefined ? { customExpected } : {}),
        })
      }
    } catch (cause) {
      if (!controller.signal.aborted) {
        if (cause instanceof ApiError && cause.status === 401) onLoginRequired()
        else setError(cause instanceof Error ? cause.message : '请重试。')
      }
    } finally {
      if (activeRun.current === controller) {
        activeRun.current = null
        setPending(false)
      }
    }
  }

  function run(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    void executeRun()
  }

  function rerunFailedCase(failedCase: SubmissionFailedCase) {
    if (activeRun.current || activeSubmission.current || !canSend || !requireSignIn()) return
    if (language === 'go') setGoMode('free')
    else setSampleNumber(0)
    const input = failedCase.input ?? ''
    const expected = failedCase.truncated ? undefined : (failedCase.expected ?? '')
    setCustomInput(input)
    setCustomInputMeta({ expected, truncated: failedCase.truncated })
    void executeRun({ free: true, stdin: input, expected })
  }

  async function submit() {
    if (activeSubmission.current || !canSubmit || !requireSignIn()) return
    const running = activeRun.current
    activeRun.current = null
    running?.abort()
    setPending(false)
    setResult(undefined)
    setError('')
    setActivePanel('submit')
    activeSubmission.current = true
    setSubmitting(true)
    setSubmissionError('')
    const pendingReq = pendingRequests.current[language]
    const requestId = pendingReq
      && pendingReq.accountId === accountId
      && pendingReq.slug === slug
      && pendingReq.source === source
      ? pendingReq.id
      : generateRequestId()
    pendingRequests.current[language] = { id: requestId, accountId, slug, source }
    try {
      const response = await authorizedRequest<SubmissionReceipt>('/v1/submissions', {
        method: 'POST',
        body: { slug, language, source, requestId },
      })
      if (!response?.id) {
        setSubmissionError('服务未返回提交编号，暂时无法确认提交结果。')
        return
      }
      delete pendingRequests.current[language]
      setLatestSubmissions((previous) => ({
        ...previous,
        [language]: { ...response, source },
      }))
      setCleanSources((prev) => ({ ...prev, [language]: source }))
      setCooldowns((prev) => {
        if (prev[language]?.kind !== 'duplicate') return prev
        const next = { ...prev }
        delete next[language]
        return next
      })
      setStatusErrorState(undefined)
      onSubmissionCreated?.(response)
      if (!isSubmissionPending(response.state) && response.state === 'judged') {
        onSubmissionJudged?.(response)
      }
    } catch (cause) {
      const retryable = cause instanceof NetworkError || (cause instanceof ApiError && cause.status >= 500)
      if (!retryable) {
        delete pendingRequests.current[language]
      }
      if (cause instanceof ApiError && cause.status === 401) {
        onLoginRequired()
      } else if (cause instanceof ApiError && cause.status === 429 && cause.retryAfterSeconds && cause.retryAfterSeconds > 0) {
        const now = Date.now()
        const kind = cause.reason === 'ERROR_REASON_SUBMISSION_DUPLICATE' ? 'duplicate' : 'rate_limit'
        setNowMs(now)
        setCooldowns((prev) => ({
          ...prev,
          [language]: { until: now + cause.retryAfterSeconds! * 1000, kind, cause },
        }))
        setSubmissionError('')
      } else {
        setSubmissionError(describeSubmissionError(cause))
      }
    } finally {
      activeSubmission.current = false
      setSubmitting(false)
    }
  }

  return (
    <div className="flex min-h-0 min-w-0 flex-col gap-4 lg:h-full">
      <form onSubmit={run} aria-labelledby="code-editor-title" className="min-w-0 shrink-0 rounded-2xl border border-line bg-panel">
        <header className="flex flex-wrap items-center justify-between gap-3 rounded-t-2xl bg-elevated px-4 py-2.5 sm:px-5">
          <h2 id="code-editor-title" className="text-base font-semibold text-ink">代码编辑器</h2>
          <div role="group" aria-label="代码操作" className="ml-auto inline-flex shrink-0 items-center gap-2">
            <Button
              type="submit"
              variant="secondary"
              size="icon"
              className="text-accent"
              aria-label={runLabel}
              title={`${runLabel}（⌘/Ctrl+Enter）`}
              loading={pending}
              disabled={!canSend}
            >
              {!pending && <Play className="size-4 fill-current" strokeWidth={1.5} aria-hidden="true" />}
            </Button>
            <Button
              type="button"
              variant={alreadySubmitted ? 'secondary' : 'primary'}
              size="sm"
              title={alreadySubmitted ? '已提交' : cooldownSeconds > 0 ? `${cooldownSeconds} 秒后可重试` : `${submitLabel}（⌘/Ctrl+Shift+Enter）`}
              onClick={submit}
              loading={submitting}
              disabled={!canSubmit}
            >
              {!submitting && <SubmitIcon className="size-4" aria-hidden="true" />}
              {submitLabel}
            </Button>
          </div>
        </header>
        <SourceEditor
          key={`${language}:${sourceRevision}`}
          language={language}
          initialSource={source}
          readOnly={pending || submitting}
          onChange={(nextSource) => {
            const defaultForLang = language === 'go' ? defaultGo : defaultPython
            ;(language === 'go' ? setGo : setPython)(nextSource)
            saveCodeDraft(accountId, slug, language, nextSource, defaultForLang)
            setSubmissionError('')
            setCooldowns((prev) => {
              if (prev[language]?.kind !== 'duplicate') return prev
              const next = { ...prev }
              delete next[language]
              return next
            })
          }}
          onRunShortcut={() => { void executeRun() }}
          onSubmitShortcut={() => { void submit() }}
        />
        <RunOptions
          language={language}
          isFunctionMode={isFunctionMode}
          sampleNumber={sampleNumber}
          goMode={goMode}
          hasSamples={hasSamples}
          totalSamples={totalSamples}
          isFreeRun={isFreeRun}
          customInput={customInput}
          customInputTruncated={customInputMeta?.truncated}
          pending={pending}
          submitting={submitting}
          onLanguageChange={(nextLanguage) => {
            setLanguage(nextLanguage)
            setResult(undefined)
            setError('')
            setSubmissionError('')
            setActivePanel(latestSubmissions[nextLanguage] ? 'submit' : 'run')
          }}
          onSampleNumberChange={(next) => {
            setSampleNumber(next)
            setResult(undefined)
            setError('')
          }}
          onGoModeChange={(next) => {
            setGoMode(next)
            setResult(undefined)
            setError('')
          }}
          onCustomInputChange={(next) => {
            setCustomInput(next)
            setCustomInputMeta(undefined)
          }}
        />
      </form>
      <section
        aria-labelledby="code-output-title"
        tabIndex={0}
        className="min-h-0 min-w-0 flex-1 rounded-2xl border border-line bg-panel lg:overflow-y-auto"
      >
        <h2 id="code-output-title" className="flex items-center gap-2 rounded-t-2xl border-b border-line bg-elevated px-4 py-3 text-base font-semibold text-ink sm:px-5 lg:sticky lg:top-0 lg:z-10">
          <Terminal className="size-4 text-muted" aria-hidden="true" />
          运行与提交
        </h2>
        <div className="space-y-3 px-4 py-4 sm:px-5">
          {activePanel === 'submit' ? (
            <>
              {!submitting && !displayedSubmissionError && !receipt && (
                <p className="text-sm text-muted">试跑输出和提交状态会显示在这里。</p>
              )}
              {submitting && <p role="status" className="text-sm text-muted">正在提交…</p>}
              {displayedSubmissionError && <p role="alert" className="text-sm text-danger">{displayedSubmissionError}</p>}
              {receipt && (
                <SubmissionStatusCard
                  receipt={receipt}
                  alreadySubmitted={receipt.source === source}
                  statusError={activeStatusError}
                  onRetryStatus={() => {
                    setStatusErrorState(undefined)
                    setStreamGeneration((n) => n + 1)
                  }}
                  onRerunFailedCase={rerunFailedCase}
                />
              )}
            </>
          ) : (
            <>
              {!pending && !error && !result && (
                <p className="text-sm text-muted">试跑输出和提交状态会显示在这里。</p>
              )}
              {pending && <p role="status" className="text-sm text-muted">正在试跑…</p>}
              {error && <p role="alert" className="text-sm text-danger">试跑失败 · {error}</p>}
              {result && <RunResultCard result={result} samples={samples} />}
            </>
          )}
        </div>
      </section>
    </div>
  )
}
