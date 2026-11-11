import { useSWRConfig } from 'swr'
import useSWRInfinite from 'swr/infinite'
import useSWRMutation from 'swr/mutation'
import { ApiError, api } from '@/lib/api-client'
import { genericErrorMessage } from '@/lib/form-errors'
import type {
  BookingListItem,
  BookingSide,
  DogReview,
  Review,
  ReviewPage,
  SubmittedReview,
} from '@/types/api'

// A reviews list endpoint, newest first, a page (20) at a time: setSize(size
// + 1) loads the next one. Every page carries the same summary (the average
// and count over all reviews). null path: nothing is fetched.
function usePagedReviews<R>(path: string | null) {
  return useSWRInfinite<ReviewPage<R>>((index, previous: ReviewPage<R> | null) => {
    if (path === null) return null
    if (index === 0) return path
    if (previous?.next_cursor == null) return null
    return `${path}${path.includes('?') ? '&' : '?'}before=${previous.next_cursor}`
  })
}

// Someone's reviews in one side of their bookings, never mixed: as a walker
// (from owners; the walker's page) or as a pet owner (from walkers; weighing
// an incoming request). null id: nothing is fetched.
export const useUserReviews = (id: number | null, as: BookingSide) =>
  usePagedReviews<Review>(id === null ? null : `/users/${id}/reviews?as=${as}`)

// A dog's reviews from walkers (weighing an incoming request). null id:
// nothing is fetched.
export const useDogReviews = (id: number | null) =>
  usePagedReviews<DogReview>(id === null ? null : `/dogs/${id}/reviews`)

// POST /bookings/:id/reviews. dog only from the walker, who rates the owner
// and the dog in one go; the owner sends none.
export type ReviewBody = {
  rating: number
  comment: string | null
  dog?: { rating: number; comment: string | null }
}

// The caller's review of a completed booking (the server works out their
// side). The booking's *_reviewed_at for that side is merged into the cached
// /bookings/:id, and the /bookings list revalidates, so History's To review
// list and the nav count drop it.
//
// Already reviewed (another tab, a double submit): both are revalidated too,
// since the cache is what's out of date.
export function useSubmitReview(id: number) {
  const { mutate } = useSWRConfig()
  return useSWRMutation<SubmittedReview, unknown, string, ReviewBody, BookingListItem | undefined>(
    `/bookings/${id}`,
    (path, { arg }) => api.post<SubmittedReview>(`${path}/reviews`, arg),
    {
      populateCache: ({ review }, current) =>
        current && {
          ...current,
          ...(review.reviewee_role === 'walker'
            ? { owner_reviewed_at: review.created_at }
            : { walker_reviewed_at: review.created_at }),
        },
      revalidate: false,
      onSuccess: () => void mutate('/bookings'),
      onError: (error) => {
        if (isAlreadyReviewed(error)) {
          void Promise.all([mutate(`/bookings/${id}`), mutate('/bookings')])
        }
      },
    },
  )
}

export const isAlreadyReviewed = (error: unknown) =>
  error instanceof ApiError && error.code === 'review_already_submitted'

// What went wrong sending the review, when it isn't a field's fault. Branches
// on the code only (never the server's message).
export function reviewErrorMessage(error: unknown) {
  const code = error instanceof ApiError ? error.code : undefined
  switch (code) {
    case 'booking_not_completed':
      return "This walk isn't finished yet, so it can't be reviewed."
    case 'booking_not_found':
      return "This walk couldn't be found."
    default:
      return genericErrorMessage(error)
  }
}
