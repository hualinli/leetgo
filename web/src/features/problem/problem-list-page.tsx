import { Link } from '@tanstack/react-router'
import { CheckCircle2, CircleDot } from 'lucide-react'
import { useState } from 'react'
import { Brand } from '../../components/brand'
import { Button } from '../../components/ui/button'
import { buttonVariants } from '../../components/ui/button-variants'
import { cn, formatDateTime } from '../../lib/utils'
import { useSession } from '../auth/queries'
import { difficultyLabels, difficultyStyles } from './difficulty'
import { useAllProblemStatuses, type UserProblemStatusItem } from './problem-status'

const publicColumns = 'grid grid-cols-[1.75rem_minmax(0,1fr)_auto] gap-x-3 px-3.5 sm:px-6 md:grid-cols-[3rem_minmax(0,1.45fr)_minmax(0,1fr)_5rem] md:gap-x-5'
const authedColumns = 'grid grid-cols-[1.5rem_1.75rem_minmax(0,1fr)_auto] gap-x-3 px-3.5 sm:px-6 md:grid-cols-[2.25rem_3rem_minmax(0,1.45fr)_minmax(0,1fr)_5rem] md:gap-x-5'
const solvedColumns = 'grid grid-cols-[1.75rem_minmax(0,1fr)_auto] gap-x-3 px-3.5 sm:px-6 md:grid-cols-[3rem_minmax(0,1.6fr)_5rem_10rem] md:gap-x-5'

type ListTab = 'all' | 'solved'

export type ProblemList = {
  problems?: {
    slug: string
    title: string
    difficulty: keyof typeof difficultyLabels
    tags?: string[]
    no: number
  }[]
  nextAfterNo?: number
}

export function ProblemListPage({ page, afterNo, tag }: { page: ProblemList; afterNo?: string | number; tag?: string }) {
  const session = useSession()
  const accountId = session.data?.id
  const signedIn = Boolean(accountId)
  const [viewState, setViewState] = useState<{ accountId?: string; tab: ListTab }>({ accountId, tab: 'all' })
  if (viewState.accountId !== accountId) {
    setViewState({ accountId, tab: 'all' })
  }
  const activeTab: ListTab = signedIn ? viewState.tab : 'all'

  const statusQuery = useAllProblemStatuses(accountId)
  const statuses = statusQuery.data?.statuses ?? []
  const statusBySlug = new Map<string, UserProblemStatusItem>()
  const solvedProblems: UserProblemStatusItem[] = []
  for (const item of statuses) {
    statusBySlug.set(item.slug, item)
    if (item.status === 'solved') solvedProblems.push(item)
  }
  solvedProblems.sort((a, b) => parseTimestamp(b.firstAcAt) - parseTimestamp(a.firstAcAt))

  const problems = page.problems ?? []
  const columns = signedIn ? authedColumns : publicColumns

  function selectTab(tab: ListTab) {
    setViewState({ accountId, tab })
  }

  return (
    <>
      <header className="border-b border-line bg-panel">
        <nav aria-label="账号导航" className="mx-auto flex h-16 max-w-6xl items-center justify-between gap-3 px-4 sm:px-8">
          <Brand />
          {session.data ? (
            <Link to="/account" className={buttonVariants({ variant: 'secondary', size: 'sm' })}>我的账户</Link>
          ) : !session.isPending ? (
            <Link
              to="/"
              search={(previous) => ({ ...previous, login: true })}
              replace
              resetScroll={false}
              className={buttonVariants({ variant: 'secondary', size: 'sm' })}
            >
              登录
            </Link>
          ) : null}
        </nav>
      </header>

      <main className="mx-auto max-w-6xl px-4 pt-6 pb-12 sm:px-8 sm:pt-10">
        <header className="flex flex-wrap items-end justify-between gap-4">
          <h1 className="text-3xl font-semibold tracking-tight text-ink sm:text-4xl">题库</h1>
          <p className="flex items-baseline gap-1.5 text-sm text-muted">
            {activeTab === 'solved' ? (
              <>
                共通过 <strong className="font-mono font-medium text-ink tabular-nums">{solvedProblems.length}</strong> 题
              </>
            ) : (
              <>
                {signedIn && statusQuery.isSuccess && (
                  <>
                    已通过 <strong className="font-mono font-medium text-ink tabular-nums">{solvedProblems.length}</strong> 题
                    <span aria-hidden="true" className="px-0.5 text-line-strong">·</span>
                  </>
                )}
                本页 <strong className="font-mono font-medium text-ink tabular-nums">{problems.length}</strong> 题
              </>
            )}
          </p>
        </header>

        <section aria-label="题目列表" className="mt-5 overflow-hidden rounded-2xl border border-line bg-panel sm:mt-7">
          {signedIn && (
            <div role="tablist" aria-label="题库视图" className="flex items-center gap-1 border-b border-line bg-panel px-3.5 py-2.5 sm:px-6">
              <TabButton
                id="problem-tab-all"
                panelId="problem-panel-all"
                selected={activeTab === 'all'}
                onClick={() => selectTab('all')}
              >
                全部题目
              </TabButton>
              <TabButton
                id="problem-tab-solved"
                panelId="problem-panel-solved"
                selected={activeTab === 'solved'}
                onClick={() => selectTab('solved')}
              >
                <span>已通过</span>
                {statusQuery.isSuccess && (
                  <span className="rounded-full bg-elevated px-1.5 py-0.5 font-mono text-xs leading-none text-muted tabular-nums">
                    {solvedProblems.length}
                  </span>
                )}
              </TabButton>
            </div>
          )}

          {activeTab === 'solved' ? (
            <div role="tabpanel" id="problem-panel-solved" aria-labelledby="problem-tab-solved">
              <SolvedProblemsPanel
                items={solvedProblems}
                isPending={statusQuery.isPending}
                isError={statusQuery.isError}
                onRetry={() => { void statusQuery.refetch() }}
              />
            </div>
          ) : (
            <div
              role={signedIn ? 'tabpanel' : undefined}
              id={signedIn ? 'problem-panel-all' : undefined}
              aria-labelledby={signedIn ? 'problem-tab-all' : undefined}
            >
              {tag && (
                <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 border-b border-line px-3.5 py-3 text-sm sm:px-6">
                  <span className="min-w-0 rounded-md bg-accent-soft px-2.5 py-1 text-accent wrap-anywhere">标签：{tag}</span>
                  <Link to="/" search={{}} className="shrink-0 text-sm text-muted underline underline-offset-4 hover:text-accent">查看全部</Link>
                </div>
              )}
              {problems.length > 0 ? (
                <>
                  <div aria-hidden="true" className={cn(columns, 'hidden border-b border-line bg-elevated py-3 text-xs font-medium text-muted md:grid')}>
                    {signedIn && <span>状态</span>}
                    <span>题号</span><span>题目</span><span>标签</span><span className="text-right">难度</span>
                  </div>
                  <ul className="divide-y divide-line">
                    {problems.map((problem) => {
                      const problemStatus = signedIn ? statusBySlug.get(problem.slug) : undefined
                      return (
                        <li key={problem.slug} className={cn(columns, 'items-start gap-y-2 py-3.5 transition-colors hover:bg-elevated md:items-center md:py-4')}>
                          {signedIn && (
                            <span className="col-start-1 row-start-1 flex min-h-6 items-center md:min-h-0">
                              {problemStatus ? <ProblemStatusIcon item={problemStatus} /> : null}
                            </span>
                          )}
                          <span className={cn(
                            'row-start-1 pt-0.5 font-mono text-sm text-muted tabular-nums md:pt-0',
                            signedIn ? 'col-start-2' : 'col-start-1',
                          )}>
                            {problem.no}
                          </span>
                          <Link
                            to="/problems/$slug"
                            params={{ slug: problem.slug }}
                            className={cn(
                              'row-start-1 min-w-0 rounded-sm font-medium leading-6 wrap-anywhere text-ink hover:text-accent',
                              signedIn ? 'col-start-3' : 'col-start-2',
                            )}
                          >
                            {problem.title}
                          </Link>
                          {!!problem.tags?.length && (
                            <div className={cn(
                              'col-span-2 row-start-2 flex min-w-0 flex-wrap gap-1.5 md:col-span-1 md:row-start-1',
                              signedIn ? 'col-start-3 md:col-start-4' : 'col-start-2 md:col-start-3',
                            )}>
                              {problem.tags.map((item) => (
                                <Link
                                  key={item}
                                  to="/"
                                  search={{ tag: item }}
                                  aria-current={tag === item ? 'true' : undefined}
                                  onClick={() => selectTab('all')}
                                  className={cn(
                                    'max-w-full rounded-md border px-2 py-0.5 text-xs leading-5 wrap-anywhere transition-colors',
                                    tag === item ? 'border-accent-line bg-accent-soft text-accent' : 'border-line-strong text-muted hover:border-accent-line hover:text-accent',
                                  )}
                                >
                                  {item}
                                </Link>
                              ))}
                            </div>
                          )}
                          <span className={cn(
                            'row-start-1 justify-self-end rounded-full px-2 py-0.5 text-xs leading-5',
                            signedIn ? 'col-start-4 md:col-start-5' : 'col-start-3 md:col-start-4',
                            difficultyStyles[problem.difficulty] ?? difficultyStyles.DIFFICULTY_UNSPECIFIED,
                          )}>
                            {difficultyLabels[problem.difficulty] ?? difficultyLabels.DIFFICULTY_UNSPECIFIED}
                          </span>
                        </li>
                      )
                    })}
                  </ul>
                </>
              ) : (
                <p className="px-5 py-12 text-center text-sm text-muted">{afterNo ? '这一页没有题目。' : tag ? '此标签下暂无已发布的题目。' : '暂无已发布题目。'}</p>
              )}
              {(afterNo || page.nextAfterNo) ? (
                <nav aria-label="题库分页" className="flex flex-wrap justify-end gap-2 border-t border-line bg-elevated px-3.5 py-3 sm:px-6">
                  {afterNo && <Link to="/" search={{ tag }} className={buttonVariants({ variant: 'ghost', size: 'sm' })}>回到第一页</Link>}
                  {page.nextAfterNo ? (
                    <Link to="/" search={{ afterNo: page.nextAfterNo, tag }} className={buttonVariants({ variant: 'secondary', size: 'sm' })}>
                      下一页 <span aria-hidden="true">→</span>
                    </Link>
                  ) : null}
                </nav>
              ) : null}
            </div>
          )}
        </section>
      </main>
    </>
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
  children: React.ReactNode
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

function ProblemStatusIcon({ item }: { item: UserProblemStatusItem }) {
  if (item.status === 'solved') {
    const tooltip = item.firstAcAt ? `已通过 · ${formatDateTime(item.firstAcAt)}` : '已通过'
    return (
      <span role="img" aria-label="已通过" title={tooltip} className="inline-flex text-accent">
        <CheckCircle2 className="size-4" aria-hidden="true" />
      </span>
    )
  }
  if (item.status === 'attempted') {
    return (
      <span role="img" aria-label="尝试过" title="尝试过" className="inline-flex text-warning">
        <CircleDot className="size-4" aria-hidden="true" />
      </span>
    )
  }
  return null
}

function SolvedProblemsPanel({
  items,
  isPending,
  isError,
  onRetry,
}: {
  items: UserProblemStatusItem[]
  isPending: boolean
  isError: boolean
  onRetry: () => void
}) {
  if (isPending) {
    return <p role="status" className="px-5 py-12 text-center text-sm text-muted">正在加载已通过题目…</p>
  }
  if (isError) {
    return (
      <div className="flex flex-col items-center gap-3 px-5 py-12 text-center">
        <p role="alert" className="text-sm text-danger">加载已通过题目失败，请稍后重试。</p>
        <Button type="button" variant="secondary" size="sm" onClick={onRetry}>重新加载</Button>
      </div>
    )
  }
  if (items.length === 0) {
    return <p className="px-5 py-12 text-center text-sm text-muted">还没有通过的题目，去题库挑一道开始吧。</p>
  }

  return (
    <>
      <div aria-hidden="true" className={cn(solvedColumns, 'hidden border-b border-line bg-elevated py-3 text-xs font-medium text-muted md:grid')}>
        <span>题号</span><span>题目</span><span>难度</span><span className="text-right">首次通过</span>
      </div>
      <ul className="divide-y divide-line">
        {items.map((item) => {
          const difficulty = item.difficulty ?? 'DIFFICULTY_UNSPECIFIED'
          return (
            <li key={item.slug} className={cn(solvedColumns, 'items-start gap-y-1.5 py-3.5 transition-colors hover:bg-elevated md:items-center md:py-4')}>
              <span className="col-start-1 row-start-1 pt-0.5 font-mono text-sm text-muted tabular-nums md:pt-0">
                {item.no || '—'}
              </span>
              <Link
                to="/problems/$slug"
                params={{ slug: item.slug }}
                className="col-start-2 row-start-1 min-w-0 rounded-sm font-medium leading-6 wrap-anywhere text-ink hover:text-accent"
              >
                {item.title || item.slug}
              </Link>
              <span className={cn(
                'col-start-3 row-start-1 justify-self-end rounded-full px-2 py-0.5 text-xs leading-5 md:justify-self-start',
                difficultyStyles[difficulty] ?? difficultyStyles.DIFFICULTY_UNSPECIFIED,
              )}>
                {difficultyLabels[difficulty] ?? difficultyLabels.DIFFICULTY_UNSPECIFIED}
              </span>
              <span className="col-span-2 col-start-2 row-start-2 text-xs text-muted tabular-nums md:col-span-1 md:col-start-4 md:row-start-1 md:text-right md:text-sm">
                {formatDateTime(item.firstAcAt)}
              </span>
            </li>
          )
        })}
      </ul>
    </>
  )
}

function parseTimestamp(value?: string) {
  if (!value) return 0
  const parsed = Date.parse(value)
  return Number.isNaN(parsed) ? 0 : parsed
}
