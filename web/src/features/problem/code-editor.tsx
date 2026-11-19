import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Button } from '../../components/ui/button'
import { ApiError, NetworkError } from '../../lib/http'
import { authorizedRequest } from '../auth/session'

type RunResult = {
  verdict: string
  stdout?: string
  stderr?: string
  expectedOutput?: string
  compileMs?: number
  cases?: { sampleNumber: number; verdict: string; stdout?: string; stderr?: string; expectedOutput?: string }[]
}

type SubmissionReceipt = { id: string; state: string }
type Language = 'python' | 'go'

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

export function CodeEditor({ slug, defaultSource, goSource, sampleCount = 0 }: {
  slug: string
  defaultSource?: string
  goSource?: string
  sampleCount?: number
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

  async function run(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (activeRun.current || !canSend) return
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
        setError(cause instanceof Error ? cause.message : '请重试。')
      }
    } finally {
      if (activeRun.current === controller) {
        activeRun.current = null
        setPending(false)
      }
    }
  }

  async function submit() {
    if (activeSubmission.current || !canSubmit) return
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
      setSubmissionError(describeSubmissionError(cause))
    } finally {
      activeSubmission.current = false
      setSubmitting(false)
    }
  }

  return (
    <section className="mt-10 border-t border-line pt-7">
      <h2 className="text-xl font-semibold text-ink">代码编辑器</h2>
      <form onSubmit={run} className="mt-4 space-y-4">
        <label className="block text-sm text-muted">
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
            className="ml-2 rounded-lg border border-line bg-panel p-2 text-ink"
          >
            <option value="python">Python</option>
            <option value="go">Go</option>
          </select>
        </label>
        <label className="block text-sm text-muted">
          {language === 'go' ? 'Go 源码' : 'Python 源码'}
          <textarea
            className="mt-2 block w-full rounded-xl border border-line bg-panel p-4 font-mono text-sm text-ink"
            rows={12}
            value={source}
            onChange={(event) => {
              (language === 'go' ? setGo : setPython)(event.target.value)
              setSubmissionError('')
            }}
            spellCheck={false}
            disabled={pending || submitting}
          />
        </label>
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-3">
            {hasSamples && language === 'python' && (
              <label className="block text-sm text-muted">
                试跑方式
                <select
                  value={sampleNumber}
                  disabled={pending}
                  onChange={(event) => {
                    setSampleNumber(Number(event.target.value))
                    setResult(undefined)
                    setError('')
                  }}
                  className="ml-2 rounded-lg border border-line bg-panel p-2 text-ink"
                >
                  <option value={0}>自由运行</option>
                  {Array.from({ length: sampleCount }, (_, index) => (
                    <option key={index + 1} value={index + 1}>样例 {index + 1}</option>
                  ))}
                </select>
              </label>
            )}
            {hasSamples && language === 'go' && (
              <label className="block text-sm text-muted">
                试跑方式
                <select
                  value={goMode}
                  disabled={pending}
                  onChange={(event) => {
                    setGoMode(event.target.value === 'all' ? 'all' : 'free')
                    setResult(undefined)
                    setError('')
                  }}
                  className="ml-2 rounded-lg border border-line bg-panel p-2 text-ink"
                >
                  <option value="free">自由运行</option>
                  <option value="all">全部样例</option>
                </select>
              </label>
            )}
            <Button type="submit" variant="secondary" loading={pending} disabled={!canSend}>
              {language === 'go'
                ? runAllSamples ? '试跑全部样例' : '试跑'
                : runSample ? '试跑样例' : '试跑'}
            </Button>
          </div>
          <Button type="button" className="ml-auto" onClick={submit} loading={submitting} disabled={!canSubmit}>
            {submitting ? '提交中…' : alreadySubmitted ? '已提交' : '提交'}
          </Button>
        </div>
      </form>
      {submissionError && <p role="alert" className="mt-4 text-sm text-danger">{submissionError}</p>}
      {receipt && (
        <div role="status" aria-label="提交状态" className="mt-5 rounded-xl border border-accent/25 bg-panel p-4">
          <p className="font-medium text-accent">
            {alreadySubmitted ? '已提交' : '上次提交'}
            {receipt.state === 'queued' && '，等待判题'}
          </p>
          <p className="mt-1 flex flex-wrap items-baseline gap-x-2 text-sm text-muted">
            提交 ID <code className="font-mono text-ink">{receipt.id}</code>
          </p>
        </div>
      )}
      {error && <p role="alert" className="mt-4 text-sm text-danger">试跑失败 · {error}</p>}
      {result && (
        <div role="status" aria-label="试跑结果" className="mt-5 space-y-3 rounded-xl border border-line bg-panel p-4">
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
    </section>
  )
}

function describeSubmissionError(cause: unknown) {
  if (cause instanceof NetworkError) return '连接中断，暂时无法确认提交结果。'
  if (cause instanceof ApiError) {
    if (cause.status === 401) return '登录已失效，请重新登录后再提交。'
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
