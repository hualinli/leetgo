import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { AlertTriangle, CheckCircle2, FileEdit, Loader2, RefreshCw, Sparkles, Trash2, UploadCloud, XCircle } from 'lucide-react'
import { useState, type FormEvent } from 'react'
import { Button } from '../../../components/ui/button'
import { Field, FormAlert } from '../../../components/ui/field'
import { ProblemMarkdown } from '../../problem/components/markdown'
import { difficultyLabels, difficultyStyles } from '../../problem/difficulty'
import {
  authoringDraftToProblemDraft,
  authoringStageLabels,
  authoringStatusMeta,
  canPublishAuthoringJob,
  createAuthoringJob,
  describeAuthoringError,
  discardAuthoringJob,
  getAuthoringJob,
  isAuthoringJobActive,
  listAuthoringJobs,
  publishAuthoringJob,
  type AuthoringJob,
  type AuthoringJobStatus,
  type ProblemDifficulty,
} from '../authoring'
import { Hot100PresetPanel } from './hot100-preset-panel'
import { problemTextControl } from './problem-content-fields'
import type { ProblemDraft } from '../problem-draft'
import { requireCurrentProblemSession, type PublishedProblem } from '../problem-mutations'

const authoringJobsKey = ['admin', 'authoring', 'jobs'] as const

const statusFilterOptions: readonly { value: string; label: string }[] = [
  { value: 'all', label: '全部' },
  { value: 'ready_for_review', label: '待审核' },
  { value: 'needs_review', label: '需人工复核' },
  { value: 'published', label: '已发布' },
  { value: 'failed', label: '已失败' },
]

export function AuthoringPanel({
  userId,
  onLoadIntoEditor,
  onPublished,
}: {
  userId: string | undefined
  onLoadIntoEditor: (draft: ProblemDraft) => void
  onPublished: (problem: PublishedProblem) => void
}) {
  const queryClient = useQueryClient()
  const [prompt, setPrompt] = useState('')
  const [difficulty, setDifficulty] = useState<ProblemDifficulty>('DIFFICULTY_MEDIUM')
  const [tagsText, setTagsText] = useState('')
  const [extraNotes, setExtraNotes] = useState('')
  const [generationMode, setGenerationMode] = useState<'oneshot' | 'thorough'>('oneshot')
  const [dualMode, setDualMode] = useState(true)
  const [enableMutationTest, setEnableMutationTest] = useState(true)
  const [formError, setFormError] = useState<string>()

  const [createMode, setCreateMode] = useState<'single' | 'hot100'>('single')
  const [statusFilter, setStatusFilter] = useState<string>('all')
  const [selectedJobId, setSelectedJobId] = useState<string>()
  const [slugOverrides, setSlugOverrides] = useState<Record<string, string>>({})
  const [publishedBanner, setPublishedBanner] = useState<PublishedProblem>()

  const jobsQuery = useQuery({
    queryKey: [...authoringJobsKey, userId, statusFilter],
    queryFn: ({ signal }) => {
      requireCurrentProblemSession(userId)
      return listAuthoringJobs(statusFilter, signal)
    },
    refetchInterval: (query) => {
      const list = query.state.data?.jobs ?? []
      return list.some((job) => isAuthoringJobActive(job.status)) ? 3000 : false
    },
  })

  const jobs = jobsQuery.data?.jobs ?? []
  const effectiveSelectedId = selectedJobId && jobs.some((j) => j.id === selectedJobId)
    ? selectedJobId
    : jobs[0]?.id

  const detailQuery = useQuery({
    queryKey: [...authoringJobsKey, 'detail', userId, effectiveSelectedId],
    enabled: !!effectiveSelectedId,
    queryFn: ({ signal }) => {
      requireCurrentProblemSession(userId)
      return getAuthoringJob(effectiveSelectedId!, signal)
    },
    refetchInterval: (query) => {
      const st = query.state.data?.job?.status
      return isAuthoringJobActive(st) ? 3000 : false
    },
  })

  const createMutation = useMutation({
    mutationFn: () => {
      requireCurrentProblemSession(userId)
      const tags = tagsText.split(/[,，]/).map((t) => t.trim()).filter(Boolean)
      return createAuthoringJob({
        prompt: prompt.trim(),
        difficulty,
        tags,
        extraNotes: extraNotes.trim(),
        generationMode,
        dualMode,
        enableMutationTest,
      })
    },
    onSuccess: (res) => {
      setPrompt('')
      setTagsText('')
      setExtraNotes('')
      setFormError(undefined)
      setPublishedBanner(undefined)
      setStatusFilter('all')
      setSelectedJobId(res.job.id)
      void queryClient.invalidateQueries({ queryKey: authoringJobsKey })
    },
  })

  const publishMutation = useMutation({
    mutationFn: ({ id, slug }: { id: string; slug?: string }) => {
      requireCurrentProblemSession(userId)
      return publishAuthoringJob(id, slug)
    },
    onSuccess: (res) => {
      setPublishedBanner(res.problem)
      void queryClient.invalidateQueries({ queryKey: authoringJobsKey })
      onPublished(res.problem)
    },
  })

  const discardMutation = useMutation({
    mutationFn: (id: string) => {
      requireCurrentProblemSession(userId)
      return discardAuthoringJob(id)
    },
    onSuccess: () => {
      setPublishedBanner(undefined)
      void queryClient.invalidateQueries({ queryKey: authoringJobsKey })
    },
  })

  function handleCreate(e: FormEvent) {
    e.preventDefault()
    if (!prompt.trim()) {
      setFormError('请输入题名、知识点或题目想法。')
      return
    }
    setFormError(undefined)
    createMutation.mutate()
  }

  const job: AuthoringJob | undefined = detailQuery.data?.job
  const currentSlugValue = job
    ? (slugOverrides[job.id] ?? job.draft?.slug ?? '')
    : ''

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center gap-2" role="tablist" aria-label="出题模式">
        <button
          type="button"
          role="tab"
          aria-selected={createMode === 'single'}
          onClick={() => setCreateMode('single')}
          className={`rounded-lg px-3.5 py-1.5 text-sm font-medium transition ${
            createMode === 'single'
              ? 'bg-accent text-white'
              : 'border border-line bg-panel text-muted hover:text-ink'
          }`}
        >
          单题自定义生成
        </button>
        <button
          type="button"
          role="tab"
          aria-selected={createMode === 'hot100'}
          onClick={() => setCreateMode('hot100')}
          className={`rounded-lg px-3.5 py-1.5 text-sm font-medium transition ${
            createMode === 'hot100'
              ? 'bg-accent text-white'
              : 'border border-line bg-panel text-muted hover:text-ink'
          }`}
        >
          Hot 100 榜单模板
        </button>
      </div>

      {createMode === 'hot100' ? (
        <Hot100PresetPanel
          userId={userId}
          onSelectJob={(jobId) => {
            setStatusFilter('all')
            setSelectedJobId(jobId)
          }}
        />
      ) : (
      <section aria-labelledby="ai-authoring-create-title" className="rounded-xl border border-line bg-panel p-5 sm:p-6">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h2 id="ai-authoring-create-title" className="flex items-center gap-2 text-lg font-semibold text-ink">
              <Sparkles className="size-4 text-accent" aria-hidden="true" />
              AI 自动出题（ACM 标准输入输出）
            </h2>
            <p className="mt-1 text-xs text-muted">
              后台将自动完成：S1 题面契约 → S2 暴力 + 最优双解 → S3 混合测试数据 → S4 go-judge 对拍生成真值 → S6 独立盲解验证。
            </p>
          </div>
        </div>

        <form onSubmit={handleCreate} className="mt-4 space-y-4">
          <div className="grid gap-4 sm:grid-cols-3">
            <Field label="题名 / 考点需求" htmlFor="authoring-prompt" className="sm:col-span-2">
              <input
                id="authoring-prompt"
                value={prompt}
                onChange={(e) => setPrompt(e.target.value)}
                placeholder="例如：滑动窗口求子数组最小长度 / 带权无向图最短路变体"
                className={problemTextControl}
                maxLength={500}
              />
            </Field>
            <Field label="目标难度" htmlFor="authoring-difficulty">
              <select
                id="authoring-difficulty"
                value={difficulty}
                onChange={(e) => setDifficulty(e.target.value as ProblemDifficulty)}
                className={problemTextControl}
              >
                <option value="DIFFICULTY_EASY">简单</option>
                <option value="DIFFICULTY_MEDIUM">中等</option>
                <option value="DIFFICULTY_HARD">困难</option>
              </select>
            </Field>
          </div>

          <div className="grid gap-4 sm:grid-cols-2">
            <Field label="期望标签（逗号分隔，可选）" htmlFor="authoring-tags">
              <input
                id="authoring-tags"
                value={tagsText}
                onChange={(e) => setTagsText(e.target.value)}
                placeholder="数组，双指针，前缀和"
                className={problemTextControl}
              />
            </Field>
            <Field label="补充要求（可选）" htmlFor="authoring-extra-notes">
              <input
                id="authoring-extra-notes"
                value={extraNotes}
                onChange={(e) => setExtraNotes(e.target.value)}
                placeholder="例如：包含负数与 64 位整数边界，避免多解"
                className={problemTextControl}
                maxLength={2000}
              />
            </Field>
          </div>

          <div className="flex flex-wrap items-center gap-x-5 gap-y-2 rounded-lg border border-line bg-canvas/60 px-3.5 py-2.5 text-xs">
            <label className="inline-flex items-center gap-2 text-ink">
              <span className="font-medium text-muted">生成模式</span>
              <select
                aria-label="生成模式"
                value={generationMode}
                onChange={(e) => setGenerationMode(e.target.value as 'oneshot' | 'thorough')}
                className="rounded-md border border-line-strong bg-panel px-2 py-1 text-xs text-ink"
              >
                <option value="oneshot">One-Shot 经典题（1 次 LLM + 沙箱兜底）</option>
                <option value="thorough">深度多阶段（S1~S6 暴力对拍 + 盲解）</option>
              </select>
            </label>
            <label className="inline-flex cursor-pointer items-center gap-1.5 text-ink">
              <input
                type="checkbox"
                checked={dualMode}
                onChange={(e) => setDualMode(e.target.checked)}
                className="size-3.5 accent-accent"
              />
              <span>ACM + 核心代码双模式（4 路沙箱验证）</span>
            </label>
            <label className="inline-flex cursor-pointer items-center gap-1.5 text-ink">
              <input
                type="checkbox"
                checked={enableMutationTest}
                onChange={(e) => setEnableMutationTest(e.target.checked)}
                className="size-3.5 accent-accent"
              />
              <span>启用错解反测（Mutation Testing）</span>
            </label>
          </div>

          {formError && <FormAlert>{formError}</FormAlert>}
          {createMutation.isError && <FormAlert>{describeAuthoringError(createMutation.error, '创建出题任务')}</FormAlert>}

          <div className="flex items-center justify-end">
            <Button type="submit" disabled={createMutation.isPending}>
              {createMutation.isPending ? (
                <>
                  <Loader2 className="size-4 animate-spin" aria-hidden="true" /> 正在投递…
                </>
              ) : (
                <>
                  <Sparkles className="size-4" aria-hidden="true" /> 开始生成题目
                </>
              )}
            </Button>
          </div>
        </form>
      </section>
      )}

      {publishedBanner && (
        <div role="status" className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-accent-line bg-accent-soft px-4 py-3 text-sm">
          <span>
            已一键发布新题 <span className="font-semibold">{publishedBanner.no}. {publishedBanner.title}</span>（同步写入参考标程）
          </span>
          <Link to="/problems/$slug" params={{ slug: publishedBanner.slug }} className="font-medium text-accent hover:underline">
            查看新题详情
          </Link>
        </div>
      )}

      <div className="grid gap-6 lg:grid-cols-[minmax(0,340px)_minmax(0,1fr)]">
        <section aria-labelledby="ai-authoring-list-title" className="space-y-3">
          <div className="flex items-center justify-between gap-2">
            <h3 id="ai-authoring-list-title" className="text-base font-semibold text-ink">出题任务</h3>
            <Button variant="ghost" size="sm" onClick={() => { void queryClient.invalidateQueries({ queryKey: authoringJobsKey }) }}>
              <RefreshCw className="size-3.5" aria-hidden="true" /> 刷新
            </Button>
          </div>

          <div className="flex flex-wrap gap-1.5" role="tablist" aria-label="出题任务状态筛选">
            {statusFilterOptions.map((opt) => (
              <button
                key={opt.value}
                type="button"
                role="tab"
                aria-selected={statusFilter === opt.value}
                onClick={() => setStatusFilter(opt.value)}
                className={`rounded-full px-2.5 py-1 text-xs font-medium transition ${
                  statusFilter === opt.value
                    ? 'bg-accent text-white'
                    : 'bg-elevated text-muted hover:text-ink'
                }`}
              >
                {opt.label}
              </button>
            ))}
          </div>

          {jobsQuery.isError ? (
            <FormAlert>任务列表加载失败。</FormAlert>
          ) : jobsQuery.isPending ? (
            <p className="rounded-xl border border-line bg-panel p-4 text-sm text-muted">正在加载任务…</p>
          ) : jobs.length === 0 ? (
            <p className="rounded-xl border border-line bg-panel p-4 text-sm text-muted">暂无出题任务。</p>
          ) : (
            <ul className="space-y-2">
              {jobs.map((item) => {
                const meta = authoringStatusMeta[item.status] ?? authoringStatusMeta.queued
                const selected = item.id === effectiveSelectedId
                return (
                  <li key={item.id}>
                    <button
                      type="button"
                      onClick={() => {
                        setSelectedJobId(item.id)
                        publishMutation.reset()
                        discardMutation.reset()
                      }}
                      className={`w-full rounded-xl border p-3.5 text-left transition ${
                        selected
                          ? 'border-accent bg-accent-soft/40'
                          : 'border-line bg-panel hover:border-line-strong'
                      }`}
                    >
                      <div className="flex items-start justify-between gap-2">
                        <span className="line-clamp-1 text-sm font-medium text-ink">
                          {item.draftTitle || item.prompt}
                        </span>
                        <span className={`shrink-0 rounded-full px-2 py-0.5 text-[11px] font-medium ${meta.badgeClass}`}>
                          {meta.label}
                        </span>
                      </div>
                      <p className="mt-1 line-clamp-1 text-xs text-muted">{item.prompt}</p>
                      <div className="mt-2 flex flex-wrap items-center gap-2 text-[11px] text-muted">
                        <span>{authoringStageLabels[item.currentStage ?? ''] ?? item.currentStage ?? '等待中'}</span>
                        {item.s4Passed && <span className="text-accent">S4 通过</span>}
                        {item.s6BlindPassed && <span className="text-accent">S6 盲解 AC</span>}
                      </div>
                    </button>
                  </li>
                )
              })}
            </ul>
          )}
        </section>

        <section aria-labelledby="ai-authoring-detail-title" className="min-w-0">
          {!effectiveSelectedId ? (
            <div className="rounded-xl border border-line bg-panel p-8 text-center text-sm text-muted">
              在上方输入出题需求，或从左侧选择一条任务查看验证报告与草稿预览。
            </div>
          ) : detailQuery.isError ? (
            <FormAlert>任务详情加载失败。</FormAlert>
          ) : detailQuery.isPending || !job ? (
            <div className="rounded-xl border border-line bg-panel p-6 text-sm text-muted">正在加载任务详情…</div>
          ) : (
            <div className="space-y-5 rounded-xl border border-line bg-panel p-5 sm:p-6">
              <header className="flex flex-wrap items-start justify-between gap-3 border-b border-line pb-4">
                <div className="min-w-0 space-y-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <h3 id="ai-authoring-detail-title" className="text-lg font-semibold text-ink">
                      {job.draft?.title || job.prompt}
                    </h3>
                    <StatusPill status={job.status} />
                  </div>
                  <p className="text-xs text-muted">
                    需求：{job.prompt}
                    {job.publishedSlug && (
                      <>
                        {' · '}
                        <Link to="/problems/$slug" params={{ slug: job.publishedSlug }} className="text-accent hover:underline">
                          已发布：{job.publishedSlug}
                        </Link>
                      </>
                    )}
                  </p>
                </div>
                {isAuthoringJobActive(job.status) && (
                  <span className="inline-flex items-center gap-1.5 rounded-full bg-accent-soft px-3 py-1 text-xs font-medium text-accent">
                    <Loader2 className="size-3.5 animate-spin" aria-hidden="true" />
                    {authoringStageLabels[job.currentStage ?? ''] ?? job.currentStage}
                  </span>
                )}
              </header>

              {job.status === 'needs_review' && (
                <div className="rounded-lg border border-warning/40 bg-warning-soft p-3.5 text-sm text-ink">
                  <div className="flex items-center gap-2 font-medium text-warning">
                    <AlertTriangle className="size-4 shrink-0" aria-hidden="true" />
                    S4 双解对拍已通过，但 S6 盲解验证未通过（需人工复核）
                  </div>
                  {job.report?.s6BlindDetail && (
                    <p className="mt-1.5 whitespace-pre-wrap text-xs text-muted">{job.report.s6BlindDetail}</p>
                  )}
                </div>
              )}

              {job.status === 'failed' && job.errorMessage && (
                <FormAlert>
                  出题失败：{job.errorMessage}
                </FormAlert>
              )}

              {job.report && (
                <div className="grid gap-3 sm:grid-cols-3">
                  <div className="rounded-lg border border-line bg-canvas p-3">
                    <div className="flex items-center gap-1.5 text-xs font-medium text-muted">
                      {job.report.s4Passed ? (
                        <CheckCircle2 className="size-4 text-accent" aria-hidden="true" />
                      ) : (
                        <XCircle className="size-4 text-danger" aria-hidden="true" />
                      )}
                      S4 沙箱双解对拍
                    </div>
                    <p className="mt-1 text-sm font-semibold text-ink">
                      {job.report.s4Passed ? '通过' : '未通过'}
                    </p>
                    <p className="mt-0.5 text-xs text-muted">
                      小数据 {job.report.smallCasesMatched ?? 0} 组 · 大数据 {job.report.largeCasesPassed ?? 0} 组 · 最优 {job.report.optimalMaxTimeMs ?? 0} ms
                    </p>
                  </div>

                  <div className="rounded-lg border border-line bg-canvas p-3">
                    <div className="flex items-center gap-1.5 text-xs font-medium text-muted">
                      {job.report.s6BlindPassed ? (
                        <CheckCircle2 className="size-4 text-accent" aria-hidden="true" />
                      ) : (
                        <AlertTriangle className="size-4 text-warning" aria-hidden="true" />
                      )}
                      S6 独立盲解验证
                    </div>
                    <p className="mt-1 text-sm font-semibold text-ink">
                      {job.report.s6BlindPassed ? 'AC 通过' : (job.report.s6BlindVerdict || '未通过')}
                    </p>
                    <p className="mt-0.5 line-clamp-2 text-xs text-muted">
                      {job.report.s6BlindDetail || '等待进入盲解阶段'}
                    </p>
                  </div>

                  <div className="rounded-lg border border-line bg-canvas p-3">
                    <div className="text-xs font-medium text-muted">流水线统计</div>
                    <p className="mt-1 text-sm font-semibold text-ink">
                      修复 {job.report.repairRounds ?? job.repairRounds ?? 0} 轮
                    </p>
                    <p className="mt-0.5 text-xs text-muted">
                      Token {job.report.totalTokens ?? 0} · 用例 {Math.ceil((job.report.totalCaseBytes ?? 0) / 1024)} KiB
                    </p>
                  </div>
                </div>
              )}

              {job.report?.stages && job.report.stages.length > 0 && (
                <details className="rounded-lg border border-line bg-canvas px-3.5 py-2.5">
                  <summary className="cursor-pointer text-xs font-medium text-muted">
                    执行阶段记录（共 {job.report.stages.length} 步）
                  </summary>
                  <ol className="mt-2.5 space-y-1.5 text-xs">
                    {job.report.stages.map((st, idx) => (
                      <li key={`${st.stage}-${idx}`} className="flex flex-wrap items-baseline justify-between gap-2 border-t border-line/60 pt-1.5 first:border-0 first:pt-0">
                        <span className="font-medium text-ink">
                          [R{st.round ?? 0}] {authoringStageLabels[st.stage] ?? st.stage}
                          <span className={`ml-1.5 ${st.status === 'ok' ? 'text-accent' : 'text-danger'}`}>({st.status})</span>
                        </span>
                        <span className="text-muted">{st.durationMs ?? 0} ms</span>
                        {st.detail && <p className="w-full text-muted">{st.detail}</p>}
                      </li>
                    ))}
                  </ol>
                </details>
              )}

              {job.draft && (
                <div className="space-y-4 border-t border-line pt-4">
                  <div className="flex flex-wrap items-center gap-2 text-xs">
                    <span className="rounded-md bg-elevated px-2 py-0.5 font-mono text-ink">{job.draft.slug}</span>
                    {job.draft.difficulty && (
                      <span className={`rounded-full px-2 py-0.5 font-medium ${difficultyStyles[job.draft.difficulty]}`}>
                        {difficultyLabels[job.draft.difficulty]}
                      </span>
                    )}
                    <span className="text-muted">
                      {job.draft.timeLimitMs ?? 2000} ms / {Math.round((job.draft.memoryLimitKb ?? 65536) / 1024)} MB
                    </span>
                    <span className="text-muted">
                      样例 {job.draft.samples?.length ?? 0} · 隐藏 {job.draft.hiddenCases?.length ?? 0} · 边界 {job.draft.edgeCases?.length ?? 0}
                    </span>
                    {(job.draft.tags ?? []).map((tag) => (
                      <span key={tag} className="rounded-full bg-elevated px-2 py-0.5 text-muted">{tag}</span>
                    ))}
                  </div>

                  <div className="rounded-xl border border-line bg-canvas p-4">
                    <ProblemMarkdown content={job.draft.statementMd} />
                  </div>

                  {job.draft.samples && job.draft.samples.length > 0 && (
                    <div className="grid gap-3 sm:grid-cols-2">
                      {job.draft.samples.map((sample, idx) => (
                        <div key={idx} className="rounded-lg border border-line bg-canvas p-3 text-xs">
                          <div className="font-medium text-ink">公开样例 {idx + 1}</div>
                          <div className="mt-2 space-y-1.5">
                            <div>
                              <span className="text-muted">输入：</span>
                              <pre className="mt-0.5 overflow-x-auto rounded bg-panel p-2 font-mono text-ink">{sample.input}</pre>
                            </div>
                            <div>
                              <span className="text-muted">期望输出（沙箱真值）：</span>
                              <pre className="mt-0.5 overflow-x-auto rounded bg-panel p-2 font-mono text-ink">{sample.expectedOutput}</pre>
                            </div>
                          </div>
                        </div>
                      ))}
                    </div>
                  )}

                  <div className="space-y-2">
                    {job.draft.optimalSource && (
                      <details className="rounded-lg border border-line bg-canvas px-3.5 py-2">
                        <summary className="cursor-pointer text-xs font-medium text-muted">
                          参考最优解（{job.draft.optimalLanguage || 'go'}）
                        </summary>
                        <pre className="mt-2 overflow-x-auto text-xs font-mono text-ink">{job.draft.optimalSource}</pre>
                      </details>
                    )}
                    {job.draft.bruteSource && (
                      <details className="rounded-lg border border-line bg-canvas px-3.5 py-2">
                        <summary className="cursor-pointer text-xs font-medium text-muted">
                          参考暴力解（{job.draft.bruteLanguage || 'python'}）
                        </summary>
                        <pre className="mt-2 overflow-x-auto text-xs font-mono text-ink">{job.draft.bruteSource}</pre>
                      </details>
                    )}
                    {job.draft.generatorSource && (
                      <details className="rounded-lg border border-line bg-canvas px-3.5 py-2">
                        <summary className="cursor-pointer text-xs font-medium text-muted">
                          Python 测试数据生成器
                        </summary>
                        <pre className="mt-2 overflow-x-auto text-xs font-mono text-ink">{job.draft.generatorSource}</pre>
                      </details>
                    )}
                  </div>
                </div>
              )}

              {publishMutation.isError && <FormAlert>{describeAuthoringError(publishMutation.error, '一键发布')}</FormAlert>}
              {discardMutation.isError && <FormAlert>{describeAuthoringError(discardMutation.error, '废弃任务')}</FormAlert>}

              <footer className="flex flex-wrap items-end justify-between gap-3 border-t border-line pt-4">
                {canPublishAuthoringJob(job.status) && job.draft ? (
                  <div className="flex flex-wrap items-end gap-2.5">
                    <Field label="发布 Slug（可覆盖）" htmlFor="authoring-publish-slug" className="w-56">
                      <input
                        id="authoring-publish-slug"
                        value={currentSlugValue}
                        onChange={(e) => setSlugOverrides((prev) => ({ ...prev, [job.id]: e.target.value }))}
                        className={`${problemTextControl} font-mono`}
                      />
                    </Field>
                    <Button
                      disabled={publishMutation.isPending || discardMutation.isPending}
                      onClick={() => publishMutation.mutate({ id: job.id, slug: currentSlugValue })}
                    >
                      <UploadCloud className="size-4" aria-hidden="true" />
                      {publishMutation.isPending ? '正在发布…' : '一键发布'}
                    </Button>
                    <Button
                      variant="secondary"
                      disabled={publishMutation.isPending || discardMutation.isPending}
                      onClick={() => onLoadIntoEditor(authoringDraftToProblemDraft(job.draft!))}
                    >
                      <FileEdit className="size-4" aria-hidden="true" /> 载入出题表单微调
                    </Button>
                  </div>
                ) : (
                  <div />
                )}

                {job.status !== 'published' && job.status !== 'discarded' && (
                  <Button
                    variant="ghost"
                    size="sm"
                    disabled={publishMutation.isPending || discardMutation.isPending}
                    onClick={() => discardMutation.mutate(job.id)}
                  >
                    <Trash2 className="size-4" aria-hidden="true" /> 废弃
                  </Button>
                )}
              </footer>
            </div>
          )}
        </section>
      </div>
    </div>
  )
}

function StatusPill({ status }: { status: AuthoringJobStatus }) {
  const meta = authoringStatusMeta[status] ?? authoringStatusMeta.queued
  return (
    <span className={`rounded-full px-2.5 py-0.5 text-xs font-medium ${meta.badgeClass}`}>
      {meta.label}
    </span>
  )
}
