import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Button } from '../../components/ui/button'
import { authorizedRequest } from '../auth/session'

type RunResult = {
  verdict: string
  stdout?: string
  stderr?: string
  expectedOutput?: string
  compileMs?: number
  cases?: { sampleNumber: number; verdict: string; stdout?: string; stderr?: string; expectedOutput?: string }[]
}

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

export function SampleRunner({ defaultSource, goSource, sampleSlug, sampleCount = 0 }: {
  defaultSource?: string
  goSource?: string
  sampleSlug?: string
  sampleCount?: number
}) {
  const [sampleNumber, setSampleNumber] = useState(sampleCount > 0 ? 1 : 0)
  const [language, setLanguage] = useState<'python' | 'go'>('python')
  const [goMode, setGoMode] = useState<'free' | 'all'>('all')
  const [python, setPython] = useState(defaultSource?.trim() ? defaultSource : 'print(123)')
  const [go, setGo] = useState(goSource?.trim() ? goSource : 'package main\n\nfunc main() {\n}\n')
  const source = language === 'go' ? go : python
  const [pending, setPending] = useState(false)
  const [result, setResult] = useState<RunResult>()
  const [error, setError] = useState('')
  const activeRun = useRef<AbortController | null>(null)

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
    if (activeRun.current) return
    const controller = new AbortController()
    activeRun.current = controller
    const body = language === 'go'
      ? goMode === 'all' && sampleSlug
        ? { source, language, slug: sampleSlug }
        : { source, language }
      : sampleSlug && sampleNumber > 0
        ? { source, slug: sampleSlug, sampleNumber }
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
        setError(cause instanceof Error ? cause.message : '试跑失败，请重试')
      }
    } finally {
      if (activeRun.current === controller) {
        activeRun.current = null
        setPending(false)
      }
    }
  }

  return (
    <section className="mt-10 border-t border-line pt-7">
      <h2 className="text-xl font-semibold text-ink">运行代码</h2>
      <form onSubmit={run} className="mt-4 space-y-4">
        <label className="block text-sm text-muted">
          语言
            <select
              value={language}
              disabled={pending}
              onChange={(event) => {
                setLanguage(event.target.value === 'go' ? 'go' : 'python')
                setResult(undefined)
                setError('')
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
            onChange={(event) => (language === 'go' ? setGo : setPython)(event.target.value)}
            spellCheck={false}
            disabled={pending}
          />
        </label>
        {sampleCount > 0 && language === 'python' && (
          <label className="block text-sm text-muted">
            运行方式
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
        {sampleCount > 0 && language === 'go' && (
          <label className="block text-sm text-muted">
            运行方式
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
        <Button type="submit" loading={pending} disabled={pending || !source.trim()}>
          {language === 'go'
            ? sampleCount > 0 && goMode === 'all' ? '运行全部样例' : '运行'
            : sampleNumber > 0 ? '运行样例' : '运行'}
        </Button>
      </form>
      {error && <p role="alert" className="mt-4 text-sm text-danger">{error}</p>}
      {result && (
        <div role="status" className="mt-5 space-y-3 rounded-xl border border-line bg-panel p-4">
          <p className="font-medium text-ink">{verdictLabels[result.verdict] ?? result.verdict}</p>
          {result.compileMs !== undefined && <p className="text-sm text-muted">编译耗时 {result.compileMs} ms</p>}
          {result.cases?.length ? result.cases.map((item) => (
            <section key={item.sampleNumber} className="space-y-2 border-t border-line pt-3">
              <h3 className="text-sm font-medium text-ink">
                样例 {item.sampleNumber} · {verdictLabels[item.verdict] ?? item.verdict}
              </h3>
              <RunOutput label="实际输出" value={item.stdout} />
              <RunOutput label="期望输出" value={item.expectedOutput} />
              {item.stderr && <RunOutput label="标准错误" value={item.stderr} />}
            </section>
          )) : (
            <>
              {result.verdict !== 'CE' && <RunOutput label="实际输出" value={result.stdout} />}
              {language === 'python' && sampleNumber > 0 && (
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

function RunOutput({ label, value }: { label: string; value?: string }) {
  return (
    <div>
      <p className="text-sm text-muted">{label}</p>
      <pre className="mt-1 overflow-x-auto font-mono text-sm text-ink">{value || '（空）'}</pre>
    </div>
  )
}
