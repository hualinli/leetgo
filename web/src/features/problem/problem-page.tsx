import { Link } from '@tanstack/react-router'
import { lazy, Suspense } from 'react'
import { useSession } from '../auth/queries'
import { difficultyLabels } from './difficulty'

const CodeEditor = lazy(() => import('./code-editor').then(({ CodeEditor }) => ({ default: CodeEditor })))

export type Problem = {
  slug: string
  title: string
  difficulty: keyof typeof difficultyLabels
  statementMd: string
  mode?: string
  timeLimitMs: number
  memoryLimitKb: number
  no: number
  samples?: { input?: string; expectedOutput?: string }[]
  templates?: Record<string, string>
}

export function ProblemPage({ problem }: { problem: Problem }) {
  const session = useSession()
  const sampleCount = problem.mode === 'stdin_stdout' ? (problem.samples?.length ?? 0) : 0

  return (
    <main className="mx-auto max-w-3xl px-5 py-10 sm:px-8 sm:py-14">
      <Link to="/problems" search={{}} className="text-sm text-muted hover:text-ink">
        ← 返回题库
      </Link>
      <header className="mt-8 border-b border-line pb-6">
        <h1 className="text-3xl font-semibold tracking-tight text-ink sm:text-4xl">
          {problem.title}
        </h1>
        <dl className="mt-4 flex flex-wrap gap-x-6 gap-y-2 text-sm text-muted">
          <div className="flex gap-2"><dt>题号</dt><dd>{problem.no}</dd></div>
          <div className="flex gap-2"><dt>难度</dt><dd className="text-accent">{difficultyLabels[problem.difficulty]}</dd></div>
          <div className="flex gap-2"><dt>时间限制</dt><dd>{problem.timeLimitMs} ms</dd></div>
          <div className="flex gap-2"><dt>内存限制</dt><dd>{problem.memoryLimitKb} KB</dd></div>
        </dl>
      </header>
      <div className="mt-7 whitespace-pre-wrap wrap-break-word leading-8 text-ink">
        {problem.statementMd}
      </div>
      {problem.samples?.map((sample, index) => (
        <section key={index} className="mt-8">
          <h2 className="text-lg font-semibold text-ink">样例 {index + 1}</h2>
          <div className="mt-3 grid gap-3 sm:grid-cols-2">
            <SampleBlock label="输入" value={sample.input} />
            <SampleBlock label="期望输出" value={sample.expectedOutput} />
          </div>
        </section>
      ))}
      {session.data ? (
        <Suspense fallback={<p role="status" className="mt-10 text-sm text-muted">正在加载代码编辑器…</p>}>
          <CodeEditor
            key={`${session.data.id}/${problem.slug}`}
            slug={problem.slug}
            defaultSource={problem.templates?.python}
            goSource={problem.templates?.go}
            sampleCount={sampleCount}
          />
        </Suspense>
      ) : !session.isPending ? (
        <p className="mt-10 border-t border-line pt-7 text-sm text-muted">
          <Link
            to="/login"
            search={{ redirect: `/problems/${encodeURIComponent(problem.slug)}` }}
            className="font-medium text-accent hover:underline"
          >
            登录后试跑或提交代码
          </Link>
        </p>
      ) : null}
    </main>
  )
}

function SampleBlock({ label, value }: { label: string; value?: string }) {
  return (
    <div className="min-w-0 rounded-xl border border-line bg-panel p-4">
      <h3 className="text-sm text-muted">{label}</h3>
      <pre className="mt-2 overflow-x-auto font-mono text-sm text-ink">{value}</pre>
    </div>
  )
}
