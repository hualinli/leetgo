import {
  queryOptions,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query'
import {
  sessionQueryKey,
  changePassword,
  loginWithPassword,
  logoutSession,
  registerAccount,
  resetPassword,
  restoreSession,
  sendVerificationCode,
  updateProfile,
} from './session'
import type { VerificationPurpose } from './types'

export const authKeys = {
  all: ['auth'] as const,
  session: sessionQueryKey,
}

export const sessionQueryOptions = queryOptions({
  queryKey: authKeys.session,
  queryFn: restoreSession,
  retry: false,
  staleTime: 60_000,
})

export function useSession() {
  return useQuery(sessionQueryOptions)
}

export function useLogin() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: loginWithPassword,
    onSuccess: () => {
      // The login response only carries tokens; drop the visitor state so the
      // route guard refetches /v1/users/me before rendering the account page.
      queryClient.removeQueries({ queryKey: authKeys.session })
    },
  })
}

export function useRegister() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: registerAccount,
    onSuccess: () => {
      queryClient.removeQueries({ queryKey: authKeys.session })
    },
  })
}

export function useSendVerificationCode() {
  return useMutation({
    mutationFn: (input: { email: string; purpose?: VerificationPurpose }) =>
      sendVerificationCode(input.email, input.purpose),
  })
}

export function useResetPassword() {
  return useMutation({ mutationFn: resetPassword })
}

export function useUpdateProfile() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: updateProfile,
    onSuccess: (profile) => {
      // The account page and route guards read this cache; update it in place
      // so the new nickname/avatar render without a refetch.
      queryClient.setQueryData(authKeys.session, profile)
    },
  })
}

export function useChangePassword() {
  return useMutation({ mutationFn: changePassword })
}

export function useLogout() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: logoutSession,
    onSettled: () => {
      // Drop every cached response: future OJ resources will be user-scoped.
      queryClient.clear()
    },
  })
}
