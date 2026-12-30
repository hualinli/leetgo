import { useMutation, useQuery, useQueryClient, type QueryClient } from '@tanstack/react-query'
import {
  favoriteProblem,
  fetchFavoriteProblems,
  fetchRecentPracticedProblems,
  unfavoriteProblem,
} from './api'

export const favoriteProblemsKeys = {
  all: ['favorite-problems'] as const,
  list: (accountId: string) => ['favorite-problems', accountId] as const,
}

export const recentProblemsKeys = {
  all: ['recent-problems'] as const,
  list: (accountId: string) => ['recent-problems', accountId] as const,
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
