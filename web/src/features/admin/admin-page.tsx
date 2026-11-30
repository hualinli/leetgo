import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useRouter } from '@tanstack/react-router'
import { Archive, ArrowUpRight, BookOpen, Pencil, Plus, RotateCcw } from 'lucide-react'
import { Fragment, useState, useSyncExternalStore } from 'react'
import { Button } from '../../components/ui/button'
import { FormAlert } from '../../components/ui/field'
import { authorizedRequest, currentSessionSubject, subscribeToCrossTabAuth } from '../auth/session'
import { difficultyLabels } from '../problem/difficulty'
import { loadProblemDraft } from './problem-draft'
import { ProblemEditPanel } from './problem-edit-panel'
import { ProblemEditor } from './problem-editor'
import {
  adminProblemPath,
  adminProblemRestorePath,
  describeProblemMutationError,
  requireCurrentProblemSession,
  type AdminProblemStatus,
  type AdminProblemStatusFilter,
  type PublishedProblem,
} from './problem-mutations'

const adminProblemsKey = ['admin', 'problems'] as const

type Editor = 'create' | { slug: string }
type CompletedChange = { action: '发布' | '更新' | '下架' | '上架'; problem: PublishedProblem }

type AdminProblemList = {
  problems?: {
    slug: string
    title: string
    difficulty: keyof typeof difficultyLabels
    tags?: string[]
    no: number
    status: AdminProblemStatus
  }[]
  nextAfterNo?: number
}

const statusFilters: readonly { value: AdminProblemStatusFilter; label: string; emptyText: string }[] = [
  { value: 'all', label: '全部', emptyText: '暂无题目。' },
  { value: 'PROBLEM_STATUS_PUBLISHED', label: '已发布', emptyText: '暂无已发布题目。' },
  { value: 'PROBLEM_STATUS_ARCHIVED', label: '已下架', emptyText: '暂无已下架题目。' },
]

function adminProblemsPath(statusFilter: AdminProblemStatusFilter, afterNo?: number) {
  const params = new URLSearchParams()
  if (statusFilter !== 'all') params.set('status', statusFilter)
  if (afterNo !== undefined) params.set('afterNo', String(afterNo))
  return params.size ? `/v1/admin/problems?${params}` : '/v1/admin/problems'
}

function completedLinkLabel(action: CompletedChange['action']) {
  if (action === '发布') return '查看新题详情'
  if (action === '上架') return '查看公开题目'
  return '查看更新后的题目'
}

export function AdminPage() {
  const userId = useSyncExternalStore(subscribeToCrossTabAuth, currentSessionSubject)

  return (
    <main className="mx-auto max-w-6xl px-5 py-8 sm:px-8 sm:py-12">
      <header className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-3xl font-semibold tracking-tight text-ink sm:text-4xl">管理后台</h1>
        <Link to="/" search={{}} className="inline-flex items-center gap-1.5 text-sm text-muted hover:text-ink">
          公开题库<ArrowUpRight className="size-4" aria-hidden="true" />
        </Link>
      </header>

      <nav aria-label="后台导航" className="mt-6 border-b border-line">
        <Link to="/admin" aria-current="page" className="-mb-px inline-flex items-center gap-2 border-b-2 border-accent px-3 pb-3 pt-2 text-sm font-semibold text-accent">
          <BookOpen className="size-4" aria-hidden="true" /> 题库管理
        </Link>
      </nav>

      <div className="mt-6">
        <ProblemManagement key={userId} userId={userId} />
      </div>
    </main>
  )
}

function ProblemManagement({ userId }: { userId: string | undefined }) {
  const queryClient = useQueryClient()
  const router = useRouter()
  const [draft, setDraft] = useState(() => loadProblemDraft(userId))
  const [editor, setEditor] = useState<Editor | null>(draft ? 'create' : null)
  const [completed, setCompleted] = useState<CompletedChange>()
  const [archiveTarget, setArchiveTarget] = useState<string>()
  const [statusFilter, setStatusFilter] = useState<AdminProblemStatusFilter>('all')
  const [cursors, setCursors] = useState<number[]>([])
  const afterNo = cursors.at(-1)
  const problems = useQuery({
    queryKey: [...adminProblemsKey, userId, statusFilter, afterNo],
    queryFn: ({ signal }) => {
      requireCurrentProblemSession(userId)
      return authorizedRequest<AdminProblemList>(adminProblemsPath(statusFilter, afterNo), { signal })
    },
  })
  const archive = useMutation({
    mutationFn: (problem: PublishedProblem) => {
      requireCurrentProblemSession(userId)
      return authorizedRequest<void>(adminProblemPath(problem.slug), { method: 'DELETE' })
    },
    onSuccess: (_, problem) => {
      setArchiveTarget(undefined)
      finishChange('下架', { ...problem, status: 'PROBLEM_STATUS_ARCHIVED' })
    },
  })
  const restore = useMutation({
    mutationFn: (problem: PublishedProblem) => {
      requireCurrentProblemSession(userId)
      return authorizedRequest<void>(adminProblemRestorePath(problem.slug), { method: 'POST' })
    },
    onSuccess: (_, problem) => {
      setArchiveTarget(undefined)
      finishChange('上架', { ...problem, status: 'PROBLEM_STATUS_PUBLISHED' })
    },
  })
  const busy = archive.isPending || restore.isPending

  function finishChange(action: CompletedChange['action'], problem: PublishedProblem) {
    setCompleted({ action, problem })
    setEditor(null)
    void queryClient.invalidateQueries({ queryKey: adminProblemsKey })
    router.clearCache({ filter: (match) => match.routeId === '/' || match.routeId === '/problems/$slug' })
  }

  function openEditor(next: Editor) {
    setCompleted(undefined)
    setArchiveTarget(undefined)
    archive.reset()
    restore.reset()
    setEditor(next)
  }

  function selectStatusFilter(next: AdminProblemStatusFilter) {
    setStatusFilter(next)
    setCursors([])
    setArchiveTarget(undefined)
    archive.reset()
    restore.reset()
  }

  function goToPage(next: number[]) {
    setArchiveTarget(undefined)
    setCursors(next)
  }

  if (editor === 'create') {
    return (
      <ProblemEditor
        userId={userId}
        initialDraft={draft}
        onClose={(nextDraft) => {
          setDraft(nextDraft)
          setEditor(null)
        }}
        onPublished={(problem) => {
          setDraft(undefined)
          finishChange('发布', { ...problem, status: 'PROBLEM_STATUS_PUBLISHED' })
        }}
      />
    )
  }

  if (editor) {
    return (
      <ProblemEditPanel
        key={editor.slug}
        slug={editor.slug}
        userId={userId}
        onClose={() => {
          setEditor(null)
          void queryClient.invalidateQueries({ queryKey: adminProblemsKey })
        }}
        onUpdated={(problem) => finishChange('更新', problem)}
      />
    )
  }

  const nextAfterNo = problems.data?.nextAfterNo
  const emptyText = statusFilters.find((item) => item.value === statusFilter)?.emptyText ?? '暂无题目。'
  const showPublicLink = completed && (
    completed.action === '发布'
    || completed.action === '上架'
    || (completed.action === '更新' && completed.problem.status !== 'PROBLEM_STATUS_ARCHIVED')
  )

  return (
    <section aria-labelledby="admin-problems-title" className="space-y-5">
      <header className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-4">
          <h2 id="admin-problems-title" className="text-xl font-semibold text-ink">题目列表</h2>
          <div role="tablist" aria-label="按题目状态筛选" className="inline-flex rounded-lg border border-line bg-panel p-1">
            {statusFilters.map((filter) => {
              const selected = statusFilter === filter.value
              return (
                <button
                  key={filter.value}
                  type="button"
                  role="tab"
                  aria-selected={selected}
                  disabled={busy}
                  onClick={() => selectStatusFilter(filter.value)}
                  className={`rounded-md px-3 py-1 text-xs font-medium transition-colors ${
                    selected
                      ? 'bg-accent-soft text-accent'
                      : 'text-muted hover:text-ink'
                  }`}
                >
                  {filter.label}
                </button>
              )
            })}
          </div>
        </div>
        <Button disabled={busy} onClick={() => openEditor('create')}>
          <Plus className="size-4" aria-hidden="true" /> {draft ? '继续编辑草稿' : '新建题目'}
        </Button>
      </header>

      {completed && (
        <div role="status" className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-accent-line bg-accent-soft px-4 py-3 text-sm">
          <span>
            已{completed.action} <span className="font-semibold">{completed.problem.no}. {completed.problem.title}</span>
            {completed.action === '更新' && completed.problem.status === 'PROBLEM_STATUS_ARCHIVED' && (
              <span className="ml-2 text-muted">（当前仍为已下架状态）</span>
            )}
          </span>
          {showPublicLink && (
            <Link to="/problems/$slug" params={{ slug: completed.problem.slug }} className="font-medium text-accent hover:underline">
              {completedLinkLabel(completed.action)}
            </Link>
          )}
        </div>
      )}

      {restore.isError && <FormAlert>{describeProblemMutationError(restore.error, '上架')}</FormAlert>}

      {problems.isError ? (
        <FormAlert>
          题目列表加载失败。
          <Button variant="ghost" size="sm" onClick={() => { void problems.refetch() }}>重试</Button>
        </FormAlert>
      ) : problems.isPending ? (
        <p role="status" className="rounded-xl border border-line bg-panel px-5 py-8 text-sm text-muted">正在加载题目…</p>
      ) : problems.data.problems?.length ? (
        <div className="overflow-x-auto rounded-xl border border-line bg-panel">
          <table aria-label="题目列表" className="w-full min-w-[46rem] text-left text-sm">
            <thead className="border-b border-line bg-elevated text-muted">
              <tr>
                <th scope="col" className="w-20 px-4 py-3 font-medium">题号</th>
                <th scope="col" className="px-4 py-3 font-medium">题目</th>
                <th scope="col" className="w-24 px-4 py-3 font-medium">状态</th>
                <th scope="col" className="w-24 px-4 py-3 font-medium">难度</th>
                <th scope="col" className="w-48 px-4 py-3 font-medium">标签</th>
                <th scope="col" className="w-52 px-4 py-3 text-right font-medium">操作</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-line">
              {problems.data.problems.map((problem) => {
                const isArchived = problem.status === 'PROBLEM_STATUS_ARCHIVED'
                const confirming = archiveTarget === problem.slug
                const confirmationId = `archive-confirmation-${problem.slug}`
                return (
                  <Fragment key={problem.slug}>
                    <tr>
                      <td className="px-4 py-3 font-mono tabular-nums text-muted">{problem.no}</td>
                      <td className="px-4 py-3">
                        {isArchived ? (
                          <span className="font-medium text-ink">{problem.title}</span>
                        ) : (
                          <Link to="/problems/$slug" params={{ slug: problem.slug }} className="font-medium text-ink hover:text-accent">
                            {problem.title}
                          </Link>
                        )}
                        <div className="mt-1 font-mono text-xs text-muted">{problem.slug}</div>
                      </td>
                      <td className="px-4 py-3">
                        <span className={`inline-flex rounded-full px-2 py-0.5 text-xs font-medium ${
                          isArchived
                            ? 'bg-elevated text-muted'
                            : 'bg-accent-soft text-accent'
                        }`}
                        >
                          {isArchived ? '已下架' : '已发布'}
                        </span>
                      </td>
                      <td className="px-4 py-3 text-muted">{difficultyLabels[problem.difficulty]}</td>
                      <td className="px-4 py-3 text-muted">{problem.tags?.join('、') || '—'}</td>
                      <td className="px-4 py-3">
                        <div className="flex justify-end gap-1 whitespace-nowrap">
                          <Button variant="ghost" size="sm" disabled={busy} aria-label={`编辑 ${problem.title}`} onClick={() => openEditor({ slug: problem.slug })}>
                            <Pencil className="size-3.5" aria-hidden="true" /> 编辑
                          </Button>
                          {isArchived ? (
                            <Button
                              variant="ghost"
                              size="sm"
                              className="text-accent hover:bg-accent-soft hover:text-accent"
                              disabled={busy}
                              loading={restore.isPending && restore.variables?.slug === problem.slug}
                              aria-label={`重新上架 ${problem.title}`}
                              onClick={() => {
                                archive.reset()
                                restore.reset()
                                setCompleted(undefined)
                                setArchiveTarget(undefined)
                                restore.mutate(problem)
                              }}
                            >
                              <RotateCcw className="size-3.5" aria-hidden="true" /> 重新上架
                            </Button>
                          ) : (
                            <Button
                              variant="ghost"
                              size="sm"
                              className="text-danger hover:bg-danger-soft hover:text-danger"
                              disabled={busy}
                              aria-label={`下架 ${problem.title}`}
                              aria-expanded={confirming}
                              aria-controls={confirming ? confirmationId : undefined}
                              onClick={() => {
                                archive.reset()
                                restore.reset()
                                setCompleted(undefined)
                                setArchiveTarget(problem.slug)
                              }}
                            >
                              <Archive className="size-3.5" aria-hidden="true" /> 下架
                            </Button>
                          )}
                        </div>
                      </td>
                    </tr>
                    {confirming && (
                      <tr>
                        <td colSpan={6} className="bg-danger-soft px-4 py-4">
                          <section id={confirmationId} aria-label="确认下架" className="space-y-3">
                            <div className="flex flex-wrap items-center justify-between gap-3">
                              <div>
                                <p className="font-semibold">下架「{problem.title}」？</p>
                                <p className="mt-1 text-muted">下架后从公开题库移除，仍可在后台编辑和重新上架，题号和历史版本会保留。</p>
                              </div>
                              <div className="flex gap-2">
                                <Button variant="ghost" size="sm" disabled={archive.isPending} onClick={() => setArchiveTarget(undefined)}>取消</Button>
                                <Button
                                  variant="secondary"
                                  size="sm"
                                  className="border-danger-line text-danger hover:bg-danger-soft"
                                  loading={archive.isPending}
                                  onClick={() => archive.mutate(problem)}
                                >
                                  确认下架
                                </Button>
                              </div>
                            </div>
                            {archive.isError && <FormAlert>{describeProblemMutationError(archive.error, '下架')}</FormAlert>}
                          </section>
                        </td>
                      </tr>
                    )}
                  </Fragment>
                )
              })}
            </tbody>
          </table>
        </div>
      ) : (
        <p className="rounded-xl border border-line bg-panel px-5 py-8 text-sm text-muted">{emptyText}</p>
      )}

      {(afterNo !== undefined || !!nextAfterNo) && (
        <nav aria-label="管理题库分页" className="flex justify-end gap-2">
          <Button variant="secondary" size="sm" disabled={afterNo === undefined || busy} onClick={() => goToPage(cursors.slice(0, -1))}>
            上一页
          </Button>
          <Button variant="secondary" size="sm" disabled={!nextAfterNo || busy} onClick={() => {
            if (nextAfterNo) goToPage([...cursors, nextAfterNo])
          }}>
            下一页
          </Button>
        </nav>
      )}
    </section>
  )
}
