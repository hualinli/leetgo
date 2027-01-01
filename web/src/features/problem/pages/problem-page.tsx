import { useMutation, useQueryClient } from '@tanstack/react-query'
import { getRouteApi, Link, useNavigate } from '@tanstack/react-router'
import { ChevronLeft, ChevronRight, History, Shuffle, Star } from 'lucide-react'
import { lazy, Suspense, useCallback, useRef, useState, type CSSProperties, type KeyboardEvent, type PointerEvent } from 'react'
import { AppHeader } from '../../../components/app-header'
import { Button } from '../../../components/ui/button'
import { buttonVariants } from '../../../components/ui/button-variants'
import { TabButton } from '../../../components/ui/tabs'
import { cn } from '../../../lib/utils'
import { useSession } from '../../auth/queries'
import { authorizedRequest } from '../../auth/session'
import { pickRandomProblem, type Problem } from '../api'
import { hasAnyCodeDraft } from '../code-draft'
import type { CodeRerunRequest, CodeRestoreRequest, EditorSlot } from '../components/code-editor'
import { ProblemMarkdown } from '../components/markdown'
import { ProblemNotePanel } from '../components/problem-note-panel'
import { ProblemStatusBadge } from '../components/problem-status-badge'
import { ProgressiveHintsPanel } from '../components/progressive-hints-panel'
import type { Language } from '../components/source-editor'
import { SubmissionHistoryPanel } from '../components/submission-history'
import { difficultyLabels } from '../difficulty'
import { invalidatePracticeStats } from '../practice-stats'
import { invalidateProblemStatuses, useProblemStatus } from '../problem-status'
import type { ListSubmissionsResponse, ProblemMode, SubmissionDetail, SubmissionFailedCase } from '../submission'
import { invalidateProblemSubmissions } from '../submission-queries'
import { invalidateRecentProblems, useFavoriteProblems, useToggleFavoriteProblem } from '../user-practice'

const CodeEditor = lazy(() => import('../components/code-editor').then(({ CodeEditor }) => ({ default: CodeEditor })))

type ProblemTab = 'statement' | 'hints' | 'submissions' | 'notes'

const SPLIT_STORAGE_KEY = 'leetgo:problem-split'
const DEFAULT_SPLIT = 40
const MIN_SPLIT = 25
const MAX_SPLIT = 70

function clampSplit(value: number) {
  return Math.min(MAX_SPLIT, Math.max(MIN_SPLIT, Math.round(value)))
}

function readStoredSplit() {
  try {
    const raw = window.localStorage.getItem(SPLIT_STORAGE_KEY)
    if (!raw) return DEFAULT_SPLIT
    const parsed = Number(raw)
    return Number.isFinite(parsed) ? clampSplit(parsed) : DEFAULT_SPLIT
  } catch {
    return DEFAULT_SPLIT
  }
}

function saveStoredSplit(value: number) {
  try {
    window.localStorage.setItem(SPLIT_STORAGE_KEY, String(clampSplit(value)))
  } catch {
    // 忽略无痕模式或受限环境下的存储异常。
  }
}

const problemRouteApi = getRouteApi('/problems/$slug')

export function ProblemRoute() {
  return <ProblemPage problem={problemRouteApi.useLoaderData()} />
}

export function ProblemPage({ problem }: { problem: Problem }) {
  const session = useSession()
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  const accountId = session.data?.id
  const [editorIdentity, setEditorIdentity] = useState({ accountId, revision: 0 })
  const [dirtySlots, setDirtySlots] = useState<Partial<Record<EditorSlot, boolean>>>({})
  const [restoreRequest, setRestoreRequest] = useState<CodeRestoreRequest | null>(null)
  const [rerunRequest, setRerunRequest] = useState<CodeRerunRequest | null>(null)
  const restoreCounterRef = useRef(0)
  const rerunCounterRef = useRef(0)
  const codeSnapshotRef = useRef<{ mode: ProblemMode; language: Language; source: string }>({
    mode: 'stdin_stdout',
    language: 'python',
    source: '',
  })
  const handleActiveCodeChange = useCallback((snap: { mode: ProblemMode; language: Language; source: string }) => {
    codeSnapshotRef.current = snap
  }, [])
  const [previousSlug, setPreviousSlug] = useState(problem.slug)
  if (previousSlug !== problem.slug) {
    setPreviousSlug(problem.slug)
    setRestoreRequest(null)
    setRerunRequest(null)
    setDirtySlots({})
  }
  if (editorIdentity.accountId !== accountId) {
    // 保留访客登录时的草稿，切换离开已登录账号时清理其编辑状态。
    const switchedAccount = Boolean(editorIdentity.accountId)
    setEditorIdentity({ accountId, revision: editorIdentity.revision + (switchedAccount ? 1 : 0) })
    if (switchedAccount) {
      setRestoreRequest(null)
      setRerunRequest(null)
      setDirtySlots({})
    }
  }
  const handleDirtySlotsChange = useCallback((next: Partial<Record<EditorSlot, boolean>>) => {
    setDirtySlots((prev) => (
      prev['stdin_stdout:python'] === next['stdin_stdout:python']
      && prev['stdin_stdout:go'] === next['stdin_stdout:go']
      && prev['function:python'] === next['function:python']
      && prev['function:go'] === next['function:go']
        ? prev
        : next
    ))
  }, [])
  function handleRestoreSubmission(mode: ProblemMode, language: Language, source: string) {
    restoreCounterRef.current += 1
    setRestoreRequest({ token: restoreCounterRef.current, mode, language, source })
  }
  function handleRerunFailedCase(failedCase: SubmissionFailedCase) {
    rerunCounterRef.current += 1
    setRerunRequest({ token: rerunCounterRef.current, failedCase })
  }
  const tabKey = `${problem.slug}:${accountId ?? ''}`
  const [selectedTabState, setSelectedTabState] = useState<{ key: string; tab: ProblemTab; notesOpened?: boolean }>({
    key: tabKey,
    tab: 'statement',
  })
  const activeTab: ProblemTab = selectedTabState.key === tabKey ? selectedTabState.tab : 'statement'
  const statusQuery = useProblemStatus(problem.slug, accountId)
  const problemStatus = accountId ? statusQuery.data : undefined
  const favoritesQuery = useFavoriteProblems(accountId)
  const toggleFavorite = useToggleFavoriteProblem(accountId)
  const isFavorited = Boolean(accountId && favoritesQuery.data?.problems?.some((p) => p.slug === problem.slug))
  const [resumeDismissedKey, setResumeDismissedKey] = useState<string>('')
  const hasLocalDraft = Boolean(accountId && hasAnyCodeDraft(accountId, problem.slug))
  const showResumeFromHistory = Boolean(
    accountId && problemStatus && !hasLocalDraft && resumeDismissedKey !== tabKey,
  )
  const loadLatestSubmission = useMutation({
    mutationFn: async () => {
      const list = await authorizedRequest<ListSubmissionsResponse>(
        `/v1/submissions?slug=${encodeURIComponent(problem.slug)}`,
      )
      const latest = list.submissions?.[0]
      if (!latest) throw new Error('暂无历史提交可载入。')
      return authorizedRequest<SubmissionDetail>(`/v1/submissions/${encodeURIComponent(latest.id)}`)
    },
    onSuccess: (detail) => {
      const mode: ProblemMode = detail.mode === 'function' ? 'function' : 'stdin_stdout'
      const lang: Language = detail.language === 'go' ? 'go' : 'python'
      if (detail.source !== undefined) {
        handleRestoreSubmission(mode, lang, detail.source)
        setResumeDismissedKey(tabKey)
      }
    },
  })
  const supportedModes: ProblemMode[] = problem.modes?.length ? problem.modes : ['stdin_stdout']
  const sampleCount = problem.samples?.length ?? 0
  const modeLabel = supportedModes.includes('function') ? '核心代码 / ACM' : '标准输入输出'
  const [split, setSplit] = useState(readStoredSplit)
  const [dragging, setDragging] = useState(false)
  const [randomBusy, setRandomBusy] = useState(false)
  const splitContainerRef = useRef<HTMLDivElement>(null)
  const dragLatestRef = useRef(split)

  async function handleRandomNext() {
    setRandomBusy(true)
    try {
      const picked = await pickRandomProblem({
        excludeSolved: Boolean(accountId),
        excludeSlug: problem.slug,
        signedIn: Boolean(accountId),
      })
      void navigate({ to: '/problems/$slug', params: { slug: picked.slug } })
    } finally {
      setRandomBusy(false)
    }
  }

  function openLogin() {
    void navigate({ to: '.', search: (previous) => ({ ...previous, login: true }), replace: true, resetScroll: false })
  }

  function selectTab(tab: ProblemTab) {
    setSelectedTabState({
      key: tabKey,
      tab,
      notesOpened: tab === 'notes' || (selectedTabState.key === tabKey && selectedTabState.notesOpened),
    })
  }

  function updateSplit(next: number, persist: boolean) {
    const clamped = clampSplit(next)
    dragLatestRef.current = clamped
    setSplit(clamped)
    if (persist) saveStoredSplit(clamped)
  }

  function handleSeparatorPointerDown(event: PointerEvent<HTMLDivElement>) {
    if (event.button !== 0) return
    event.preventDefault()
    event.currentTarget.setPointerCapture?.(event.pointerId)
    dragLatestRef.current = split
    setDragging(true)
  }

  function handleSeparatorPointerMove(event: PointerEvent<HTMLDivElement>) {
    if (!dragging || !splitContainerRef.current) return
    const rect = splitContainerRef.current.getBoundingClientRect()
    if (rect.width <= 0) return
    const ratio = ((event.clientX - rect.left) / rect.width) * 100
    updateSplit(ratio, false)
  }

  function finishSeparatorDrag(event: PointerEvent<HTMLDivElement>) {
    if (!dragging) return
    event.currentTarget.releasePointerCapture?.(event.pointerId)
    setDragging(false)
    saveStoredSplit(dragLatestRef.current)
  }

  function handleSeparatorKeyDown(event: KeyboardEvent<HTMLDivElement>) {
    if (event.key === 'ArrowLeft') {
      event.preventDefault()
      updateSplit(split - 2, true)
    } else if (event.key === 'ArrowRight') {
      event.preventDefault()
      updateSplit(split + 2, true)
    } else if (event.key === 'Home') {
      event.preventDefault()
      updateSplit(MIN_SPLIT, true)
    } else if (event.key === 'End') {
      event.preventDefault()
      updateSplit(MAX_SPLIT, true)
    }
  }

  return (
    <div className="flex min-h-dvh flex-col lg:h-dvh lg:min-h-[36rem]">
      <AppHeader
        compact
        actions={(
          <div className="flex items-center gap-1">
            {problem.prevSlug ? (
              <Link
                to="/problems/$slug"
                params={{ slug: problem.prevSlug }}
                aria-label="上一题"
                className={buttonVariants({ variant: 'ghost', size: 'sm' })}
              >
                <ChevronLeft className="size-4" aria-hidden="true" />
                <span className="hidden sm:inline">上一题</span>
              </Link>
            ) : (
              <span
                aria-disabled="true"
                className={cn(buttonVariants({ variant: 'ghost', size: 'sm' }), 'pointer-events-none opacity-40')}
              >
                <ChevronLeft className="size-4" aria-hidden="true" />
                <span className="hidden sm:inline">上一题</span>
              </span>
            )}
            {problem.nextSlug ? (
              <Link
                to="/problems/$slug"
                params={{ slug: problem.nextSlug }}
                aria-label="下一题"
                className={buttonVariants({ variant: 'ghost', size: 'sm' })}
              >
                <span className="hidden sm:inline">下一题</span>
                <ChevronRight className="size-4" aria-hidden="true" />
              </Link>
            ) : (
              <span
                aria-disabled="true"
                className={cn(buttonVariants({ variant: 'ghost', size: 'sm' }), 'pointer-events-none opacity-40')}
              >
                <span className="hidden sm:inline">下一题</span>
                <ChevronRight className="size-4" aria-hidden="true" />
              </span>
            )}
            <Button
              type="button"
              variant="ghost"
              size="sm"
              aria-label="随机一题"
              disabled={randomBusy}
              onClick={() => { void handleRandomNext() }}
            >
              <Shuffle className="size-3.5" aria-hidden="true" />
              <span className="hidden md:inline">随机</span>
            </Button>
            <a href="#problem-editor" className={buttonVariants({ variant: 'ghost', size: 'sm', className: 'lg:hidden' })}>
              写代码
            </a>
          </div>
        )}
      />
      <main className="mx-auto flex min-h-0 w-full max-w-[96rem] flex-1 flex-col px-4 py-4 sm:px-6 lg:px-8 lg:py-4">
        <div
          ref={splitContainerRef}
          style={{ '--problem-split': `${split}%` } as CSSProperties}
          className={cn(
            'grid min-h-0 flex-1 gap-4 lg:grid-cols-[minmax(0,var(--problem-split))_0.75rem_minmax(0,1fr)] lg:grid-rows-[minmax(0,1fr)] lg:gap-0',
            dragging && 'select-none',
          )}
        >
        <article
          aria-labelledby="problem-title"
          tabIndex={0}
          className="min-h-0 min-w-0 rounded-2xl border border-line bg-panel lg:overflow-y-auto"
        >
          <header className="border-b border-line px-5 py-6 sm:px-7">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div className="flex flex-wrap items-center gap-3">
                <h1 id="problem-title" className="text-2xl font-semibold tracking-tight text-ink sm:text-3xl">
                  {problem.title}
                </h1>
                {problemStatus && <ProblemStatusBadge item={problemStatus} />}
              </div>
              {accountId && (
                <Button
                  type="button"
                  variant="secondary"
                  size="sm"
                  aria-pressed={isFavorited}
                  disabled={toggleFavorite.isPending}
                  onClick={() => toggleFavorite.mutate({ slug: problem.slug, favorited: isFavorited })}
                >
                  <Star className={cn('size-4', isFavorited && 'fill-warning text-warning')} aria-hidden="true" />
                  {isFavorited ? '已收藏' : '收藏'}
                </Button>
              )}
            </div>
            <dl className="mt-4 flex flex-wrap gap-x-5 gap-y-2 text-sm text-muted">
              <div className="flex gap-2"><dt>题号</dt><dd>{problem.no}</dd></div>
              <div className="flex gap-2"><dt>模式</dt><dd>{modeLabel}</dd></div>
              <div className="flex gap-2"><dt>难度</dt><dd className="text-accent">{difficultyLabels[problem.difficulty]}</dd></div>
              <div className="flex gap-2"><dt>时间限制</dt><dd>{problem.timeLimitMs} ms</dd></div>
              <div className="flex gap-2"><dt>内存限制</dt><dd>{problem.memoryLimitKb} KB</dd></div>
            </dl>
            {showResumeFromHistory && (
              <div className="mt-4 flex flex-wrap items-center justify-between gap-2 rounded-lg border border-line bg-canvas px-3.5 py-2.5 text-xs">
                <span className="inline-flex items-center gap-1.5 text-muted">
                  <History className="size-3.5 text-accent" aria-hidden="true" />
                  本机暂无草稿，可从历史提交继续做题
                </span>
                <div className="flex flex-wrap items-center gap-2">
                  <Button
                    type="button"
                    variant="secondary"
                    size="sm"
                    disabled={loadLatestSubmission.isPending}
                    onClick={() => loadLatestSubmission.mutate()}
                  >
                    {loadLatestSubmission.isPending ? '正在载入…' : '载入最近提交'}
                  </Button>
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    onClick={() => selectTab('submissions')}
                  >
                    选择历史提交
                  </Button>
                </div>
              </div>
            )}
          </header>

          <div role="tablist" aria-label="题目面板" className="flex flex-wrap items-center gap-1 border-b border-line bg-panel px-5 py-2.5 sm:px-7">
            <TabButton
              id="problem-view-statement"
              panelId="problem-panel-statement"
              selected={activeTab === 'statement'}
              onClick={() => selectTab('statement')}
            >
              题目描述
            </TabButton>
            <TabButton
              id="problem-view-hints"
              panelId="problem-panel-hints"
              selected={activeTab === 'hints'}
              onClick={() => selectTab('hints')}
            >
              渐进提示
            </TabButton>
            <TabButton
              id="problem-view-submissions"
              panelId="problem-panel-submissions"
              selected={activeTab === 'submissions'}
              onClick={() => selectTab('submissions')}
            >
              提交记录
            </TabButton>
            <TabButton
              id="problem-view-notes"
              panelId="problem-panel-notes"
              selected={activeTab === 'notes'}
              onClick={() => selectTab('notes')}
            >
              个人笔记
            </TabButton>
          </div>

          {activeTab === 'hints' ? (
            <div role="tabpanel" id="problem-panel-hints" aria-labelledby="problem-view-hints">
              <ProgressiveHintsPanel
                key={tabKey}
                slug={problem.slug}
                accountId={accountId}
                getCodeSnapshot={() => codeSnapshotRef.current}
                onLoginRequired={openLogin}
              />
            </div>
          ) : activeTab === 'submissions' ? (
            <div role="tabpanel" id="problem-panel-submissions" aria-labelledby="problem-view-submissions">
              <SubmissionHistoryPanel
                key={tabKey}
                slug={problem.slug}
                accountId={accountId}
                supportedModes={supportedModes}
                dirtySlots={dirtySlots}
                onRestoreSubmission={handleRestoreSubmission}
                onRerunFailedCase={handleRerunFailedCase}
                onLoginRequired={openLogin}
              />
            </div>
          ) : activeTab === 'statement' ? (
            <div
              role="tabpanel"
              id="problem-panel-statement"
              aria-labelledby="problem-view-statement"
              className="space-y-7 px-5 py-6 sm:px-7"
            >
              <ProblemMarkdown content={problem.statementMd} />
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
          ) : null}
          {/* 首次打开后保留笔记面板，切换标签时继续自动保存。 */}
          {selectedTabState.key === tabKey && selectedTabState.notesOpened && (
            <div hidden={activeTab !== 'notes'} role="tabpanel" id="problem-panel-notes" aria-labelledby="problem-view-notes">
              <ProblemNotePanel
                key={tabKey}
                slug={problem.slug}
                accountId={accountId}
                onLoginRequired={openLogin}
              />
            </div>
          )}
        </article>
        <div
          role="separator"
          tabIndex={0}
          aria-orientation="vertical"
          aria-label="调整题目与编辑器宽度"
          aria-valuemin={MIN_SPLIT}
          aria-valuemax={MAX_SPLIT}
          aria-valuenow={split}
          onPointerDown={handleSeparatorPointerDown}
          onPointerMove={handleSeparatorPointerMove}
          onPointerUp={finishSeparatorDrag}
          onPointerCancel={finishSeparatorDrag}
          onKeyDown={handleSeparatorKeyDown}
          className="group hidden cursor-col-resize items-center justify-center lg:flex"
        >
          <span
            aria-hidden="true"
            className={cn(
              'h-10 w-1 rounded-full transition-colors',
              dragging ? 'bg-accent' : 'bg-line-strong group-hover:bg-accent',
            )}
          />
        </div>
        <div id="problem-editor" tabIndex={-1} className="min-h-0 min-w-0 scroll-mt-4">
          <Suspense fallback={<p role="status" className="rounded-2xl border border-line bg-panel p-5 text-sm text-muted">正在加载代码编辑器…</p>}>
            <CodeEditor
              key={`${problem.slug}/${editorIdentity.revision}`}
              slug={problem.slug}
              modes={supportedModes}
              accountId={accountId}
              defaultSource={problem.templates?.python}
              goSource={problem.templates?.go}
              sampleCount={sampleCount}
              samples={problem.samples}
              signedIn={Boolean(accountId)}
              restoreRequest={restoreRequest}
              rerunRequest={rerunRequest}
              onDirtySlotsChange={handleDirtySlotsChange}
              onActiveCodeChange={handleActiveCodeChange}
              onLoginRequired={openLogin}
              onSubmissionCreated={() => {
                void invalidateProblemSubmissions(queryClient)
                void invalidateRecentProblems(queryClient)
              }}
              onSubmissionJudged={(receipt) => {
                if (receipt.state === 'judged') void invalidateProblemStatuses(queryClient)
                void invalidateProblemSubmissions(queryClient)
                void invalidateRecentProblems(queryClient)
                void invalidatePracticeStats(queryClient)
              }}
            />
          </Suspense>
        </div>
        </div>
      </main>
    </div>
  )
}

function SampleBlock({ label, value }: { label: string; value?: string }) {
  return (
    <div className="min-w-0 rounded-lg border border-line bg-canvas p-3">
      <h3 className="text-xs font-medium text-muted">{label}</h3>
      <pre className="mt-2 overflow-x-auto font-mono text-sm text-ink">{value || '（空）'}</pre>
    </div>
  )
}
