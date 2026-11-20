import { Check, Play, Send, Terminal } from 'lucide-react'
import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Button } from '../../components/ui/button'
import { ApiError, NetworkError } from '../../lib/http'
import { authorizedRequest } from '../auth/session'
import { SourceEditor, type Language } from './source-editor'

type RunResult = {
  verdict: string
  stdout?: string
  stderr?: string
  expectedOutput?: string
  compileMs?: number
  cases?: { sampleNumber: number; verdict: string; stdout?: string; stderr?: string; expectedOutput?: string }[]
}

type SubmissionReceipt = { id: string; state: string }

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

export function CodeEditor({ slug, defaultSource, goSource, sampleCount = 0, signedIn, onLoginRequired }: {
  slug: string
  defaultSource?: string
  goSource?: string
  sampleCount?: number
  signedIn: boolean
  onLoginRequired: () => void
}) {
  const hasSamples = sampleCount > 0
  const [sampleNumber, setSampleNumber] = useState(hasSamples ? 1 : 0)
  const [language, setLanguage] = useState<Language>('python')
  const [goMode, setGoMode] = useState<'free' | 'all'>('all')
  const [python, setPython] = useState(defaultSource?.trim() ? defaultSource : 'print(123)')
  const [go, setGo] = useState(goSource?.trim() ? goSource : 'package main\n\nfunc main() {\n}\n')
  const source = language === 'go' ? go : python
  const [pending, setPending] = useState(false)
  const [result, setResult] = useState<RunResult>()
  const [error, setError] = useState('')
  const activeRun = useRef<AbortController | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [latestSubmissions, setLatestSubmissions] = useState<Partial<Record<Language, SubmissionReceipt & { source: string }>>>({})
  const [submissionError, setSubmissionError] = useState('')
  const activeSubmission = useRef(false)
  const receipt = latestSubmissions[language]
  const alreadySubmitted = receipt?.source === source
  const canSend = Boolean(source.trim())
  const canSubmit = canSend && !alreadySubmitted
  const runSample = hasSamples && sampleNumber > 0
  const runAllSamples = hasSamples && goMode === 'all'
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

  function requireSignIn() {
    if (signedIn) return true
    onLoginRequired()
    return false
  }

  async function run(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (activeRun.current || !canSend || !requireSignIn()) return
    const controller = new AbortController()
    activeRun.current = controller
    const body = language === 'go'
      ? runAllSamples
        ? { source, language, slug }
        : { source, language }
      : runSample
        ? { source, slug, sampleNumber }
        : { source }
    setPending(true)
    setResult(undefined)
    setError('')
    try {
      const response = await authorizedRequest<RunResult>('/v1/runs', {
        method: 'POST',
        body,
        signal: controller.signal,
      })
      if (!controller.signal.aborted) setResult(response)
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

  async function submit() {
    if (activeSubmission.current || !canSubmit || !requireSignIn()) return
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
        [language]: { id: response.id, state: response.state, source },
      }))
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
        <div className="flex flex-wrap items-center gap-x-5 gap-y-2 rounded-b-2xl bg-canvas px-4 py-2.5 sm:px-5">
          <label className="flex items-center gap-2 text-sm text-muted">
            语言
            <select
              value={language}
              disabled={pending || submitting}
              onChange={(event) => {
                setLanguage(event.target.value === 'go' ? 'go' : 'python')
                setResult(undefined)
                setError('')
                setSubmissionError('')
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
                {Array.from({ length: sampleCount }, (_, index) => (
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
          {!pending && !submitting && !error && !submissionError && !receipt && !result && (
            <p className="text-sm text-muted">试跑输出和提交状态会显示在这里。</p>
          )}
          {submitting && <p role="status" className="text-sm text-muted">正在提交…</p>}
          {submissionError && <p role="alert" className="text-sm text-danger">{submissionError}</p>}
          {receipt && (
            <div role="status" aria-label="提交状态" className="rounded-xl border border-accent-line bg-accent-soft p-3">
              <p className="font-medium text-accent">
                {alreadySubmitted ? '已提交' : '上次提交'}
                {receipt.state === 'queued' && '，等待判题'}
              </p>
              <p className="mt-1 flex flex-wrap items-baseline gap-x-2 text-sm text-muted">
                提交 ID <code className="font-mono wrap-anywhere text-ink">{receipt.id}</code>
              </p>
            </div>
          )}
          {pending && <p role="status" className="text-sm text-muted">正在试跑…</p>}
          {error && <p role="alert" className="text-sm text-danger">试跑失败 · {error}</p>}
          {result && (
            <div role="status" aria-label="试跑结果" className="space-y-3 rounded-xl border border-line bg-canvas p-3">
              <h3 className="text-sm text-muted">试跑结果</h3>
              <p className="font-medium text-ink">{verdictLabels[result.verdict] ?? result.verdict}</p>
              {result.compileMs !== undefined && <p className="text-sm text-muted">编译耗时 {result.compileMs} ms</p>}
              {result.cases?.length ? result.cases.map((item) => (
                <section key={item.sampleNumber} className="space-y-2 border-t border-line pt-3">
                  <h4 className="text-sm font-medium text-ink">
                    样例 {item.sampleNumber} · {verdictLabels[item.verdict] ?? item.verdict}
                  </h4>
                  <RunOutput label="实际输出" value={item.stdout} />
                  <RunOutput label="期望输出" value={item.expectedOutput} />
                  {item.stderr && <RunOutput label="标准错误" value={item.stderr} />}
                </section>
              )) : (
                <>
                  {result.verdict !== 'CE' && <RunOutput label="实际输出" value={result.stdout} />}
                  {language === 'python' && runSample && (
                    <RunOutput label="期望输出" value={result.expectedOutput} />
                  )}
                  {result.stderr && <RunOutput label={result.verdict === 'CE' ? '编译诊断' : '标准错误'} value={result.stderr} />}
                </>
              )}
            </div>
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
    if (cause.reason === 'ERROR_REASON_SUBMISSION_INVALID_SOURCE') {
      return '提交失败，源码须包含有效内容，且最多 64 KiB。'
    }
    if (cause.status >= 500) return '服务器暂时不可用，无法确认提交结果。'
  }
  return cause instanceof Error ? `提交失败 · ${cause.message}` : '提交失败，请重试。'
}

function RunOutput({ label, value }: { label: string; value?: string }) {
  return (
    <div>
      <p className="text-sm text-muted">{label}</p>
      <pre className="mt-1 overflow-x-auto font-mono text-sm text-ink">{value || '（空）'}</pre>
    </div>
  )
}
