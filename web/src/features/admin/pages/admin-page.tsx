import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useRouter } from '@tanstack/react-router'
import { ArrowUpRight, BookOpen, Plus, ShieldAlert, Sparkles } from 'lucide-react'
import { useState, useSyncExternalStore } from 'react'
import { AppHeader } from '../../../components/app-header'
import { Button } from '../../../components/ui/button'
import { FormAlert } from '../../../components/ui/field'
import { authorizedRequest, currentSessionSubject, subscribeToCrossTabAuth } from '../../auth/session'
import { AuthoringPanel } from '../components/authoring-panel'
import { HackCandidatesPanel } from '../components/hack-candidates-panel'
import { ProblemEditPanel } from '../components/problem-edit-panel'
import { ProblemEditor } from '../components/problem-editor'
import { AdminStatusFilterTabs } from '../components/problem-status-tabs'
import { AdminProblemTable, type AdminProblemList } from '../components/problem-table'
import { loadProblemDraft, saveProblemDraft, type ProblemDraft } from '../problem-draft'
import {
  adminProblemPath,
  adminProblemRestorePath,
  adminStatusFilters,
  describeProblemMutationError,
  requireCurrentProblemSession,
  type AdminProblemStatusFilter,
  type PublishedProblem,
} from '../problem-mutations'

const adminProblemsKey = ['admin', 'problems'] as const

type Editor = 'create' | { slug: string }
type CompletedChange = { action: '发布' | '更新' | '下架' | '上架'; problem: PublishedProblem }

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
  const queryClient = useQueryClient()
  const router = useRouter()
  const [tab, setTab] = useState<'problems' | 'authoring' | 'hack'>('problems')
  const [importedDraft, setImportedDraft] = useState<{ version: number; draft: ProblemDraft }>()

  function handleLoadIntoEditor(draft: ProblemDraft) {
    saveProblemDraft(userId, draft)
    setImportedDraft((prev) => ({ version: (prev?.version ?? 0) + 1, draft }))
    setTab('problems')
  }

  function handleAuthoringPublished() {
    void queryClient.invalidateQueries({ queryKey: adminProblemsKey })
    router.clearCache({ filter: (match) => match.routeId === '/' || match.routeId === '/problems/$slug' })
  }

  return (
    <div className="min-h-dvh">
      <AppHeader />
      <main className="mx-auto max-w-6xl px-5 py-8 sm:px-8 sm:py-12">
        <header className="flex flex-wrap items-center justify-between gap-4">
          <h1 className="text-3xl font-semibold tracking-tight text-ink sm:text-4xl">管理后台</h1>
          <Link to="/" search={{}} className="inline-flex items-center gap-1.5 text-sm text-muted hover:text-ink">
            公开题库<ArrowUpRight className="size-4" aria-hidden="true" />
          </Link>
        </header>

        <nav aria-label="后台导航" className="mt-6 flex items-center gap-1 border-b border-line">
          <Link
            to="/admin"
            aria-current={tab === 'problems' ? 'page' : undefined}
            onClick={() => setTab('problems')}
            className={`-mb-px inline-flex items-center gap-2 border-b-2 px-3 pb-3 pt-2 text-sm font-semibold transition ${
              tab === 'problems'
                ? 'border-accent text-accent'
                : 'border-transparent text-muted hover:text-ink'
            }`}
          >
            <BookOpen className="size-4" aria-hidden="true" /> 题库管理
          </Link>
          <button
            type="button"
            aria-current={tab === 'authoring' ? 'page' : undefined}
            onClick={() => setTab('authoring')}
            className={`-mb-px inline-flex items-center gap-2 border-b-2 px-3 pb-3 pt-2 text-sm font-semibold transition ${
              tab === 'authoring'
                ? 'border-accent text-accent'
                : 'border-transparent text-muted hover:text-ink'
            }`}
          >
            <Sparkles className="size-4" aria-hidden="true" /> AI 自动出题
          </button>
          <button
            type="button"
            aria-current={tab === 'hack' ? 'page' : undefined}
            onClick={() => setTab('hack')}
            className={`-mb-px inline-flex items-center gap-2 border-b-2 px-3 pb-3 pt-2 text-sm font-semibold transition ${
              tab === 'hack'
                ? 'border-accent text-accent'
                : 'border-transparent text-muted hover:text-ink'
            }`}
          >
            <ShieldAlert className="size-4" aria-hidden="true" /> Hack 候选用例
          </button>
        </nav>

        <div className="mt-6">
          {tab === 'problems' ? (
            <ProblemManagement
              key={`${userId ?? 'anon'}-${importedDraft?.version ?? 0}`}
              userId={userId}
              initialDraftOverride={importedDraft?.draft}
            />
          ) : tab === 'authoring' ? (
            <AuthoringPanel
              key={userId}
              userId={userId}
              onLoadIntoEditor={handleLoadIntoEditor}
              onPublished={handleAuthoringPublished}
            />
          ) : (
            <HackCandidatesPanel
              key={userId}
              userId={userId}
              onAdopted={handleAuthoringPublished}
            />
          )}
        </div>
      </main>
    </div>
  )
}

function ProblemManagement({
  userId,
  initialDraftOverride,
}: {
  userId: string | undefined
  initialDraftOverride?: ProblemDraft
}) {
  const queryClient = useQueryClient()
  const router = useRouter()
  const [draft, setDraft] = useState(() => initialDraftOverride ?? loadProblemDraft(userId))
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
  const emptyText = adminStatusFilters.find((item) => item.value === statusFilter)?.emptyText ?? '暂无题目。'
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
          <AdminStatusFilterTabs value={statusFilter} disabled={busy} onChange={selectStatusFilter} />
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
        <AdminProblemTable
          problems={problems.data.problems}
          busy={busy}
          archiveTarget={archiveTarget}
          archivePending={archive.isPending}
          archiveError={archive.isError ? archive.error : undefined}
          restorePending={restore.isPending}
          restoreSlug={restore.variables?.slug}
          onEdit={(slug) => openEditor({ slug })}
          onRestore={(problem) => {
            archive.reset()
            restore.reset()
            setCompleted(undefined)
            setArchiveTarget(undefined)
            restore.mutate(problem)
          }}
          onRequestArchive={(slug) => {
            archive.reset()
            restore.reset()
            setCompleted(undefined)
            setArchiveTarget(slug)
          }}
          onCancelArchive={() => setArchiveTarget(undefined)}
          onConfirmArchive={(problem) => archive.mutate(problem)}
        />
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
