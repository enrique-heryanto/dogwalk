import useSWR from 'swr'
import type { WalkerMatch } from '@/types/api'
import { placeholderFetcher } from './placeholder'

// What GET /walkers searches by: the owner's dog, the walk's start, and the
// pickup point.
export type WalkerSearch = {
  dog_id: number
  scheduled_at: string
  latitude: number
  longitude: number
}

// Walkers who can take this dog at this time and pickup point, best match
// first. Every match is returned (no pagination). null search: nothing is
// fetched.
//
// The key is already the real API path. Until GET /walkers exists it's
// served from placeholder data; drop the fetcher argument to use the API.
export function useWalkerSearch(search: WalkerSearch | null) {
  const key =
    search === null
      ? null
      : `/walkers?${new URLSearchParams({
          dog_id: String(search.dog_id),
          lat: String(search.latitude),
          lng: String(search.longitude),
          scheduled_at: search.scheduled_at,
        })}`
  return useSWR<WalkerMatch[]>(key, placeholderFetcher)
}
