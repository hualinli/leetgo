import { apiRequest } from '../../lib/http'
import { authorizedRequest } from '../auth/session'
import type { difficultyLabels } from './difficulty'
import type { ProblemMode } from './submission'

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
}

export function fetchProblemList(
  params: { afterNo?: string | number; tag?: string; query?: string },
  signal?: AbortSignal,
) {
  const query = new URLSearchParams()
  if (params.afterNo !== undefined) query.set('afterNo', String(params.afterNo))
  if (params.tag) query.set('tag', params.tag)
  if (params.query) query.set('query', params.query)
  return apiRequest<ProblemList>(
    query.size ? `/v1/problems?${query}` : '/v1/problems',
    { signal },
  )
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
