import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { CheckCircle2, Layers, Loader2, RotateCcw, Sparkles } from 'lucide-react'
import { useMemo, useState } from 'react'
import { Button } from '../../../components/ui/button'
import { FormAlert } from '../../../components/ui/field'
import { difficultyLabels, difficultyStyles } from '../../problem/difficulty'
import {
  authoringArchetypeLabels,
  authoringStatusMeta,
  createAuthoringPresetBatch,
  describeAuthoringError,
  isAuthoringJobActive,
  listAuthoringPresets,
  type AuthoringPreset,
  type CreateAuthoringPresetBatchInput,
} from '../authoring'
import { requireCurrentProblemSession } from '../problem-mutations'

const authoringPresetsKey = ['admin', 'authoring', 'presets'] as const
const authoringJobsKey = ['admin', 'authoring', 'jobs'] as const

export function Hot100PresetPanel({
  userId,
  onSelectJob,
}: {
  userId: string | undefined
  onSelectJob: (jobId: string) => void
}) {
  const queryClient = useQueryClient()
  const [category, setCategory] = useState<string>('all')
  const [selectedSlugs, setSelectedSlugs] = useState<Set<string>>(() => new Set())
  const [batchMessage, setBatchMessage] = useState<string>()

  const presetsQuery = useQuery({
    queryKey: [...authoringPresetsKey, userId],
    queryFn: ({ signal }) => {
      requireCurrentProblemSession(userId)
      return listAuthoringPresets(undefined, signal)
    },
    refetchInterval: (query) => {
      const list = query.state.data?.presets ?? []
      return list.some((p) => isAuthoringJobActive(p.latestJobStatus)) ? 4000 : false
    },
  })

  const presets = useMemo(() => presetsQuery.data?.presets ?? [], [presetsQuery.data])

  const categories = useMemo(() => {
    const counts = new Map<string, number>()
    for (const p of presets) {
      counts.set(p.category, (counts.get(p.category) ?? 0) + 1)
    }
    return Array.from(counts.entries())
  }, [presets])

  const stats = useMemo(() => {
    let existing = 0
    let active = 0
    let reviewable = 0
    let failed = 0
    for (const p of presets) {
      if (p.existingProblemSlug) {
        existing++
      } else if (isAuthoringJobActive(p.latestJobStatus)) {
        active++
      } else if (p.latestJobStatus === 'ready_for_review' || p.latestJobStatus === 'needs_review') {
        reviewable++
      } else if (p.latestJobStatus === 'failed' || p.latestJobStatus === 'discarded') {
        failed++
      }
    }
    return { existing, active, reviewable, failed }
  }, [presets])

  const filtered = useMemo(
    () => (category === 'all' ? presets : presets.filter((p) => p.category === category)),
    [presets, category],
  )

  const batchMutation = useMutation({
    mutationFn: (input: CreateAuthoringPresetBatchInput) => {
      requireCurrentProblemSession(userId)
      return createAuthoringPresetBatch(input)
    },
    onSuccess: (res) => {
      const createdCount = res.createdJobs?.length ?? 0
      const skippedCount = res.skippedSlugs?.length ?? 0
      setSelectedSlugs(new Set())
      setBatchMessage(
        createdCount > 0
          ? `已投递 ${createdCount} 道出题任务到后台队列${skippedCount > 0 ? `（自动跳过 ${skippedCount} 道已入库或进行中题目）` : ''}。`
          : `本次未新增任务（跳过 ${skippedCount} 道已入库或进行中题目）。`,
      )
      if (res.createdJobs?.[0]?.id) {
        onSelectJob(res.createdJobs[0].id)
      }
      void queryClient.invalidateQueries({ queryKey: authoringPresetsKey })
      void queryClient.invalidateQueries({ queryKey: authoringJobsKey })
    },
  })

  function toggleSlug(slug: string) {
    setSelectedSlugs((prev) => {
      const next = new Set(prev)
      if (next.has(slug)) next.delete(slug)
      else next.add(slug)
      return next
    })
  }

  return (
    <section aria-labelledby="hot100-preset-title" className="rounded-xl border border-line bg-panel p-5 sm:p-6">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 id="hot100-preset-title" className="flex items-center gap-2 text-lg font-semibold text-ink">
            <Layers className="size-4 text-accent" aria-hidden="true" />
            Hot 100 榜单模板（内嵌 100 题 ACM 专项契约）
          </h2>
          <p className="mt-1 text-xs text-muted">
            已内嵌链表、二叉树、多解排序、数据结构设计与浮点精度规范，自动跳过已入库及进行中的题目。
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2 text-xs">
          <span className="rounded-full bg-accent-soft px-2.5 py-1 font-medium text-accent">
            已入库 {stats.existing}/{presets.length || 100}
          </span>
          {stats.active > 0 && (
            <span className="rounded-full bg-elevated px-2.5 py-1 font-medium text-ink">
              进行中 {stats.active}
            </span>
          )}
          {stats.reviewable > 0 && (
            <span className="rounded-full bg-warning-soft px-2.5 py-1 font-medium text-warning">
              待审核 {stats.reviewable}
            </span>
          )}
          {stats.failed > 0 && (
            <span className="rounded-full bg-danger-soft px-2.5 py-1 font-medium text-danger">
              失败 {stats.failed}
            </span>
          )}
        </div>
      </div>

      <div className="mt-4 flex flex-wrap gap-1.5" role="tablist" aria-label="Hot 100 专题筛选">
        <button
          type="button"
          role="tab"
          aria-selected={category === 'all'}
          onClick={() => setCategory('all')}
          className={`rounded-full px-2.5 py-1 text-xs font-medium transition ${
            category === 'all' ? 'bg-accent text-white' : 'bg-elevated text-muted hover:text-ink'
          }`}
        >
          全部 ({presets.length})
        </button>
        {categories.map(([cat, count]) => (
          <button
            key={cat}
            type="button"
            role="tab"
            aria-selected={category === cat}
            onClick={() => setCategory(cat)}
            className={`rounded-full px-2.5 py-1 text-xs font-medium transition ${
              category === cat ? 'bg-accent text-white' : 'bg-elevated text-muted hover:text-ink'
            }`}
          >
            {cat} ({count})
          </button>
        ))}
      </div>

      <div className="mt-4 flex flex-wrap items-center justify-between gap-2 border-y border-line py-3">
        <div className="flex flex-wrap items-center gap-2">
          <Button
            size="sm"
            disabled={batchMutation.isPending || presets.length === 0}
            onClick={() =>
              batchMutation.mutate(
                category === 'all' ? { all: true } : { category },
              )
            }
          >
            {batchMutation.isPending ? (
              <Loader2 className="size-3.5 animate-spin" aria-hidden="true" />
            ) : (
              <Sparkles className="size-3.5" aria-hidden="true" />
            )}
            {category === 'all' ? '一键生成全部缺失 Hot 100' : `一键生成「${category}」缺失题`}
          </Button>

          {selectedSlugs.size > 0 && (
            <Button
              variant="secondary"
              size="sm"
              disabled={batchMutation.isPending}
              onClick={() => batchMutation.mutate({ slugs: Array.from(selectedSlugs) })}
            >
              投递已勾选 ({selectedSlugs.size})
            </Button>
          )}

          {stats.failed > 0 && (
            <Button
              variant="secondary"
              size="sm"
              disabled={batchMutation.isPending}
              onClick={() => batchMutation.mutate({ retryFailedOnly: true })}
            >
              <RotateCcw className="size-3.5" aria-hidden="true" /> 重试失败项 ({stats.failed})
            </Button>
          )}
        </div>
        {selectedSlugs.size > 0 && (
          <Button variant="ghost" size="sm" onClick={() => setSelectedSlugs(new Set())}>
            清空勾选
          </Button>
        )}
      </div>

      {batchMessage && (
        <div role="status" className="mt-3 rounded-lg border border-accent-line bg-accent-soft px-3.5 py-2.5 text-xs text-ink">
          {batchMessage}
        </div>
      )}
      {batchMutation.isError && (
        <div className="mt-3">
          <FormAlert>{describeAuthoringError(batchMutation.error, '批量投递')}</FormAlert>
        </div>
      )}

      {presetsQuery.isError ? (
        <div className="mt-3"><FormAlert>Hot 100 题单加载失败。</FormAlert></div>
      ) : presetsQuery.isPending ? (
        <p className="mt-3 text-sm text-muted">正在加载 Hot 100 题单…</p>
      ) : (
        <div className="mt-3 max-h-80 overflow-y-auto rounded-lg border border-line bg-canvas">
          <ul className="divide-y divide-line">
            {filtered.map((item) => (
              <PresetRow
                key={item.slug}
                item={item}
                checked={selectedSlugs.has(item.slug)}
                onToggle={() => toggleSlug(item.slug)}
                onSelectJob={onSelectJob}
              />
            ))}
          </ul>
        </div>
      )}
    </section>
  )
}

function PresetRow({
  item,
  checked,
  onToggle,
  onSelectJob,
}: {
  item: AuthoringPreset
  checked: boolean
  onToggle: () => void
  onSelectJob: (jobId: string) => void
}) {
  const statusMeta = item.latestJobStatus ? authoringStatusMeta[item.latestJobStatus] : undefined
  const archetypeLabel = item.archetype && item.archetype !== 'standard'
    ? (authoringArchetypeLabels[item.archetype] ?? item.archetype)
    : undefined

  return (
    <li className="flex flex-wrap items-center justify-between gap-2 px-3 py-2 text-xs hover:bg-panel/60">
      <label className="flex min-w-0 flex-1 cursor-pointer items-center gap-2.5">
        <input
          type="checkbox"
          checked={checked}
          onChange={onToggle}
          aria-label={`选择 ${item.title}`}
          className="size-3.5 rounded border-line-strong text-accent focus:ring-accent"
        />
        <span className="w-7 shrink-0 font-mono text-muted">#{item.rank}</span>
        <span className="truncate font-medium text-ink">{item.title}</span>
        <span className="hidden font-mono text-[11px] text-muted sm:inline">{item.slug}</span>
        {item.difficulty && (
          <span className={`shrink-0 rounded-full px-2 py-0.5 text-[11px] font-medium ${difficultyStyles[item.difficulty]}`}>
            {difficultyLabels[item.difficulty]}
          </span>
        )}
        {archetypeLabel && (
          <span className="shrink-0 rounded-full bg-elevated px-2 py-0.5 text-[11px] text-muted">
            {archetypeLabel}
          </span>
        )}
      </label>

      <div className="flex shrink-0 items-center gap-2">
        {item.existingProblemSlug ? (
          <span className="inline-flex items-center gap-1 rounded-full bg-accent-soft px-2 py-0.5 text-[11px] font-medium text-accent">
            <CheckCircle2 className="size-3" aria-hidden="true" /> 已入库
          </span>
        ) : statusMeta && item.latestJobId ? (
          <button
            type="button"
            onClick={() => onSelectJob(item.latestJobId!)}
            className={`rounded-full px-2 py-0.5 text-[11px] font-medium hover:underline ${statusMeta.badgeClass}`}
          >
            {statusMeta.label}
          </button>
        ) : (
          <span className="text-[11px] text-muted">未生成</span>
        )}
      </div>
    </li>
  )
}
