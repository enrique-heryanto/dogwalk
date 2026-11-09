import useSWR from 'swr'
import type { Earnings } from '@/types/api'

// The caller's earnings as a walker. Any account can ask; one that never
// walked gets an empty list. Completing or late-cancelling a walk adds to it
// server-side, so the booking mutations revalidate this key.
export function useEarnings() {
  return useSWR<Earnings>('/earnings')
}
