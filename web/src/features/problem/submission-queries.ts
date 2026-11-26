import { useInfiniteQuery, useQuery, type QueryClient } from '@tanstack/react-query'
import { authorizedRequest } from '../auth/session'
import type { ListSubmissionsResponse, SubmissionDetail } from './submission'

export const submissionKeys = {
  all: ['submissions'] as const,
  list: (accountId: string, slug: string) => ['submissions', accountId, 'list', slug] as const,
  detail: (accountId: string, id: string) => ['submissions', accountId, 'detail', id] as const,
}

export function useProblemSubmissions(slug: string, accountId?: string, enabled = true) {
  return useInfiniteQuery({
    queryKey: submissionKeys.list(accountId ?? '', slug),
    enabled: Boolean(accountId) && enabled,
    initialPageParam: '',
    queryFn: ({ pageParam, signal }) => {
      const query = new URLSearchParams({ slug })
      if (pageParam) query.set('cursor', pageParam)
      return authorizedRequest<ListSubmissionsResponse>(`/v1/submissions?${query}`, { signal })
    },
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
    retry: false,
  })
}

export function useSubmissionDetail(id: string | null, accountId?: string) {
  return useQuery({
    queryKey: submissionKeys.detail(accountId ?? '', id ?? ''),
    enabled: Boolean(accountId && id),
    queryFn: ({ signal }) =>
      authorizedRequest<SubmissionDetail>(`/v1/submissions/${encodeURIComponent(id!)}`, { signal }),
    retry: false,
  })
}

export function invalidateProblemSubmissions(queryClient: QueryClient) {
  return queryClient.invalidateQueries({ queryKey: submissionKeys.all })
}
