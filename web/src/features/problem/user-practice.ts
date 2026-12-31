import { useMutation, useQuery, useQueryClient, type QueryClient } from '@tanstack/react-query'
import {
  favoriteProblem,
  fetchFavoriteProblems,
  fetchHot100Problems,
  fetchProblemNote,
  fetchRecentPracticedProblems,
  unfavoriteProblem,
  upsertProblemNote,
} from './api'

export const favoriteProblemsKeys = {
  all: ['favorite-problems'] as const,
  list: (accountId: string) => ['favorite-problems', accountId] as const,
}

export const recentProblemsKeys = {
  all: ['recent-problems'] as const,
  list: (accountId: string) => ['recent-problems', accountId] as const,
}

export const hot100ProblemsKeys = {
  all: ['hot100-problems'] as const,
}

export const problemNoteKeys = {
  all: ['problem-note'] as const,
  detail: (accountId: string, slug: string) => ['problem-note', accountId, slug] as const,
}

export function useFavoriteProblems(accountId: string | undefined) {
  return useQuery({
    queryKey: accountId ? favoriteProblemsKeys.list(accountId) : ['favorite-problems', 'guest'],
    enabled: Boolean(accountId),
    queryFn: ({ signal }) => fetchFavoriteProblems(signal),
  })
}

export function useToggleFavoriteProblem(accountId: string | undefined) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ slug, favorited }: { slug: string; favorited: boolean }) =>
      favorited ? unfavoriteProblem(slug) : favoriteProblem(slug),
    onSuccess: () => {
      if (accountId) {
        void queryClient.invalidateQueries({ queryKey: favoriteProblemsKeys.list(accountId) })
      } else {
        void queryClient.invalidateQueries({ queryKey: favoriteProblemsKeys.all })
      }
    },
  })
}

export function useRecentPracticedProblems(accountId: string | undefined, enabled: boolean) {
  return useQuery({
    queryKey: accountId ? recentProblemsKeys.list(accountId) : ['recent-problems', 'guest'],
    enabled: Boolean(accountId) && enabled,
    queryFn: ({ signal }) => fetchRecentPracticedProblems(signal),
  })
}

export function invalidateRecentProblems(queryClient: QueryClient) {
  return queryClient.invalidateQueries({ queryKey: recentProblemsKeys.all })
}

export function useHot100Problems(enabled: boolean) {
  return useQuery({
    queryKey: hot100ProblemsKeys.all,
    enabled,
    staleTime: 60_000,
    queryFn: ({ signal }) => fetchHot100Problems(signal),
  })
}

export function useProblemNote(slug: string, accountId: string | undefined, enabled: boolean) {
  return useQuery({
    queryKey: accountId ? problemNoteKeys.detail(accountId, slug) : ['problem-note', 'guest', slug],
    enabled: Boolean(accountId) && enabled,
    queryFn: ({ signal }) => fetchProblemNote(slug, signal),
  })
}

export function useSaveProblemNote(slug: string, accountId: string | undefined) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (content: string) => upsertProblemNote(slug, content),
    onSuccess: (data) => {
      if (accountId) {
        queryClient.setQueryData(problemNoteKeys.detail(accountId, slug), data)
      }
    },
  })
}
