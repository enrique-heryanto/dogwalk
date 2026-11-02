import useSWR from 'swr'
import { ApiError, api } from '@/lib/api-client'
import type { WalkerProfile } from '@/types/api'

// The caller's walker profile, or null when they haven't created one. That's
// a normal state, not an error, so the 404 is mapped to null here.
export function useWalkerProfile() {
  return useSWR<WalkerProfile | null>('/me/walker-profile', (path: string) =>
    api.get<WalkerProfile>(path).catch((err: unknown) => {
      if (err instanceof ApiError && err.code === 'walker_profile_not_found') return null
      throw err
    }),
  )
}
