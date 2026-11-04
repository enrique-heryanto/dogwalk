import useSWR from 'swr'
import useSWRMutation from 'swr/mutation'
import { ApiError, api } from '@/lib/api-client'
import type { WalkerProfile } from '@/types/api'

export const walkerProfileKey = '/me/walker-profile'

// The caller's walker profile, or null when they haven't created one. That's
// a normal state, not an error, so the 404 is mapped to null here.
export function useWalkerProfile() {
  return useSWR<WalkerProfile | null>(walkerProfileKey, (path: string) =>
    api.get<WalkerProfile>(path).catch((err: unknown) => {
      if (err instanceof ApiError && err.code === 'walker_profile_not_found') return null
      throw err
    }),
  )
}

// POST and PUT /me/walker-profile take every field (update is a full replace).
export type WalkerProfileBody = Omit<WalkerProfile, 'user_id' | 'created_at' | 'updated_at'>

// Both write the returned profile straight into the cache, so the setup page
// and the dashboard tile update without a refetch.
export function useCreateWalkerProfile() {
  return useSWRMutation<WalkerProfile, unknown, typeof walkerProfileKey, WalkerProfileBody>(
    walkerProfileKey,
    (path, { arg }) => api.post<WalkerProfile>(path, arg),
    { populateCache: true, revalidate: false },
  )
}

export function useUpdateWalkerProfile() {
  return useSWRMutation<WalkerProfile, unknown, typeof walkerProfileKey, WalkerProfileBody>(
    walkerProfileKey,
    (path, { arg }) => api.put<WalkerProfile>(path, arg),
    { populateCache: true, revalidate: false },
  )
}
