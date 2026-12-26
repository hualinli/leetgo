import { apiRequest } from '../../lib/http'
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
  params: { afterNo?: string | number; tag?: string },
  signal?: AbortSignal,
) {
  const query = new URLSearchParams()
  if (params.afterNo !== undefined) query.set('afterNo', String(params.afterNo))
  if (params.tag) query.set('tag', params.tag)
  return apiRequest<ProblemList>(
    query.size ? `/v1/problems?${query}` : '/v1/problems',
    { signal },
  )
}

export function fetchProblem(slug: string, signal?: AbortSignal) {
  return apiRequest<Problem>(`/v1/problems/${encodeURIComponent(slug)}`, { signal })
}
