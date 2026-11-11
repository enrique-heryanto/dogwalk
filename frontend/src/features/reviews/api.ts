import { useSWRConfig } from 'swr'
import useSWRMutation from 'swr/mutation'
import { ApiError, api } from '@/lib/api-client'
import { genericErrorMessage } from '@/lib/form-errors'
import type { BookingListItem, SubmittedReview } from '@/types/api'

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
