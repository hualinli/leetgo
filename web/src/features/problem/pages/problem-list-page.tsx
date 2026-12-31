import { getRouteApi, Link, useNavigate } from '@tanstack/react-router'
import { ArrowRight, Clock, Flame, Search, Shuffle, Star, X } from 'lucide-react'
import { useState, type FormEvent } from 'react'
import { AppHeader } from '../../../components/app-header'
import { Button } from '../../../components/ui/button'
import { buttonVariants } from '../../../components/ui/button-variants'
import { TabButton } from '../../../components/ui/tabs'
import { cn, formatDateTime } from '../../../lib/utils'
import { useSession } from '../../auth/queries'
import {
  pickRandomProblem,
  type FavoriteProblemSummary,
  type ProblemDifficultyFilter,
  type ProblemList,
  type RecentPracticedProblem,
} from '../api'
import { DifficultyBadge } from '../components/difficulty-badge'
import { Hot100Panel } from '../components/hot100-panel'
import { PracticeStatsStrip } from '../components/practice-stats-strip'
import { ProblemStatusIcon } from '../components/problem-status-badge'
import { difficultyLabels } from '../difficulty'
import { useAllProblemStatuses, type UserProblemStatusItem } from '../problem-status'
import { submissionLanguageLabels, submissionModeLabels, submissionVerdictLabels } from '../submission'
import {
  useFavoriteProblems,
  useRecentPracticedProblems,
  useToggleFavoriteProblem,
} from '../user-practice'

const publicColumns = 'grid grid-cols-[1.75rem_minmax(0,1fr)_auto] gap-x-3 px-3.5 sm:px-6 md:grid-cols-[3rem_minmax(0,1.45fr)_minmax(0,1fr)_5rem] md:gap-x-5'
const authedColumns = 'grid grid-cols-[1.5rem_1.75rem_minmax(0,1fr)_auto_auto] gap-x-2.5 px-3.5 sm:px-6 md:grid-cols-[2.25rem_3rem_minmax(0,1.45fr)_minmax(0,1fr)_5rem_2.25rem] md:gap-x-4'
const solvedColumns = 'grid grid-cols-[1.75rem_minmax(0,1fr)_auto] gap-x-3 px-3.5 sm:px-6 md:grid-cols-[3rem_minmax(0,1.6fr)_5rem_10rem] md:gap-x-5'
const favoriteColumns = 'grid grid-cols-[1.75rem_minmax(0,1fr)_auto_auto] gap-x-3 px-3.5 sm:px-6 md:grid-cols-[3rem_minmax(0,1.45fr)_minmax(0,1fr)_5rem_2.25rem] md:gap-x-4'
const recentColumns = 'grid grid-cols-[1.75rem_minmax(0,1fr)_auto] gap-x-3 px-3.5 sm:px-6 md:grid-cols-[3rem_minmax(0,1.4fr)_minmax(0,1fr)_9.5rem_5.5rem] md:gap-x-4'

type ListTab = 'all' | 'hot100' | 'solved' | 'favorites' | 'recent'

const difficultyFilterOptions: { value?: ProblemDifficultyFilter; label: string }[] = [
  { value: undefined, label: '全部难度' },
  { value: 'DIFFICULTY_EASY', label: difficultyLabels.DIFFICULTY_EASY },
  { value: 'DIFFICULTY_MEDIUM', label: difficultyLabels.DIFFICULTY_MEDIUM },
  { value: 'DIFFICULTY_HARD', label: difficultyLabels.DIFFICULTY_HARD },
]

const listRouteApi = getRouteApi('/')

export function ProblemListRoute() {
  const { afterNo, tag, q, difficulty, tab } = listRouteApi.useSearch()
  return (
    <ProblemListPage
      page={listRouteApi.useLoaderData()}
      afterNo={afterNo}
      tag={tag}
      query={q}
      difficulty={difficulty}
      initialTab={tab}
    />
  )
}

export function ProblemListPage({
  page,
  afterNo,
  tag,
  query,
  difficulty,
  initialTab,
}: {
  page: ProblemList
  afterNo?: string | number
  tag?: string
  query?: string
  difficulty?: ProblemDifficultyFilter
  initialTab?: ListTab
}) {
  const session = useSession()
  const navigate = useNavigate()
  const accountId = session.data?.id
  const signedIn = Boolean(accountId)
  const [viewState, setViewState] = useState<{ accountId?: string; tab: ListTab }>({
    accountId,
    tab: initialTab ?? 'all',
  })
  if (viewState.accountId !== accountId) {
    const nextTab: ListTab = viewState.tab === 'hot100' ? 'hot100' : 'all'
    setViewState({ accountId, tab: nextTab })
  }
  const activeTab: ListTab = signedIn
    ? viewState.tab
    : viewState.tab === 'hot100'
      ? 'hot100'
      : 'all'

  const [randomBusy, setRandomBusy] = useState(false)
  const [randomError, setRandomError] = useState<string | null>(null)

  const [searchInput, setSearchInput] = useState(query ?? '')
  const [syncedQuery, setSyncedQuery] = useState(query)
  if (syncedQuery !== query) {
    setSyncedQuery(query)
    setSearchInput(query ?? '')
  }

  const statusQuery = useAllProblemStatuses(accountId)
  const favoritesQuery = useFavoriteProblems(accountId)
  const toggleFavorite = useToggleFavoriteProblem(accountId)
  const recentQuery = useRecentPracticedProblems(accountId, activeTab === 'recent')

  const statuses = statusQuery.data?.statuses ?? []
  const statusBySlug = new Map<string, UserProblemStatusItem>()
  const solvedProblems: UserProblemStatusItem[] = []
  for (const item of statuses) {
    statusBySlug.set(item.slug, item)
    if (item.status === 'solved') solvedProblems.push(item)
  }
  solvedProblems.sort((a, b) => parseTimestamp(b.firstAcAt) - parseTimestamp(a.firstAcAt))

  const favoriteProblems = favoritesQuery.data?.problems ?? []
  const favoriteSlugs = new Set(favoriteProblems.map((item) => item.slug))
  const recentProblems = recentQuery.data?.problems ?? []

  const problems = page.problems ?? []
  const columns = signedIn ? authedColumns : publicColumns

  function selectTab(tab: ListTab) {
    setViewState({ accountId, tab })
  }

  function buildSearchParams(overrides: {
    afterNo?: string | number
    tag?: string
    q?: string
    difficulty?: ProblemDifficultyFilter
  } = {}) {
    const nextTag = 'tag' in overrides ? overrides.tag : tag
    const nextQ = 'q' in overrides ? overrides.q : query
    const nextDiff = 'difficulty' in overrides ? overrides.difficulty : difficulty
    return {
      ...(overrides.afterNo !== undefined ? { afterNo: overrides.afterNo } : {}),
      ...(nextTag ? { tag: nextTag } : {}),
      ...(nextQ ? { q: nextQ } : {}),
      ...(nextDiff ? { difficulty: nextDiff } : {}),
    }
  }

  function handleSearchSubmit(event: FormEvent) {
    event.preventDefault()
    const trimmed = searchInput.trim()
    selectTab('all')
    void navigate({
      to: '/',
      search: buildSearchParams({ q: trimmed || undefined }),
    })
  }

  function clearSearch() {
    setSearchInput('')
    void navigate({
      to: '/',
      search: buildSearchParams({ q: undefined }),
    })
  }

  function handleDifficultySelect(nextDifficulty?: ProblemDifficultyFilter) {
    selectTab('all')
    void navigate({
      to: '/',
      search: buildSearchParams({ difficulty: nextDifficulty }),
    })
  }

  async function handleRandomPick() {
    setRandomBusy(true)
    setRandomError(null)
    try {
      const picked = await pickRandomProblem({
        difficulty,
        tag,
        excludeSolved: signedIn,
        signedIn,
      })
      void navigate({ to: '/problems/$slug', params: { slug: picked.slug } })
    } catch {
      setRandomError('当前筛选条件下暂无可抽取的题目。')
    } finally {
      setRandomBusy(false)
    }
  }

  return (
    <>
      <AppHeader />

      <main className="mx-auto max-w-6xl px-4 pt-6 pb-12 sm:px-8 sm:pt-10">
        <header className="flex flex-wrap items-end justify-between gap-4">
          <h1 className="text-3xl font-semibold tracking-tight text-ink sm:text-4xl">题库</h1>
          <div className="flex flex-wrap items-center gap-3">
            <p className="flex items-baseline gap-1.5 text-sm text-muted">
              {activeTab === 'hot100' ? (
                <>Hot 100 经典算法专题</>
              ) : activeTab === 'solved' ? (
                <>
                  共通过 <strong className="font-mono font-medium text-ink tabular-nums">{solvedProblems.length}</strong> 题
                </>
              ) : activeTab === 'favorites' ? (
                <>
                  共收藏 <strong className="font-mono font-medium text-ink tabular-nums">{favoriteProblems.length}</strong> 题
                </>
              ) : activeTab === 'recent' ? (
                <>
                  最近练习 <strong className="font-mono font-medium text-ink tabular-nums">{recentProblems.length}</strong> 题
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
            <Button
              type="button"
              variant="secondary"
              size="sm"
              disabled={randomBusy}
              onClick={() => { void handleRandomPick() }}
            >
              <Shuffle className="size-3.5" aria-hidden="true" />
              {randomBusy ? '抽取中…' : '随机一题'}
            </Button>
          </div>
        </header>

        {randomError && (
          <p role="alert" className="mt-3 rounded-lg border border-danger/30 bg-danger-soft px-3.5 py-2 text-xs text-danger">
            {randomError}
          </p>
        )}

        <PracticeStatsStrip accountId={accountId} />

        <section aria-label="题目列表" className="mt-5 overflow-hidden rounded-2xl border border-line bg-panel sm:mt-7">
          <div className="flex flex-wrap items-center justify-between gap-3 border-b border-line bg-panel px-3.5 py-2.5 sm:px-6">
            <div role="tablist" aria-label="题库视图" className="flex flex-wrap items-center gap-1">
              <TabButton
                id="problem-tab-all"
                panelId="problem-panel-all"
                selected={activeTab === 'all'}
                onClick={() => selectTab('all')}
              >
                全部题目
              </TabButton>
              <TabButton
                id="problem-tab-hot100"
                panelId="problem-panel-hot100"
                selected={activeTab === 'hot100'}
                onClick={() => selectTab('hot100')}
              >
                <Flame className="size-3.5 text-accent" aria-hidden="true" />
                <span>Hot 100</span>
              </TabButton>
              {signedIn && (
                <>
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
                  <TabButton
                    id="problem-tab-favorites"
                    panelId="problem-panel-favorites"
                    selected={activeTab === 'favorites'}
                    onClick={() => selectTab('favorites')}
                  >
                    <span>收藏</span>
                    {favoritesQuery.isSuccess && (
                      <span className="rounded-full bg-elevated px-1.5 py-0.5 font-mono text-xs leading-none text-muted tabular-nums">
                        {favoriteProblems.length}
                      </span>
                    )}
                  </TabButton>
                  <TabButton
                    id="problem-tab-recent"
                    panelId="problem-panel-recent"
                    selected={activeTab === 'recent'}
                    onClick={() => selectTab('recent')}
                  >
                    最近练习
                  </TabButton>
                </>
              )}
            </div>

            <form onSubmit={handleSearchSubmit} role="search" aria-label="题库搜索" className="flex w-full items-center gap-2 sm:w-auto">
              <div className="relative flex-1 sm:w-64">
                <Search className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted" aria-hidden="true" />
                <input
                  type="search"
                  value={searchInput}
                  onChange={(e) => setSearchInput(e.target.value)}
                  aria-label="搜索题目"
                  placeholder="按标题搜索题目…"
                  maxLength={100}
                  className="h-9 w-full rounded-lg border border-line-strong bg-canvas pr-8 pl-8 text-sm text-ink placeholder:text-muted focus:border-accent focus:outline-none focus:ring-2 focus:ring-accent-soft"
                />
                {(searchInput || query) && (
                  <button
                    type="button"
                    onClick={clearSearch}
                    aria-label="清空搜索"
                    className="absolute top-1/2 right-2 -translate-y-1/2 rounded p-0.5 text-muted hover:text-ink"
                  >
                    <X className="size-3.5" aria-hidden="true" />
                  </button>
                )}
              </div>
              <Button type="submit" variant="secondary" size="sm">搜索</Button>
            </form>
          </div>

          {activeTab === 'hot100' ? (
            <div role="tabpanel" id="problem-panel-hot100" aria-labelledby="problem-tab-hot100">
              <Hot100Panel
                signedIn={signedIn}
                statusBySlug={statusBySlug}
                favoriteSlugs={favoriteSlugs}
                pendingFavoriteSlug={toggleFavorite.isPending ? toggleFavorite.variables?.slug : undefined}
                onToggleFavorite={(slug, favorited) => toggleFavorite.mutate({ slug, favorited })}
              />
            </div>
          ) : activeTab === 'solved' ? (
            <div role="tabpanel" id="problem-panel-solved" aria-labelledby="problem-tab-solved">
              <SolvedProblemsPanel
                items={solvedProblems}
                isPending={statusQuery.isPending}
                isError={statusQuery.isError}
                onRetry={() => { void statusQuery.refetch() }}
              />
            </div>
          ) : activeTab === 'favorites' ? (
            <div role="tabpanel" id="problem-panel-favorites" aria-labelledby="problem-tab-favorites">
              <FavoriteProblemsPanel
                items={favoriteProblems}
                isPending={favoritesQuery.isPending}
                isError={favoritesQuery.isError}
                pendingSlug={toggleFavorite.isPending ? toggleFavorite.variables?.slug : undefined}
                onRetry={() => { void favoritesQuery.refetch() }}
                onUnfavorite={(slug) => toggleFavorite.mutate({ slug, favorited: true })}
              />
            </div>
          ) : activeTab === 'recent' ? (
            <div role="tabpanel" id="problem-panel-recent" aria-labelledby="problem-tab-recent">
              <RecentPracticedPanel
                items={recentProblems}
                isPending={recentQuery.isPending}
                isError={recentQuery.isError}
                onRetry={() => { void recentQuery.refetch() }}
              />
            </div>
          ) : (
            <div
              role="tabpanel"
              id="problem-panel-all"
              aria-labelledby="problem-tab-all"
            >
              <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 border-b border-line px-3.5 py-2.5 text-sm sm:px-6">
                <div role="group" aria-label="按难度筛选" className="flex flex-wrap items-center gap-1.5">
                  {difficultyFilterOptions.map((opt) => {
                    const selected = difficulty === opt.value
                    return (
                      <button
                        key={opt.label}
                        type="button"
                        aria-pressed={selected}
                        onClick={() => handleDifficultySelect(opt.value)}
                        className={cn(
                          'rounded-md border px-2.5 py-1 text-xs font-medium transition-colors',
                          selected
                            ? 'border-accent-line bg-accent-soft text-accent'
                            : 'border-line-strong bg-canvas text-muted hover:text-ink',
                        )}
                      >
                        {opt.label}
                      </button>
                    )
                  })}
                </div>
                {(tag || query || difficulty) && (
                  <div className="flex flex-wrap items-center gap-2">
                    {tag && (
                      <span className="min-w-0 rounded-md bg-accent-soft px-2.5 py-1 text-xs text-accent wrap-anywhere">标签：{tag}</span>
                    )}
                    {query && (
                      <span className="min-w-0 rounded-md bg-elevated px-2.5 py-1 text-xs text-ink wrap-anywhere">搜索：{query}</span>
                    )}
                    <Link to="/" search={{}} className="shrink-0 text-xs text-muted underline underline-offset-4 hover:text-accent">重置筛选</Link>
                  </div>
                )}
              </div>
              {problems.length > 0 ? (
                <>
                  <div aria-hidden="true" className={cn(columns, 'hidden border-b border-line bg-elevated py-3 text-xs font-medium text-muted md:grid')}>
                    {signedIn && <span>状态</span>}
                    <span>题号</span><span>题目</span><span>标签</span><span className="text-right">难度</span>
                    {signedIn && <span className="text-right">收藏</span>}
                  </div>
                  <ul className="divide-y divide-line">
                    {problems.map((problem) => {
                      const problemStatus = signedIn ? statusBySlug.get(problem.slug) : undefined
                      const isFavorited = signedIn && favoriteSlugs.has(problem.slug)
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
                                  search={buildSearchParams({ tag: item })}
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
                          <DifficultyBadge
                            difficulty={problem.difficulty}
                            className={cn(
                              'row-start-1 justify-self-end',
                              signedIn ? 'col-start-4 md:col-start-5' : 'col-start-3 md:col-start-4',
                            )}
                          />
                          {signedIn && (
                            <button
                              type="button"
                              aria-label={isFavorited ? `取消收藏 ${problem.title}` : `收藏 ${problem.title}`}
                              aria-pressed={isFavorited}
                              disabled={toggleFavorite.isPending && toggleFavorite.variables?.slug === problem.slug}
                              onClick={() => toggleFavorite.mutate({ slug: problem.slug, favorited: isFavorited })}
                              className={cn(
                                'col-start-5 row-start-1 justify-self-end rounded-md p-1 transition-colors md:col-start-6',
                                isFavorited ? 'text-warning hover:bg-warning-soft' : 'text-muted hover:bg-elevated hover:text-ink',
                              )}
                            >
                              <Star className={cn('size-4', isFavorited && 'fill-current')} aria-hidden="true" />
                            </button>
                          )}
                        </li>
                      )
                    })}
                  </ul>
                </>
              ) : (
                <p className="px-5 py-12 text-center text-sm text-muted">
                  {afterNo
                    ? '这一页没有题目。'
                    : query
                      ? `未找到标题包含「${query}」的已发布题目。`
                      : difficulty || tag
                        ? '当前筛选条件下暂无已发布的题目。'
                        : '暂无已发布题目。'}
                </p>
              )}
              {(afterNo || page.nextAfterNo) ? (
                <nav aria-label="题库分页" className="flex flex-wrap justify-end gap-2 border-t border-line bg-elevated px-3.5 py-3 sm:px-6">
                  {afterNo && (
                    <Link
                      to="/"
                      search={buildSearchParams()}
                      className={buttonVariants({ variant: 'ghost', size: 'sm' })}
                    >
                      回到第一页
                    </Link>
                  )}
                  {page.nextAfterNo ? (
                    <Link
                      to="/"
                      search={buildSearchParams({ afterNo: page.nextAfterNo })}
                      className={buttonVariants({ variant: 'secondary', size: 'sm' })}
                    >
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
              <DifficultyBadge
                difficulty={difficulty}
                className="col-start-3 row-start-1 justify-self-end md:justify-self-start"
              />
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

function FavoriteProblemsPanel({
  items,
  isPending,
  isError,
  pendingSlug,
  onRetry,
  onUnfavorite,
}: {
  items: FavoriteProblemSummary[]
  isPending: boolean
  isError: boolean
  pendingSlug?: string
  onRetry: () => void
  onUnfavorite: (slug: string) => void
}) {
  if (isPending) {
    return <p role="status" className="px-5 py-12 text-center text-sm text-muted">正在加载收藏题目…</p>
  }
  if (isError) {
    return (
      <div className="flex flex-col items-center gap-3 px-5 py-12 text-center">
        <p role="alert" className="text-sm text-danger">加载收藏题目失败，请稍后重试。</p>
        <Button type="button" variant="secondary" size="sm" onClick={onRetry}>重新加载</Button>
      </div>
    )
  }
  if (items.length === 0) {
    return <p className="px-5 py-12 text-center text-sm text-muted">还没有收藏题目，点击题库中的星标即可收藏。</p>
  }

  return (
    <>
      <div aria-hidden="true" className={cn(favoriteColumns, 'hidden border-b border-line bg-elevated py-3 text-xs font-medium text-muted md:grid')}>
        <span>题号</span><span>题目</span><span>标签</span><span className="text-right">难度</span><span className="text-right">取消</span>
      </div>
      <ul className="divide-y divide-line">
        {items.map((item) => (
          <li key={item.slug} className={cn(favoriteColumns, 'items-start gap-y-2 py-3.5 transition-colors hover:bg-elevated md:items-center md:py-4')}>
            <span className="col-start-1 row-start-1 pt-0.5 font-mono text-sm text-muted tabular-nums md:pt-0">{item.no}</span>
            <Link
              to="/problems/$slug"
              params={{ slug: item.slug }}
              className="col-start-2 row-start-1 min-w-0 rounded-sm font-medium leading-6 wrap-anywhere text-ink hover:text-accent"
            >
              {item.title}
            </Link>
            <div className="col-span-2 col-start-2 row-start-2 flex flex-wrap gap-1.5 md:col-span-1 md:col-start-3 md:row-start-1">
              {(item.tags ?? []).map((t) => (
                <span key={t} className="rounded-md border border-line-strong px-2 py-0.5 text-xs text-muted">{t}</span>
              ))}
            </div>
            <DifficultyBadge difficulty={item.difficulty} className="col-start-3 row-start-1 justify-self-end md:col-start-4" />
            <button
              type="button"
              aria-label={`取消收藏 ${item.title}`}
              aria-pressed="true"
              disabled={pendingSlug === item.slug}
              onClick={() => onUnfavorite(item.slug)}
              className="col-start-4 row-start-1 justify-self-end rounded-md p-1 text-warning hover:bg-warning-soft md:col-start-5"
            >
              <Star className="size-4 fill-current" aria-hidden="true" />
            </button>
          </li>
        ))}
      </ul>
    </>
  )
}

function RecentPracticedPanel({
  items,
  isPending,
  isError,
  onRetry,
}: {
  items: RecentPracticedProblem[]
  isPending: boolean
  isError: boolean
  onRetry: () => void
}) {
  if (isPending) {
    return <p role="status" className="px-5 py-12 text-center text-sm text-muted">正在加载最近练习…</p>
  }
  if (isError) {
    return (
      <div className="flex flex-col items-center gap-3 px-5 py-12 text-center">
        <p role="alert" className="text-sm text-danger">加载最近练习失败，请稍后重试。</p>
        <Button type="button" variant="secondary" size="sm" onClick={onRetry}>重新加载</Button>
      </div>
    )
  }
  if (items.length === 0) {
    return <p className="px-5 py-12 text-center text-sm text-muted">暂无最近练习记录，提交一道题后会出现在这里。</p>
  }

  return (
    <>
      <div aria-hidden="true" className={cn(recentColumns, 'hidden border-b border-line bg-elevated py-3 text-xs font-medium text-muted md:grid')}>
        <span>题号</span><span>题目</span><span>最近提交</span><span>练习时间</span><span className="text-right">操作</span>
      </div>
      <ul className="divide-y divide-line">
        {items.map((item) => {
          const langLabel = submissionLanguageLabels[item.lastLanguage] ?? item.lastLanguage
          const modeLabel = submissionModeLabels[item.lastMode] ?? item.lastMode
          const verdictLabel = item.lastVerdict ? (submissionVerdictLabels[item.lastVerdict] ?? item.lastVerdict) : '判题中'
          return (
            <li key={item.slug} className={cn(recentColumns, 'items-start gap-y-2 py-3.5 transition-colors hover:bg-elevated md:items-center md:py-4')}>
              <span className="col-start-1 row-start-1 pt-0.5 font-mono text-sm text-muted tabular-nums md:pt-0">{item.no}</span>
              <div className="col-start-2 row-start-1 min-w-0">
                <Link
                  to="/problems/$slug"
                  params={{ slug: item.slug }}
                  className="font-medium leading-6 wrap-anywhere text-ink hover:text-accent"
                >
                  {item.title}
                </Link>
              </div>
              <div className="col-span-2 col-start-2 row-start-2 flex flex-wrap items-center gap-1.5 text-xs text-muted md:col-span-1 md:col-start-3 md:row-start-1">
                <span className="rounded bg-elevated px-1.5 py-0.5 text-ink">{langLabel}</span>
                <span className="rounded bg-elevated px-1.5 py-0.5">{modeLabel}</span>
                <span className={item.lastVerdict === 'AC' ? 'font-medium text-accent' : 'text-muted'}>{verdictLabel}</span>
              </div>
              <span className="hidden items-center gap-1 text-xs text-muted tabular-nums md:inline-flex md:col-start-4">
                <Clock className="size-3.5" aria-hidden="true" /> {formatDateTime(item.lastPracticedAt)}
              </span>
              <Link
                to="/problems/$slug"
                params={{ slug: item.slug }}
                className={cn(
                  buttonVariants({ variant: 'secondary', size: 'sm' }),
                  'col-start-3 row-start-1 justify-self-end md:col-start-5',
                )}
              >
                继续做题 <ArrowRight className="size-3.5" aria-hidden="true" />
              </Link>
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
