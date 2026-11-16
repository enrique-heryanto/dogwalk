import { useSWRConfig } from 'swr'
import useSWRMutation from 'swr/mutation'
import { api } from '@/lib/api-client'
import { unsubscribeFromPush } from '@/lib/push'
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
// never in the response. Both also drop every cached response: a protected
// page visited while signed out leaves its 401s in the cache, and the page
// after sign-in would render that stale error and bounce back to login.
export function useLogin() {
  const { mutate } = useSWRConfig()
  return useSWRMutation(
    '/auth/login',
    (path: string, { arg }: { arg: LoginBody }) => api.post<AuthUser>(path, arg),
    { onSuccess: () => void mutate(() => true, undefined, { revalidate: false }) },
  )
}

export function useRegister() {
  const { mutate } = useSWRConfig()
  return useSWRMutation(
    '/auth/register',
    (path: string, { arg }: { arg: RegisterBody }) => api.post<AuthUser>(path, arg),
    { onSuccess: () => void mutate(() => true, undefined, { revalidate: false }) },
  )
}

// Turns off this browser's push notifications first (while the session can
// still delete the subscription), so a shared browser never gets the previous
// account's notifications; that never blocks signing out. Then expires the
// cookie server-side (JS can't touch an HttpOnly cookie) and drops every
// cached response so the next account to sign in on this tab never sees the
// previous one's data. revalidate: false, or the pages still mounted would
// refetch and get a 401.
export function useLogout() {
  const { mutate } = useSWRConfig()
  const logout = async (path: string) => {
    await unsubscribeFromPush().catch(() => {})
    return api.post<void>(path)
  }
  return useSWRMutation('/auth/logout', logout, {
    onSuccess: () => void mutate(() => true, undefined, { revalidate: false }),
  })
}
