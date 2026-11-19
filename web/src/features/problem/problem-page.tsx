import { Link } from '@tanstack/react-router'
import { lazy, Suspense } from 'react'
import { Brand } from '../../components/brand'
import { buttonVariants } from '../../components/ui/button-variants'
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
    <main className="mx-auto flex min-h-dvh w-full max-w-[96rem] flex-col gap-4 px-4 py-4 sm:px-6 lg:h-dvh lg:min-h-[36rem] lg:px-8 lg:py-5">
      <nav aria-label="题目导航" className="flex shrink-0 items-center justify-between gap-3">
        <Brand />
        <div className="flex shrink-0 items-center gap-1.5">
          <a href="#problem-editor" className={buttonVariants({ variant: 'ghost', size: 'sm', className: 'lg:hidden' })}>
            写代码
          </a>
          <Link to="/problems" search={{}} className={buttonVariants({ variant: 'secondary', size: 'sm' })}>
            <span aria-hidden="true">←</span> 返回题库
          </Link>
        </div>
      </nav>
      <div className="grid min-h-0 flex-1 gap-4 lg:grid-cols-[minmax(0,4fr)_minmax(0,6fr)] lg:grid-rows-[minmax(0,1fr)]">
        <article
          aria-labelledby="problem-title"
          tabIndex={0}
          className="min-h-0 min-w-0 rounded-2xl border border-line bg-panel lg:overflow-y-auto"
        >
          <header className="border-b border-line px-5 py-6 sm:px-7">
            <h1 id="problem-title" className="text-2xl font-semibold tracking-tight text-ink sm:text-3xl">
              {problem.title}
            </h1>
            <dl className="mt-4 flex flex-wrap gap-x-5 gap-y-2 text-sm text-muted">
              <div className="flex gap-2"><dt>题号</dt><dd>{problem.no}</dd></div>
              <div className="flex gap-2"><dt>难度</dt><dd className="text-accent">{difficultyLabels[problem.difficulty]}</dd></div>
              <div className="flex gap-2"><dt>时间限制</dt><dd>{problem.timeLimitMs} ms</dd></div>
              <div className="flex gap-2"><dt>内存限制</dt><dd>{problem.memoryLimitKb} KB</dd></div>
            </dl>
          </header>
          <div className="space-y-7 px-5 py-6 sm:px-7">
            <div className="whitespace-pre-wrap wrap-break-word leading-8 text-ink">
              {problem.statementMd}
            </div>
            {problem.samples?.map((sample, index) => (
              <section key={index}>
                <h2 className="text-base font-semibold text-ink">样例 {index + 1}</h2>
                <div className="mt-3 grid gap-2 sm:grid-cols-2">
                  <SampleBlock label="输入" value={sample.input} />
                  <SampleBlock label="期望输出" value={sample.expectedOutput} />
                </div>
              </section>
            ))}
          </div>
        </article>
        <div id="problem-editor" tabIndex={-1} className="min-h-0 min-w-0 scroll-mt-4">
          {session.data ? (
            <Suspense fallback={<EditorPlaceholder>正在加载代码编辑器…</EditorPlaceholder>}>
              <CodeEditor
                key={`${session.data.id}/${problem.slug}`}
                slug={problem.slug}
                defaultSource={problem.templates?.python}
                goSource={problem.templates?.go}
                sampleCount={sampleCount}
              />
            </Suspense>
          ) : session.isPending ? (
            <EditorPlaceholder>正在检查登录状态…</EditorPlaceholder>
          ) : (
            <section aria-labelledby="guest-editor-title" className="rounded-2xl border border-line bg-panel p-5 sm:p-7">
              <h2 id="guest-editor-title" className="text-lg font-semibold text-ink">代码编辑器</h2>
              <Link
                to="/login"
                search={{ redirect: `/problems/${encodeURIComponent(problem.slug)}` }}
                className={buttonVariants({ className: 'mt-4' })}
              >
                登录后试跑或提交代码
              </Link>
            </section>
          )}
        </div>
      </div>
    </main>
  )
}

function EditorPlaceholder({ children }: { children: string }) {
  return <p role="status" className="rounded-2xl border border-line bg-panel p-5 text-sm text-muted">{children}</p>
}

function SampleBlock({ label, value }: { label: string; value?: string }) {
  return (
    <div className="min-w-0 rounded-lg border border-line bg-canvas p-3">
      <h3 className="text-xs font-medium text-muted">{label}</h3>
      <pre className="mt-2 overflow-x-auto font-mono text-sm text-ink">{value || '（空）'}</pre>
    </div>
  )
}
