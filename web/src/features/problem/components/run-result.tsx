import { cn } from '../../../lib/utils'
import { verdictTone, type VerdictTone } from '../submission'
import { OutputBlock } from './submission-status'

export type RunResult = {
  verdict: string
  stdout?: string
  stderr?: string
  expectedOutput?: string
  compileMs?: number
  cases?: { sampleNumber: number; verdict: string; stdout?: string; stderr?: string; expectedOutput?: string }[]
}

export type RunDisplay = RunResult & {
  ranSampleNumber?: number
  sampleInput?: string
  customInput?: string
  customExpected?: string
}

export type SampleItem = {
  input?: string
  expectedOutput?: string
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

const runBoxStyles: Record<VerdictTone, string> = {
  accent: 'border-accent-line bg-accent-soft/50',
  danger: 'border-danger-line bg-danger-soft/50',
  warning: 'border-warning-line bg-warning-soft/50',
  neutral: 'border-line bg-canvas',
}

const runVerdictTextStyles: Record<VerdictTone, string> = {
  accent: 'text-accent',
  danger: 'text-danger',
  warning: 'text-warning',
  neutral: 'text-ink',
}

export function RunResultCard({ result, samples }: { result: RunDisplay; samples?: SampleItem[] }) {
  const tone = verdictTone(result.verdict)

  return (
    <div role="status" aria-label="试跑结果" className={cn('space-y-3 rounded-xl border p-3', runBoxStyles[tone])}>
      <h3 className="text-sm text-muted">
        {result.ranSampleNumber !== undefined ? `试跑结果 · 样例 ${result.ranSampleNumber}` : '试跑结果'}
      </h3>
      <p className={cn('font-medium', runVerdictTextStyles[tone])}>{verdictLabels[result.verdict] ?? result.verdict}</p>
      {result.compileMs !== undefined && <p className="text-sm text-muted">编译耗时 {result.compileMs} ms</p>}
      {result.cases?.length ? result.cases.map((item) => {
        const sample = samples?.[item.sampleNumber - 1]
        const itemTone = verdictTone(item.verdict)
        return (
          <section key={item.sampleNumber} className="space-y-2 border-t border-line pt-3">
            <h4 className={cn('text-sm font-medium', runVerdictTextStyles[itemTone])}>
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
  )
}
