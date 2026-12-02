import { Check, Play, Send, Terminal } from 'lucide-react'
import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Button } from '../../../components/ui/button'
import { ApiError, NetworkError } from '../../../lib/http'
import { authorizedRequest } from '../../auth/session'
import { isSubmissionPending, type SubmissionFailedCase, type SubmissionReceipt } from '../submission'
import { readSubmissionTerminal } from '../submission-events'
import { SourceEditor, type Language } from './source-editor'
import { OutputBlock, SubmissionStatusCard } from './submission-status'

type RunResult = {
  verdict: string
  stdout?: string
  stderr?: string
  expectedOutput?: string
  compileMs?: number
  cases?: { sampleNumber: number; verdict: string; stdout?: string; stderr?: string; expectedOutput?: string }[]
}

type RunDisplay = RunResult & {
  ranSampleNumber?: number
  sampleInput?: string
  customInput?: string
  customExpected?: string
}

type SampleItem = {
  input?: string
  expectedOutput?: string
}

const reconnectDelaysMs = [1000, 2000, 4000, 8000]
const maxConsecutiveStatusErrors = 5

const verdictLabels: Record<string, string> = {
  OK: '运行成功',
  AC: '样例通过',
  WA: '输出不匹配',
  CE: '编译失败',
  TLE: '运行超时',
  MLE: '超出内存限制',
  OLE: '超出输出限制',
  RE: '运行错误',
}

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
  const onLoginRequiredRef = useRef(onLoginRequired)
  useEffect(() => {
    onLoginRequiredRef.current = onLoginRequired
  }, [onLoginRequired])
  const onSubmissionCreatedRef = useRef(onSubmissionCreated)
  useEffect(() => {
    onSubmissionCreatedRef.current = onSubmissionCreated
  }, [onSubmissionCreated])
  const onSubmissionJudgedRef = useRef(onSubmissionJudged)
  useEffect(() => {
    onSubmissionJudgedRef.current = onSubmissionJudged
  }, [onSubmissionJudged])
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

  useEffect(() => {
    if (!pendingSubmissionId || !signedIn) return
    const id = pendingSubmissionId
    const controller = new AbortController()
    const { signal } = controller
    let timer: ReturnType<typeof setTimeout> | undefined
    let reconnects = 0
    let consecutiveErrors = 0

    function stop() {
      controller.abort()
      clearTimeout(timer)
    }

    function publishResult(next: SubmissionReceipt) {
      if (signal.aborted) return
      setStatusErrorState((previous) => (previous?.id === id ? undefined : previous))
      setLatestSubmissions((previous) => {
        const updated = { ...previous }
        for (const key of Object.keys(updated) as Language[]) {
          const entry = updated[key]
          if (entry?.id === id) updated[key] = { ...next, source: entry.source }
        }
        return updated
      })
      if (next.state === 'judged') onSubmissionJudgedRef.current?.(next)
    }

    function handleAccessError(cause: unknown) {
      if (!(cause instanceof ApiError)) return false
      if (cause.status === 401) {
        onLoginRequiredRef.current()
        return true
      }
      if (cause.status === 404 || cause.status === 403) {
        setStatusErrorState({ id, message: '未找到该提交记录。' })
        return true
      }
      return false
    }

    async function connect() {
      if (signal.aborted) return
      try {
        const terminal = await readSubmissionTerminal(id, signal)
        if (terminal) {
          publishResult(terminal)
          return
        }
      } catch (cause) {
        if (signal.aborted || handleAccessError(cause)) return
      }
      if (signal.aborted) return

      // 断线或推送丢失时，以详情接口返回的状态为准。
      try {
        const snapshot = await authorizedRequest<SubmissionReceipt>(`/v1/submissions/${encodeURIComponent(id)}`, { signal })
        if (signal.aborted) return
        if (snapshot?.id !== id) throw new Error('提交详情不匹配')
        publishResult(snapshot)
        if (!isSubmissionPending(snapshot.state)) return
        consecutiveErrors = 0
      } catch (cause) {
        if (signal.aborted || handleAccessError(cause)) return
        consecutiveErrors += 1
        if (consecutiveErrors >= maxConsecutiveStatusErrors) {
          setStatusErrorState({ id, message: '暂无法刷新判题状态，请稍后重试。' })
          return
        }
      }
      const delay = reconnectDelaysMs[Math.min(reconnects, reconnectDelaysMs.length - 1)]
      reconnects += 1
      timer = setTimeout(() => { void connect() }, delay)
    }

    window.addEventListener('pagehide', stop)
    void connect()
    return () => {
      window.removeEventListener('pagehide', stop)
      stop()
    }
  }, [pendingSubmissionId, signedIn, streamGeneration])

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
      onSubmissionCreatedRef.current?.(response)
      if (!isSubmissionPending(response.state) && response.state === 'judged') {
        onSubmissionJudgedRef.current?.(response)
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
              title={runLabel}
              loading={pending}
              disabled={!canSend}
            >
              {!pending && <Play className="size-4 fill-current" strokeWidth={1.5} aria-hidden="true" />}
            </Button>
            <Button
              type="button"
              variant={alreadySubmitted ? 'secondary' : 'primary'}
              size="sm"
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
        />
        <div className={`flex flex-wrap items-center gap-x-5 gap-y-2 bg-canvas px-4 py-2.5 sm:px-5 ${isFreeRun ? '' : 'rounded-b-2xl'}`}>
          <label className="flex items-center gap-2 text-sm text-muted">
            语言
            <select
              value={language}
              disabled={pending || submitting}
              onChange={(event) => {
                const nextLanguage = event.target.value === 'go' ? 'go' : 'python'
                setLanguage(nextLanguage)
                setResult(undefined)
                setError('')
                setSubmissionError('')
                setActivePanel(latestSubmissions[nextLanguage] ? 'submit' : 'run')
              }}
              className="rounded-lg border border-line-strong bg-panel px-2.5 py-1.5 text-ink"
            >
              <option value="python">Python</option>
              <option value="go">Go</option>
            </select>
          </label>
          {hasSamples && language === 'python' && (
            <label className="flex items-center gap-2 text-sm text-muted">
              试跑方式
              <select
                value={sampleNumber}
                disabled={pending}
                onChange={(event) => {
                  setSampleNumber(Number(event.target.value))
                  setResult(undefined)
                  setError('')
                }}
                className="rounded-lg border border-line-strong bg-panel px-2.5 py-1.5 text-ink"
              >
                <option value={0}>自由运行</option>
                {Array.from({ length: totalSamples }, (_, index) => (
                  <option key={index + 1} value={index + 1}>样例 {index + 1}</option>
                ))}
              </select>
            </label>
          )}
          {hasSamples && language === 'go' && (
            <label className="flex items-center gap-2 text-sm text-muted">
              试跑方式
              <select
                value={goMode}
                disabled={pending}
                onChange={(event) => {
                  setGoMode(event.target.value === 'all' ? 'all' : 'free')
                  setResult(undefined)
                  setError('')
                }}
                className="rounded-lg border border-line-strong bg-panel px-2.5 py-1.5 text-ink"
              >
                <option value="free">自由运行</option>
                <option value="all">全部样例</option>
              </select>
            </label>
          )}
        </div>
        {isFreeRun && (
          <div className="rounded-b-2xl border-t border-line bg-canvas px-4 py-2.5 sm:px-5">
            <label htmlFor="custom-stdin" className="block text-sm text-muted">
              自定义输入
            </label>
            <textarea
              id="custom-stdin"
              rows={3}
              value={customInput}
              disabled={pending || submitting}
              onChange={(event) => {
                setCustomInput(event.target.value)
                setCustomInputMeta(undefined)
              }}
              placeholder="留空则传入空标准输入"
              spellCheck={false}
              className="mt-1.5 w-full rounded-lg border border-line-strong bg-panel px-3 py-2 font-mono text-sm text-ink placeholder:text-muted focus:border-accent focus:outline-none disabled:opacity-50"
            />
            {customInputMeta?.truncated && (
              <p className="mt-1 text-xs text-muted">该失败输入超过 4 KiB 已截断，重跑结果仅供参考。</p>
            )}
          </div>
        )}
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
              {result && (
                <div role="status" aria-label="试跑结果" className="space-y-3 rounded-xl border border-line bg-canvas p-3">
                  <h3 className="text-sm text-muted">
                    {result.ranSampleNumber !== undefined ? `试跑结果 · 样例 ${result.ranSampleNumber}` : '试跑结果'}
                  </h3>
                  <p className="font-medium text-ink">{verdictLabels[result.verdict] ?? result.verdict}</p>
                  {result.compileMs !== undefined && <p className="text-sm text-muted">编译耗时 {result.compileMs} ms</p>}
                  {result.cases?.length ? result.cases.map((item) => {
                    const sample = samples?.[item.sampleNumber - 1]
                    return (
                      <section key={item.sampleNumber} className="space-y-2 border-t border-line pt-3">
                        <h4 className="text-sm font-medium text-ink">
                          样例 {item.sampleNumber} · {verdictLabels[item.verdict] ?? item.verdict}
                        </h4>
                        {sample && <OutputBlock label="输入" value={sample.input} />}
                        <OutputBlock label="期望输出" value={item.expectedOutput} />
                        <OutputBlock label="实际输出" value={item.stdout} />
                        {item.stderr && <OutputBlock label="标准错误" value={item.stderr} />}
                      </section>
                    )
                  }) : (
                    <>
                      {result.ranSampleNumber !== undefined ? (
                        <>
                          {samples?.[result.ranSampleNumber - 1] && (
                            <OutputBlock label="输入" value={result.sampleInput} />
                          )}
                          <OutputBlock label="期望输出" value={result.expectedOutput} />
                        </>
                      ) : (
                        <>
                          {result.customInput !== undefined && (
                            <OutputBlock label="输入" value={result.customInput} />
                          )}
                          {result.customExpected !== undefined && (
                            <OutputBlock label="参考期望输出" value={result.customExpected} />
                          )}
                        </>
                      )}
                      {result.verdict !== 'CE' && <OutputBlock label="实际输出" value={result.stdout} />}
                      {result.stderr && <OutputBlock label={result.verdict === 'CE' ? '编译诊断' : '标准错误'} value={result.stderr} />}
                    </>
                  )}
                </div>
              )}
            </>
          )}
        </div>
      </section>
    </div>
  )
}

function describeSubmissionError(cause: unknown) {
  if (cause instanceof NetworkError) return '连接中断，暂时无法确认提交结果。'
  if (cause instanceof ApiError) {
    if (cause.status === 404) return '提交失败，题目已下架或不存在。'
    if (cause.reason === 'ERROR_REASON_SUBMISSION_DUPLICATE') {
      return '相同代码刚刚已提交，请稍后再试。'
    }
    if (cause.reason === 'ERROR_REASON_SUBMISSION_RATE_LIMITED' || cause.status === 429) {
      return '提交过于频繁，请稍后再试。'
    }
    if (cause.reason === 'ERROR_REASON_SUBMISSION_INVALID_SOURCE') {
      return '提交失败，源码须包含有效内容，且最多 64 KiB。'
    }
    if (cause.status >= 500) return '服务器暂时不可用，无法确认提交结果。'
  }
  return cause instanceof Error ? `提交失败 · ${cause.message}` : '提交失败，请重试。'
}
