import useSWR from 'swr'
import type { Profile } from '@/types/api'

// The signed-in user's profile. A 401 here means there's no session.
export function useMe() {
  return useSWR<Profile>('/me')
}
