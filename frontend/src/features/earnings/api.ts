import useSWR from 'swr'
import useSWRInfinite from 'swr/infinite'
import type { Earnings } from '@/types/api'

// The caller's earnings as a walker: the first page and the totals over the
// whole ledger (Home's tile). Any account can ask; one that never walked gets
// an empty list. Completing or late-cancelling a walk adds to it server-side,
// so the booking mutations revalidate this key.
export function useEarnings() {
  return useSWR<Earnings>('/earnings')
}

// The whole ledger, newest first, a page (20) at a time: setSize(size + 1)
// loads the next one. Every page carries the same totals. Its cache is
// separate from useEarnings; it revalidates when the page mounts.
export function usePagedEarnings() {
  return useSWRInfinite<Earnings>((index, previous: Earnings | null) => {
    if (index === 0) return '/earnings'
    if (previous?.next_cursor == null) return null
    return `/earnings?before=${previous.next_cursor}`
  })
}
