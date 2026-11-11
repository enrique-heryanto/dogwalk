import { useSWRConfig } from 'swr'
import useSWRMutation from 'swr/mutation'
import { api } from '@/lib/api-client'
import type { AuthUser } from '@/types/api'

export type LoginBody = {
  email: string
  password: string
}

export type RegisterBody = {
  email: string
  password: string
  password_confirmation: string
  name: string
  phone: string
}

// Both set the HttpOnly access_token cookie on success; the token itself is
// never in the response.
export function useLogin() {
  return useSWRMutation('/auth/login', (path: string, { arg }: { arg: LoginBody }) =>
    api.post<AuthUser>(path, arg),
  )
}

export function useRegister() {
  return useSWRMutation('/auth/register', (path: string, { arg }: { arg: RegisterBody }) =>
    api.post<AuthUser>(path, arg),
  )
}

// Expires the cookie server-side (JS can't touch an HttpOnly cookie), then
// drops every cached response so the next account to sign in on this tab
// never sees the previous one's data. revalidate: false, or the pages still
// mounted would refetch and get a 401.
export function useLogout() {
  const { mutate } = useSWRConfig()
  return useSWRMutation('/auth/logout', (path: string) => api.post<void>(path), {
    onSuccess: () => void mutate(() => true, undefined, { revalidate: false }),
  })
}
