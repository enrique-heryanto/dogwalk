import useSWR from 'swr'
import useSWRInfinite from 'swr/infinite'
import { ApiError } from '@/lib/api-client'
import type { PublicProfile, ReviewPage, WalkerMatch } from '@/types/api'

// What GET /walkers searches by: the owner's dog, the walk's start, and the
// pickup point.
export type WalkerSearch = {
  dog_id: number
  scheduled_at: string
  latitude: number
  longitude: number
}

// The most walkers one search returns (the backend's resultLimit). A full
// page means there may be more who'd fit, ranked lower.
export const walkerSearchLimit = 20

// The walkers who fit this dog best at this time and pickup point, best match
// first: up to walkerSearchLimit, no pagination. null search: nothing is
// fetched.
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
  return useSWR<WalkerMatch[]>(key)
}

// The search itself can't run as asked, so retrying won't help: the time is
// no longer bookable (the page sat open, or an old link), or the dog was
// removed. The schedule step can fix both.
export const isSearchOutdated = (error: unknown) =>
  error instanceof ApiError &&
  (error.code === 'invalid_schedule' || error.code === 'dog_not_found')

// Someone's public profile, with their walker side while they're bookable.
// null id: nothing is fetched.
export function useWalker(id: number | null) {
  return useSWR<PublicProfile>(id === null ? null : `/users/${id}`)
}

export const isUserNotFound = (error: unknown) =>
  error instanceof ApiError && error.code === 'user_not_found'

// Someone's reviews as a walker, newest first, a page (20) at a time:
// setSize(size + 1) loads the next one. Every page carries the same summary
// (their average and count over all reviews). null id: nothing is fetched.
export function useWalkerReviews(id: number | null) {
  return useSWRInfinite<ReviewPage>((index, previous: ReviewPage | null) => {
    if (id === null) return null
    if (index === 0) return `/users/${id}/reviews?as=walker`
    if (previous?.next_cursor == null) return null
    return `/users/${id}/reviews?as=walker&before=${previous.next_cursor}`
  })
}
