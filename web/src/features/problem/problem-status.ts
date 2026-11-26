import { useQuery, type QueryClient } from '@tanstack/react-query'
import { authorizedRequest } from '../auth/session'
import type { difficultyLabels } from './difficulty'

export type ProblemSolveStatus = 'attempted' | 'solved'

export type UserProblemStatusItem = {
  slug: string
  no?: number
  title?: string
  difficulty?: keyof typeof difficultyLabels
  status: ProblemSolveStatus | string
  firstAcAt?: string
}

export type ListProblemStatusesResponse = {
  statuses?: UserProblemStatusItem[]
}

export const problemStatusKeys = {
  all: ['problem-statuses'] as const,
  list: (accountId: string) => ['problem-statuses', accountId, 'all'] as const,
  bySlug: (accountId: string, slug: string) => ['problem-statuses', accountId, 'slug', slug] as const,
}

export function useAllProblemStatuses(accountId?: string) {
  return useQuery({
    queryKey: problemStatusKeys.list(accountId ?? ''),
    enabled: Boolean(accountId),
    queryFn: ({ signal }) =>
      authorizedRequest<ListProblemStatusesResponse>('/v1/users/me/problem-statuses', { signal }),
    retry: false,
    staleTime: 30_000,
  })
}

export function useProblemStatus(slug: string, accountId?: string) {
  return useQuery({
    queryKey: problemStatusKeys.bySlug(accountId ?? '', slug),
    enabled: Boolean(accountId),
    queryFn: async ({ signal }) => {
      const response = await authorizedRequest<ListProblemStatusesResponse>(
        `/v1/users/me/problem-statuses?slugs=${encodeURIComponent(slug)}`,
        { signal },
      )
      return response.statuses?.find((item) => item.slug === slug) ?? null
    },
    retry: false,
    staleTime: 0,
  })
}

export function invalidateProblemStatuses(queryClient: QueryClient) {
  return queryClient.invalidateQueries({ queryKey: problemStatusKeys.all })
}
