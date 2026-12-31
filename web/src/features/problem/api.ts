import { apiRequest } from '../../lib/http'
import { authorizedRequest } from '../auth/session'
import type { difficultyLabels } from './difficulty'
import type { ProblemMode } from './submission'

export type ProblemDifficultyFilter =
  | 'DIFFICULTY_EASY'
  | 'DIFFICULTY_MEDIUM'
  | 'DIFFICULTY_HARD'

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

export type Hot100ProblemItem = {
  rank: number
  category: string
  slug: string
  title: string
  difficulty: keyof typeof difficultyLabels
  tags?: string[]
  no?: number
  available?: boolean
}

export type RandomProblemPick = {
  slug: string
  title: string
  difficulty: keyof typeof difficultyLabels
  no: number
  allSolvedFallback?: boolean
}

export type ProblemNote = {
  slug: string
  content?: string
  updatedAt?: string
}

export type FavoriteProblemSummary = {
  slug: string
  title: string
  difficulty: keyof typeof difficultyLabels
  tags?: string[]
  no: number
  favoritedAt?: string
}

export type RecentPracticedProblem = {
  slug: string
  no: number
  title: string
  difficulty: keyof typeof difficultyLabels
  tags?: string[]
  lastSubmissionId: string
  lastLanguage: string
  lastMode: ProblemMode
  lastState: string
  lastVerdict?: string
  lastPracticedAt?: string
}

export type Problem = {
  slug: string
  title: string
  difficulty: keyof typeof difficultyLabels
  statementMd: string
  modes?: ProblemMode[]
  timeLimitMs: number
  memoryLimitKb: number
  no: number
  samples?: { input?: string; expectedOutput?: string }[]
  templates?: Record<string, string>
  prevSlug?: string
  nextSlug?: string
}

export function fetchProblemList(
  params: {
    afterNo?: string | number
    tag?: string
    query?: string
    difficulty?: ProblemDifficultyFilter
  },
  signal?: AbortSignal,
) {
  const query = new URLSearchParams()
  if (params.afterNo !== undefined) query.set('afterNo', String(params.afterNo))
  if (params.tag) query.set('tag', params.tag)
  if (params.query) query.set('query', params.query)
  if (params.difficulty) query.set('difficulty', params.difficulty)
  return apiRequest<ProblemList>(
    query.size ? `/v1/problems?${query}` : '/v1/problems',
    { signal },
  )
}

export function fetchHot100Problems(signal?: AbortSignal) {
  return apiRequest<{ problems?: Hot100ProblemItem[] }>('/v1/problem-sets/hot100', { signal })
}

export function pickRandomProblem(params: {
  difficulty?: ProblemDifficultyFilter
  tag?: string
  excludeSolved?: boolean
  excludeSlug?: string
  signedIn?: boolean
}) {
  const query = new URLSearchParams()
  if (params.difficulty) query.set('difficulty', params.difficulty)
  if (params.tag) query.set('tag', params.tag)
  if (params.excludeSolved) query.set('excludeSolved', 'true')
  if (params.excludeSlug) query.set('excludeSlug', params.excludeSlug)
  const path = query.size ? `/v1/problem-sets/random?${query}` : '/v1/problem-sets/random'
  return params.signedIn ? authorizedRequest<RandomProblemPick>(path) : apiRequest<RandomProblemPick>(path)
}

export function fetchProblemNote(slug: string, signal?: AbortSignal) {
  return authorizedRequest<{ note?: ProblemNote }>(`/v1/users/me/notes/${encodeURIComponent(slug)}`, { signal })
}

export function upsertProblemNote(slug: string, content: string) {
  return authorizedRequest<{ note?: ProblemNote }>(`/v1/users/me/notes/${encodeURIComponent(slug)}`, {
    method: 'PUT',
    body: { content },
  })
}

export function fetchProblem(slug: string, signal?: AbortSignal) {
  return apiRequest<Problem>(`/v1/problems/${encodeURIComponent(slug)}`, { signal })
}

export function fetchFavoriteProblems(signal?: AbortSignal) {
  return authorizedRequest<{ problems?: FavoriteProblemSummary[] }>('/v1/users/me/favorites', { signal })
}

export function favoriteProblem(slug: string) {
  return authorizedRequest<void>(`/v1/users/me/favorites/${encodeURIComponent(slug)}`, { method: 'PUT' })
}

export function unfavoriteProblem(slug: string) {
  return authorizedRequest<void>(`/v1/users/me/favorites/${encodeURIComponent(slug)}`, { method: 'DELETE' })
}

export function fetchRecentPracticedProblems(signal?: AbortSignal) {
  return authorizedRequest<{ problems?: RecentPracticedProblem[] }>('/v1/users/me/recent-problems', { signal })
}
