import { useQueryClient } from '@tanstack/react-query'
import { Link, useNavigate } from '@tanstack/react-router'
import { CheckCircle2, CircleDot } from 'lucide-react'
import { lazy, Suspense, useState, type ReactNode } from 'react'
import { Brand } from '../../components/brand'
import { buttonVariants } from '../../components/ui/button-variants'
import { cn, formatDateTime } from '../../lib/utils'
import { useSession } from '../auth/queries'
import { difficultyLabels } from './difficulty'
import { invalidateProblemStatuses, useProblemStatus, type UserProblemStatusItem } from './problem-status'
import { SubmissionHistoryPanel } from './submission-history'
import { invalidateProblemSubmissions } from './submission-queries'

const CodeEditor = lazy(() => import('./code-editor').then(({ CodeEditor }) => ({ default: CodeEditor })))

type ProblemTab = 'statement' | 'submissions'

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
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  const accountId = session.data?.id
  const [editorIdentity, setEditorIdentity] = useState({ accountId, revision: 0 })
  if (editorIdentity.accountId !== accountId) {
    // 保留访客登录时的草稿，切换离开已登录账号时清理其编辑状态。
    setEditorIdentity({ accountId, revision: editorIdentity.revision + (editorIdentity.accountId ? 1 : 0) })
  }
  const tabKey = `${problem.slug}:${accountId ?? ''}`
  const [selectedTabState, setSelectedTabState] = useState<{ key: string; tab: ProblemTab }>({
    key: tabKey,
    tab: 'statement',
  })
  const activeTab: ProblemTab = selectedTabState.key === tabKey ? selectedTabState.tab : 'statement'
  const statusQuery = useProblemStatus(problem.slug, accountId)
  const problemStatus = accountId ? statusQuery.data : undefined
  const sampleCount = problem.mode === 'stdin_stdout' ? (problem.samples?.length ?? 0) : 0

  function openLogin() {
    void navigate({ to: '.', search: (previous) => ({ ...previous, login: true }), replace: true, resetScroll: false })
  }

  function selectTab(tab: ProblemTab) {
    setSelectedTabState({ key: tabKey, tab })
  }

  return (
    <main className="mx-auto flex min-h-dvh w-full max-w-[96rem] flex-col gap-4 px-4 py-4 sm:px-6 lg:h-dvh lg:min-h-[36rem] lg:px-8 lg:py-5">
      <nav aria-label="题目导航" className="flex shrink-0 items-center justify-between gap-3">
        <Link to="/" search={{}} aria-label="LeetGo 题库首页" className="rounded-lg">
          <Brand />
        </Link>
        <a href="#problem-editor" className={buttonVariants({ variant: 'ghost', size: 'sm', className: 'lg:hidden' })}>
          写代码
        </a>
      </nav>
      <div className="grid min-h-0 flex-1 gap-4 lg:grid-cols-[minmax(0,4fr)_minmax(0,6fr)] lg:grid-rows-[minmax(0,1fr)]">
        <article
          aria-labelledby="problem-title"
          tabIndex={0}
          className="min-h-0 min-w-0 rounded-2xl border border-line bg-panel lg:overflow-y-auto"
        >
          <header className="border-b border-line px-5 py-6 sm:px-7">
            <div className="flex flex-wrap items-center gap-3">
              <h1 id="problem-title" className="text-2xl font-semibold tracking-tight text-ink sm:text-3xl">
                {problem.title}
              </h1>
              {problemStatus && <ProblemStatusBadge item={problemStatus} />}
            </div>
            <dl className="mt-4 flex flex-wrap gap-x-5 gap-y-2 text-sm text-muted">
              <div className="flex gap-2"><dt>题号</dt><dd>{problem.no}</dd></div>
              <div className="flex gap-2"><dt>难度</dt><dd className="text-accent">{difficultyLabels[problem.difficulty]}</dd></div>
              <div className="flex gap-2"><dt>时间限制</dt><dd>{problem.timeLimitMs} ms</dd></div>
              <div className="flex gap-2"><dt>内存限制</dt><dd>{problem.memoryLimitKb} KB</dd></div>
            </dl>
          </header>

          <div role="tablist" aria-label="题目面板" className="flex items-center gap-1 border-b border-line bg-panel px-5 py-2.5 sm:px-7">
            <TabButton
              id="problem-view-statement"
              panelId="problem-panel-statement"
              selected={activeTab === 'statement'}
              onClick={() => selectTab('statement')}
            >
              题目描述
            </TabButton>
            <TabButton
              id="problem-view-submissions"
              panelId="problem-panel-submissions"
              selected={activeTab === 'submissions'}
              onClick={() => selectTab('submissions')}
            >
              提交记录
            </TabButton>
          </div>

          {activeTab === 'submissions' ? (
            <div role="tabpanel" id="problem-panel-submissions" aria-labelledby="problem-view-submissions">
              <SubmissionHistoryPanel
                key={tabKey}
                slug={problem.slug}
                accountId={accountId}
                onLoginRequired={openLogin}
              />
            </div>
          ) : (
            <div
              role="tabpanel"
              id="problem-panel-statement"
              aria-labelledby="problem-view-statement"
              className="space-y-7 px-5 py-6 sm:px-7"
            >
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
          )}
        </article>
        <div id="problem-editor" tabIndex={-1} className="min-h-0 min-w-0 scroll-mt-4">
          <Suspense fallback={<p role="status" className="rounded-2xl border border-line bg-panel p-5 text-sm text-muted">正在加载代码编辑器…</p>}>
            <CodeEditor
              key={`${problem.slug}/${editorIdentity.revision}`}
              slug={problem.slug}
              defaultSource={problem.templates?.python}
              goSource={problem.templates?.go}
              sampleCount={sampleCount}
              samples={problem.mode === 'stdin_stdout' ? problem.samples : undefined}
              signedIn={Boolean(accountId)}
              onLoginRequired={openLogin}
              onSubmissionCreated={() => {
                void invalidateProblemSubmissions(queryClient)
              }}
              onSubmissionJudged={() => {
                void invalidateProblemStatuses(queryClient)
                void invalidateProblemSubmissions(queryClient)
              }}
            />
          </Suspense>
        </div>
      </div>
    </main>
  )
}

function TabButton({
  id,
  panelId,
  selected,
  onClick,
  children,
}: {
  id: string
  panelId: string
  selected: boolean
  onClick: () => void
  children: ReactNode
}) {
  return (
    <button
      type="button"
      role="tab"
      id={id}
      aria-selected={selected}
      aria-controls={panelId}
      onClick={onClick}
      className={cn(
        'inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-sm font-medium transition-colors',
        selected ? 'bg-accent-soft text-accent' : 'text-muted hover:bg-elevated hover:text-ink',
      )}
    >
      {children}
    </button>
  )
}

function ProblemStatusBadge({ item }: { item: UserProblemStatusItem }) {
  if (item.status === 'solved') {
    const tooltip = item.firstAcAt ? `首次通过：${formatDateTime(item.firstAcAt)}` : '已通过'
    return (
      <span
        title={tooltip}
        className="inline-flex items-center gap-1 rounded-full border border-accent-line bg-accent-soft px-2.5 py-0.5 text-xs font-medium text-accent"
      >
        <CheckCircle2 className="size-3.5" aria-hidden="true" />
        已通过
      </span>
    )
  }
  if (item.status === 'attempted') {
    return (
      <span className="inline-flex items-center gap-1 rounded-full bg-warning-soft px-2.5 py-0.5 text-xs font-medium text-warning">
        <CircleDot className="size-3.5" aria-hidden="true" />
        尝试过
      </span>
    )
  }
  return null
}

function SampleBlock({ label, value }: { label: string; value?: string }) {
  return (
    <div className="min-w-0 rounded-lg border border-line bg-canvas p-3">
      <h3 className="text-xs font-medium text-muted">{label}</h3>
      <pre className="mt-2 overflow-x-auto font-mono text-sm text-ink">{value || '（空）'}</pre>
    </div>
  )
}
