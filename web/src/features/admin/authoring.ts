import { ApiError } from '../../lib/http'
import { authorizedRequest } from '../auth/session'
import type { difficultyLabels } from '../problem/difficulty'
import { newProblemDraft, type ProblemDraft } from './problem-draft'
import type { PublishedProblem } from './problem-mutations'

export type ProblemDifficulty = keyof typeof difficultyLabels
export type ProblemSample = { input?: string; expectedOutput?: string }

export type AuthoringJobStatus =
  | 'queued'
  | 'running'
  | 'ready_for_review'
  | 'needs_review'
  | 'published'
  | 'failed'
  | 'discarded'

export type AuthoringStageLog = {
  stage: string
  round?: number
  status: string
  durationMs?: number
  detail?: string
}

export type AuthoringReport = {
  s4Passed?: boolean
  smallCasesMatched?: number
  largeCasesPassed?: number
  optimalMaxTimeMs?: number
  totalCaseBytes?: number
  s6BlindPassed?: boolean
  s6BlindVerdict?: string
  s6BlindDetail?: string
  repairRounds?: number
  totalTokens?: number
  totalDurationMs?: number
  stages?: AuthoringStageLog[]
  generationMode?: string
  dualModeVerified?: boolean
  mutationTotal?: number
  mutationKilled?: number
  mutationDetail?: string
}

export type AuthoringDraft = {
  slug: string
  title: string
  difficulty?: ProblemDifficulty
  tags?: string[]
  statementMd: string
  timeLimitMs?: number
  memoryLimitKb?: number
  samples?: ProblemSample[]
  hiddenCases?: ProblemSample[]
  edgeCases?: ProblemSample[]
  optimalLanguage?: string
  optimalSource?: string
  bruteLanguage?: string
  bruteSource?: string
  generatorSource?: string
  contractJson?: string
  modes?: string[]
  templates?: Record<string, string>
  drivers?: Record<string, string>
  optimalPythonSource?: string
  hints?: Record<string, string>
}

export type AuthoringJobSummary = {
  id: string
  prompt: string
  difficulty?: ProblemDifficulty
  tags?: string[]
  status: AuthoringJobStatus
  currentStage?: string
  repairRounds?: number
  draftSlug?: string
  draftTitle?: string
  publishedSlug?: string
  s4Passed?: boolean
  s6BlindPassed?: boolean
  errorMessage?: string
  createdAt?: string
  updatedAt?: string
  finishedAt?: string
}

export type AuthoringJob = {
  id: string
  createdBy?: string
  prompt: string
  difficulty?: ProblemDifficulty
  tags?: string[]
  extraNotes?: string
  status: AuthoringJobStatus
  currentStage?: string
  repairRounds?: number
  draft?: AuthoringDraft
  report?: AuthoringReport
  errorMessage?: string
  publishedProblemId?: string
  publishedSlug?: string
  createdAt?: string
  updatedAt?: string
  finishedAt?: string
}

export type CreateAuthoringJobInput = {
  prompt: string
  difficulty: ProblemDifficulty
  tags: string[]
  extraNotes: string
  generationMode?: 'oneshot' | 'thorough'
  dualMode?: boolean
  enableMutationTest?: boolean
}

export type PublishAuthoringJobResponse = {
  job: AuthoringJob
  problem: PublishedProblem
}

export type AuthoringPreset = {
  rank: number
  slug: string
  title: string
  category: string
  difficulty?: ProblemDifficulty
  tags?: string[]
  archetype?: string
  prompt: string
  extraNotes?: string
  existingProblemSlug?: string
  latestJobId?: string
  latestJobStatus?: AuthoringJobStatus
}

export type CreateAuthoringPresetBatchInput = {
  slugs?: string[]
  category?: string
  all?: boolean
  includeExisting?: boolean
  retryFailedOnly?: boolean
  generationMode?: 'oneshot' | 'thorough'
  dualMode?: boolean
  enableMutationTest?: boolean
}

export type CreateAuthoringPresetBatchResponse = {
  createdJobs?: AuthoringJobSummary[]
  skippedSlugs?: string[]
}

export const authoringArchetypeLabels: Record<string, string> = {
  standard: '标准',
  linked_list: '链表',
  tree: '树',
  design: '设计',
  multi_answer: '多解排序',
  float: '浮点',
}

export const authoringStatusMeta: Record<AuthoringJobStatus, { label: string; badgeClass: string }> = {
  queued: { label: '排队中', badgeClass: 'bg-elevated text-muted' },
  running: { label: '生成中', badgeClass: 'bg-accent-soft text-accent' },
  ready_for_review: { label: '待审核', badgeClass: 'bg-accent-soft text-accent' },
  needs_review: { label: '需人工复核', badgeClass: 'bg-warning-soft text-warning' },
  published: { label: '已发布', badgeClass: 'bg-accent-soft text-accent' },
  failed: { label: '已失败', badgeClass: 'bg-danger-soft text-danger' },
  discarded: { label: '已废弃', badgeClass: 'bg-elevated text-muted' },
}

export const authoringStageLabels: Record<string, string> = {
  queued: '等待调度',
  s0_oneshot: 'One-Shot 一次性出题',
  s1_contract: 'S1 题面与契约',
  s2_solutions: 'S2 暴力 + 最优双解',
  s3_cases: 'S3 混合测试数据',
  s4_verify: 'S4 沙箱对拍与模板验证',
  s5_mutation: 'S5 错解反测（Mutation）',
  s6_blind_solve: 'S6 独立盲解验证',
  prepare_repair: '触发回环修复',
  repairing: '回环修复中',
  done: '已完成',
}

export function isAuthoringJobActive(status: AuthoringJobStatus | undefined) {
  return status === 'queued' || status === 'running'
}

export function canPublishAuthoringJob(status: AuthoringJobStatus | undefined) {
  return status === 'ready_for_review' || status === 'needs_review'
}

export function listAuthoringJobs(status?: string, signal?: AbortSignal) {
  const params = new URLSearchParams()
  if (status && status !== 'all') params.set('status', status)
  params.set('limit', '30')
  return authorizedRequest<{ jobs?: AuthoringJobSummary[] }>(`/v1/admin/authoring/jobs?${params}`, { signal })
}

export function getAuthoringJob(id: string, signal?: AbortSignal) {
  return authorizedRequest<{ job: AuthoringJob }>(`/v1/admin/authoring/jobs/${encodeURIComponent(id)}`, { signal })
}

export function createAuthoringJob(input: CreateAuthoringJobInput) {
  return authorizedRequest<{ job: AuthoringJob }>('/v1/admin/authoring/jobs', {
    method: 'POST',
    body: input,
  })
}

export function publishAuthoringJob(id: string, slug?: string) {
  return authorizedRequest<PublishAuthoringJobResponse>(
    `/v1/admin/authoring/jobs/${encodeURIComponent(id)}/publish`,
    {
      method: 'POST',
      body: slug?.trim() ? { slug: slug.trim() } : {},
    },
  )
}

export function discardAuthoringJob(id: string) {
  return authorizedRequest<{ job: AuthoringJob }>(
    `/v1/admin/authoring/jobs/${encodeURIComponent(id)}/discard`,
    {
      method: 'POST',
      body: {},
    },
  )
}

export function listAuthoringPresets(category?: string, signal?: AbortSignal) {
  const params = new URLSearchParams()
  if (category && category !== 'all') params.set('category', category)
  const suffix = params.size ? `?${params}` : ''
  return authorizedRequest<{ presets?: AuthoringPreset[] }>(`/v1/admin/authoring/presets${suffix}`, { signal })
}

export function createAuthoringPresetBatch(input: CreateAuthoringPresetBatchInput) {
  return authorizedRequest<CreateAuthoringPresetBatchResponse>('/v1/admin/authoring/presets/batch', {
    method: 'POST',
    body: input,
  })
}

export function authoringDraftToProblemDraft(draft: AuthoringDraft): ProblemDraft {
  const difficulty = draft.difficulty && draft.difficulty !== 'DIFFICULTY_UNSPECIFIED'
    ? draft.difficulty
    : 'DIFFICULTY_MEDIUM'
  return {
    ...newProblemDraft,
    title: draft.title ?? '',
    slug: draft.slug ?? '',
    enableFunctionMode: false,
    difficulty,
    tags: (draft.tags ?? []).join('，'),
    statementMd: draft.statementMd ?? '',
    timeLimitMs: String(draft.timeLimitMs ?? 2000),
    memoryLimitKb: String(draft.memoryLimitKb ?? 65536),
    samples: draft.samples?.length
      ? draft.samples.map((s) => ({ input: s.input ?? '', expectedOutput: s.expectedOutput ?? '' }))
      : [{ input: '', expectedOutput: '' }],
    hiddenCases: (draft.hiddenCases ?? []).map((s) => ({ input: s.input ?? '', expectedOutput: s.expectedOutput ?? '' })),
    edgeCases: (draft.edgeCases ?? []).map((s) => ({ input: s.input ?? '', expectedOutput: s.expectedOutput ?? '' })),
  }
}

export function describeAuthoringError(error: unknown, action: string): string {
  if (error instanceof ApiError) {
    if (error.status === 401) return `登录已失效，请重新登录后再${action}。`
    if (error.status === 403) return `当前账号无权执行${action}。`
    if (error.status === 409) return 'Slug 已被占用，请修改 Slug 后重试。'
    if (error.status === 400) return error.message || `${action}参数无效，请检查后重试。`
  }
  return error instanceof Error ? error.message : `${action}失败，请重试。`
}

export type HackCandidateStatus = 'pending' | 'adopted' | 'dismissed'

export type HackCandidate = {
  id: string
  problemSlug: string
  problemTitle: string
  problemVersionId: string
  submissionId: string
  input: string
  expectedOutput: string
  actualOutput: string
  userVerdict: string
  analysis?: string
  status: HackCandidateStatus
  createdAt?: string
  reviewedAt?: string
}

export function listHackCandidates(status?: string, signal?: AbortSignal) {
  const params = new URLSearchParams()
  if (status && status !== 'all') params.set('status', status)
  params.set('limit', '30')
  return authorizedRequest<{ candidates?: HackCandidate[] }>(`/v1/admin/hack-candidates?${params}`, { signal })
}

export function adoptHackCandidate(id: string) {
  return authorizedRequest<{ candidate: HackCandidate; newProblemVersion: number }>(
    `/v1/admin/hack-candidates/${encodeURIComponent(id)}/adopt`,
    { method: 'POST', body: {} },
  )
}

export function dismissHackCandidate(id: string) {
  return authorizedRequest<{ candidate: HackCandidate }>(
    `/v1/admin/hack-candidates/${encodeURIComponent(id)}/dismiss`,
    { method: 'POST', body: {} },
  )
}
