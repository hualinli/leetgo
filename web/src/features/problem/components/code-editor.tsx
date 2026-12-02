import { Check, Play, Send, Terminal } from 'lucide-react'
import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Button } from '../../../components/ui/button'
import { ApiError } from '../../../lib/http'
import { authorizedRequest } from '../../auth/session'
import { isSubmissionPending, type SubmissionFailedCase, type SubmissionReceipt } from '../submission'
import { describeSubmissionError } from '../submission-errors'
import { RunOptions } from './run-options'
import { RunResultCard, type RunDisplay, type RunResult, type SampleItem } from './run-result'
import { SourceEditor, type Language } from './source-editor'
import { SubmissionStatusCard } from './submission-status'
import { useSubmissionTracker } from './use-submission-tracker'

export function CodeEditor({ slug, defaultSource, goSource, sampleCount = 0, samples, signedIn, onLoginRequired, onSubmissionCreated, onSubmissionJudged }: {
  slug: string
  defaultSource?: string
  goSource?: string
  sampleCount?: number
  samples?: SampleItem[]
  signedIn: boolean
  onLoginRequired: () => void
  onSubmissionCreated?: (receipt: SubmissionReceipt) => void
  onSubmissionJudged?: (receipt: SubmissionReceipt) => void
}) {
  const totalSamples = samples ? samples.length : sampleCount
  const hasSamples = totalSamples > 0
  const [sampleNumber, setSampleNumber] = useState(hasSamples ? 1 : 0)
  const [language, setLanguage] = useState<Language>('python')
  const [goMode, setGoMode] = useState<'free' | 'all'>('all')
  const [python, setPython] = useState(defaultSource?.trim() ? defaultSource : 'print(123)')
  const [go, setGo] = useState(goSource?.trim() ? goSource : 'package main\n\nfunc main() {\n}\n')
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
  const [statusErrorState, setStatusErrorState] = useState<{ id: string; message: string }>()
  const [streamGeneration, setStreamGeneration] = useState(0)
  const activeSubmission = useRef(false)
  const receipt = latestSubmissions[language]
  const alreadySubmitted = receipt?.source === source
  const pendingSubmissionId = receipt && isSubmissionPending(receipt.state) ? receipt.id : undefined
  const activeStatusError = statusErrorState && statusErrorState.id === receipt?.id ? statusErrorState.message : ''
  const canSend = Boolean(source.trim())
  const canSubmit = canSend && !alreadySubmitted
  const runSample = hasSamples && sampleNumber > 0
  const runAllSamples = hasSamples && goMode === 'all'
  const isFreeRun = !hasSamples || (language === 'go' ? goMode === 'free' : sampleNumber === 0)
  const runLabel = language === 'go'
    ? runAllSamples ? '试跑全部样例' : '试跑'
    : runSample ? '试跑样例' : '试跑'
  const SubmitIcon = alreadySubmitted ? Check : Send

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
        : stdin !== ''
          ? { source, language, stdin }
          : { source, language }
      : isPythonSample
        ? { source, slug, sampleNumber }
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
    try {
      const response = await authorizedRequest<SubmissionReceipt>('/v1/submissions', {
        method: 'POST',
        body: { slug, language, source },
      })
      if (!response?.id) {
        setSubmissionError('服务未返回提交编号，暂时无法确认提交结果。')
        return
      }
      setLatestSubmissions((previous) => ({
        ...previous,
        [language]: { ...response, source },
      }))
      setStatusErrorState(undefined)
      onSubmissionCreated?.(response)
      if (!isSubmissionPending(response.state) && response.state === 'judged') {
        onSubmissionJudged?.(response)
      }
    } catch (cause) {
      if (cause instanceof ApiError && cause.status === 401) onLoginRequired()
      else setSubmissionError(describeSubmissionError(cause))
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
              title={alreadySubmitted ? '已提交' : '提交（⌘/Ctrl+Shift+Enter）'}
              onClick={submit}
              loading={submitting}
              disabled={!canSubmit}
            >
              {!submitting && <SubmitIcon className="size-4" aria-hidden="true" />}
              {submitting ? '提交中…' : alreadySubmitted ? '已提交' : '提交'}
            </Button>
          </div>
        </header>
        <SourceEditor
          key={language}
          language={language}
          initialSource={source}
          readOnly={pending || submitting}
          onChange={(nextSource) => {
            (language === 'go' ? setGo : setPython)(nextSource)
            setSubmissionError('')
          }}
          onRunShortcut={() => { void executeRun() }}
          onSubmitShortcut={() => { void submit() }}
        />
        <RunOptions
          language={language}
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
              {!submitting && !submissionError && !receipt && (
                <p className="text-sm text-muted">试跑输出和提交状态会显示在这里。</p>
              )}
              {submitting && <p role="status" className="text-sm text-muted">正在提交…</p>}
              {submissionError && <p role="alert" className="text-sm text-danger">{submissionError}</p>}
              {receipt && (
                <SubmissionStatusCard
                  receipt={receipt}
                  alreadySubmitted={alreadySubmitted}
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
