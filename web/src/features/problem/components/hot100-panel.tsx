import { Link, useNavigate } from '@tanstack/react-router'
import { ChevronDown, ChevronRight, Flame, Shuffle, Star } from 'lucide-react'
import { useMemo, useState } from 'react'
import { Button } from '../../../components/ui/button'
import { cn } from '../../../lib/utils'
import type { Hot100ProblemItem, ProblemDifficultyFilter } from '../api'
import { difficultyLabels } from '../difficulty'
import type { UserProblemStatusItem } from '../problem-status'
import { useHot100Problems } from '../user-practice'
import { DifficultyBadge } from './difficulty-badge'
import { ProblemStatusIcon } from './problem-status-badge'

type StatusFilter = 'all' | 'unsolved' | 'solved'

const difficultyFilterOptions: { value: ProblemDifficultyFilter | 'all'; label: string }[] = [
  { value: 'all', label: '全部难度' },
  { value: 'DIFFICULTY_EASY', label: difficultyLabels.DIFFICULTY_EASY },
  { value: 'DIFFICULTY_MEDIUM', label: difficultyLabels.DIFFICULTY_MEDIUM },
  { value: 'DIFFICULTY_HARD', label: difficultyLabels.DIFFICULTY_HARD },
]

export function Hot100Panel({
  signedIn,
  statusBySlug,
  favoriteSlugs,
  pendingFavoriteSlug,
  onToggleFavorite,
}: {
  signedIn: boolean
  statusBySlug: Map<string, UserProblemStatusItem>
  favoriteSlugs: Set<string>
  pendingFavoriteSlug?: string
  onToggleFavorite: (slug: string, favorited: boolean) => void
}) {
  const navigate = useNavigate()
  const hot100Query = useHot100Problems(true)
  const [difficultyFilter, setDifficultyFilter] = useState<ProblemDifficultyFilter | 'all'>('all')
  const [statusFilter, setStatusFilter] = useState<StatusFilter>('all')
  const [collapsedCategories, setCollapsedCategories] = useState<Record<string, boolean>>({})

  const allItems = useMemo(() => hot100Query.data?.problems ?? [], [hot100Query.data?.problems])

  const { availableCount, solvedCount, groups, pickablePool } = useMemo(() => {
    let available = 0
    let solved = 0
    const categoryOrder: string[] = []
    const byCategory = new Map<string, { items: Hot100ProblemItem[]; total: number; solved: number }>()
    const pool: Hot100ProblemItem[] = []

    for (const item of allItems) {
      const isSolved = signedIn && statusBySlug.get(item.slug)?.status === 'solved'
      if (item.available) available += 1
      if (item.available && isSolved) solved += 1

      const matchesDiff = difficultyFilter === 'all' || item.difficulty === difficultyFilter
      const matchesStatus = !signedIn
        || statusFilter === 'all'
        || (statusFilter === 'solved' ? isSolved : !isSolved)

      if (!matchesDiff || !matchesStatus) continue

      let group = byCategory.get(item.category)
      if (!group) {
        group = { items: [], total: 0, solved: 0 }
        byCategory.set(item.category, group)
        categoryOrder.push(item.category)
      }
      group.items.push(item)
      group.total += 1
      if (isSolved) group.solved += 1
      if (item.available) pool.push(item)
    }

    return {
      availableCount: available,
      solvedCount: solved,
      groups: categoryOrder.map((category) => ({
        category,
        ...byCategory.get(category)!,
      })),
      pickablePool: pool,
    }
  }, [allItems, difficultyFilter, signedIn, statusBySlug, statusFilter])

  function handleRandomHot100() {
    if (pickablePool.length === 0) return
    const unsolved = signedIn
      ? pickablePool.filter((item) => statusBySlug.get(item.slug)?.status !== 'solved')
      : pickablePool
    const candidates = unsolved.length > 0 ? unsolved : pickablePool
    const chosen = candidates[Math.floor(Math.random() * candidates.length)]
    if (chosen) {
      void navigate({ to: '/problems/$slug', params: { slug: chosen.slug } })
    }
  }

  function toggleCategory(category: string) {
    setCollapsedCategories((prev) => ({ ...prev, [category]: !prev[category] }))
  }

  if (hot100Query.isPending) {
    return <p role="status" className="px-5 py-12 text-center text-sm text-muted">正在加载 Hot 100 专题题单…</p>
  }
  if (hot100Query.isError) {
    return (
      <div className="flex flex-col items-center gap-3 px-5 py-12 text-center">
        <p role="alert" className="text-sm text-danger">加载 Hot 100 题单失败，请稍后重试。</p>
        <Button type="button" variant="secondary" size="sm" onClick={() => { void hot100Query.refetch() }}>
          重新加载
        </Button>
      </div>
    )
  }

  const totalTarget = availableCount || allItems.length || 100
  const progressPct = totalTarget > 0 ? Math.min(100, Math.round((solvedCount / totalTarget) * 100)) : 0

  return (
    <div>
      <div className="border-b border-line bg-canvas/60 px-3.5 py-4 sm:px-6">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-2.5">
            <span className="inline-flex size-8 items-center justify-center rounded-lg bg-accent-soft text-accent">
              <Flame className="size-4" aria-hidden="true" />
            </span>
            <div>
              <h2 className="text-sm font-semibold text-ink">Hot 100 经典算法专题</h2>
              <p className="text-xs text-muted">
                按 17 个高频算法专题编排 · 已入库{' '}
                <span className="font-mono text-ink tabular-nums">{availableCount}</span> / {allItems.length} 题
                {signedIn && (
                  <>
                    {' '}· 已通过{' '}
                    <span className="font-mono font-medium text-accent tabular-nums">{solvedCount}</span> 题（{progressPct}%）
                  </>
                )}
              </p>
            </div>
          </div>

          <Button
            type="button"
            variant="secondary"
            size="sm"
            disabled={pickablePool.length === 0}
            onClick={handleRandomHot100}
          >
            <Shuffle className="size-3.5" aria-hidden="true" />
            随机一题
          </Button>
        </div>

        {signedIn && (
          <div className="mt-3 h-1.5 w-full overflow-hidden rounded-full bg-elevated" aria-label={`Hot 100 完成进度 ${progressPct}%`}>
            <div
              className="h-full rounded-full bg-accent transition-all duration-300"
              style={{ width: `${progressPct}%` }}
            />
          </div>
        )}

        <div className="mt-3.5 flex flex-wrap items-center justify-between gap-2">
          <div role="group" aria-label="Hot 100 难度筛选" className="flex flex-wrap items-center gap-1.5">
            {difficultyFilterOptions.map((opt) => (
              <button
                key={opt.value}
                type="button"
                aria-pressed={difficultyFilter === opt.value}
                onClick={() => setDifficultyFilter(opt.value)}
                className={cn(
                  'rounded-md border px-2.5 py-1 text-xs font-medium transition-colors',
                  difficultyFilter === opt.value
                    ? 'border-accent-line bg-accent-soft text-accent'
                    : 'border-line-strong bg-panel text-muted hover:text-ink',
                )}
              >
                {opt.label}
              </button>
            ))}
          </div>

          {signedIn && (
            <div role="group" aria-label="Hot 100 状态筛选" className="flex items-center gap-1.5">
              {([
                { value: 'all', label: '全部状态' },
                { value: 'unsolved', label: '未通过' },
                { value: 'solved', label: '已通过' },
              ] as const).map((opt) => (
                <button
                  key={opt.value}
                  type="button"
                  aria-pressed={statusFilter === opt.value}
                  onClick={() => setStatusFilter(opt.value)}
                  className={cn(
                    'rounded-md border px-2.5 py-1 text-xs font-medium transition-colors',
                    statusFilter === opt.value
                      ? 'border-accent-line bg-accent-soft text-accent'
                      : 'border-line-strong bg-panel text-muted hover:text-ink',
                  )}
                >
                  {opt.label}
                </button>
              ))}
            </div>
          )}
        </div>
      </div>

      {groups.length === 0 ? (
        <p className="px-5 py-12 text-center text-sm text-muted">当前筛选条件下暂无 Hot 100 题目。</p>
      ) : (
        <div className="divide-y divide-line">
          {groups.map((group) => {
            const collapsed = Boolean(collapsedCategories[group.category])
            return (
              <section key={group.category} aria-label={`专题 ${group.category}`}>
                <button
                  type="button"
                  aria-expanded={!collapsed}
                  onClick={() => toggleCategory(group.category)}
                  className="flex w-full items-center justify-between gap-3 bg-elevated/70 px-3.5 py-2.5 text-left transition-colors hover:bg-elevated sm:px-6"
                >
                  <span className="inline-flex items-center gap-2 text-sm font-semibold text-ink">
                    {collapsed ? (
                      <ChevronRight className="size-4 text-muted" aria-hidden="true" />
                    ) : (
                      <ChevronDown className="size-4 text-muted" aria-hidden="true" />
                    )}
                    {group.category}
                  </span>
                  <span className="font-mono text-xs text-muted tabular-nums">
                    {signedIn ? `${group.solved} / ${group.total}` : `${group.total} 题`}
                  </span>
                </button>

                {!collapsed && (
                  <ul className="divide-y divide-line">
                    {group.items.map((item) => {
                      const problemStatus = signedIn ? statusBySlug.get(item.slug) : undefined
                      const isFavorited = signedIn && favoriteSlugs.has(item.slug)
                      return (
                        <li
                          key={item.slug}
                          className="grid grid-cols-[2.25rem_minmax(0,1fr)_auto_auto] items-center gap-x-3 gap-y-1.5 px-3.5 py-3 transition-colors hover:bg-elevated sm:px-6 md:grid-cols-[2.5rem_2rem_minmax(0,1.4fr)_minmax(0,1fr)_5rem_2.25rem]"
                        >
                          <span className="font-mono text-xs text-muted tabular-nums">
                            #{item.rank}
                          </span>
                          <span className="hidden items-center md:flex">
                            {signedIn && problemStatus ? <ProblemStatusIcon item={problemStatus} /> : null}
                          </span>
                          <div className="flex min-w-0 items-center gap-2">
                            {signedIn && problemStatus && (
                              <span className="md:hidden">
                                <ProblemStatusIcon item={problemStatus} />
                              </span>
                            )}
                            {item.available ? (
                              <Link
                                to="/problems/$slug"
                                params={{ slug: item.slug }}
                                className="min-w-0 truncate font-medium text-ink hover:text-accent"
                              >
                                {item.title}
                              </Link>
                            ) : (
                              <span className="inline-flex min-w-0 items-center gap-2 text-muted">
                                <span className="truncate">{item.title}</span>
                                <span className="shrink-0 rounded bg-elevated px-1.5 py-0.5 text-[11px]">未入库</span>
                              </span>
                            )}
                          </div>
                          <div className="hidden min-w-0 flex-wrap gap-1.5 md:flex">
                            {item.tags?.map((tagItem) => (
                              <Link
                                key={tagItem}
                                to="/"
                                search={{ tag: tagItem }}
                                className="rounded-md border border-line-strong px-2 py-0.5 text-xs text-muted hover:border-accent-line hover:text-accent"
                              >
                                {tagItem}
                              </Link>
                            ))}
                          </div>
                          <DifficultyBadge difficulty={item.difficulty} className="justify-self-end" />
                          {signedIn && item.available ? (
                            <button
                              type="button"
                              aria-label={isFavorited ? `取消收藏 ${item.title}` : `收藏 ${item.title}`}
                              aria-pressed={isFavorited}
                              disabled={pendingFavoriteSlug === item.slug}
                              onClick={() => onToggleFavorite(item.slug, isFavorited)}
                              className={cn(
                                'justify-self-end rounded-md p-1 transition-colors',
                                isFavorited ? 'text-warning hover:bg-warning-soft' : 'text-muted hover:bg-elevated hover:text-ink',
                              )}
                            >
                              <Star className={cn('size-4', isFavorited && 'fill-current')} aria-hidden="true" />
                            </button>
                          ) : (
                            <span />
                          )}
                        </li>
                      )
                    })}
                  </ul>
                )}
              </section>
            )
          })}
        </div>
      )}
    </div>
  )
}
