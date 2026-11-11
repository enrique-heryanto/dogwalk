import { ApiError } from '@/lib/api-client'
import { genericErrorMessage } from '@/lib/form-errors'

// Whole minutes left to answer a request, never below 1 while it's open:
// "1 min left" until the deadline passes, then the request drops out.
export const minutesLeft = (deadline: string, now: number) =>
  Math.max(1, Math.ceil((Date.parse(deadline) - now) / 60_000))

// The request moved on since the page loaded (answered in another tab,
// cancelled by the owner, expired): refetching shows where it is now.
export const isStaleRequest = (error: unknown) =>
  error instanceof ApiError &&
  (error.code === 'booking_not_pending' ||
    error.code === 'acceptance_window_expired' ||
    error.code === 'booking_not_found')

export const isPendingReview = (error: unknown) =>
  error instanceof ApiError && error.code === 'pending_review'

// What went wrong accepting or declining, in the walker's words. Branches on
// the code only (never the server's message). pending_review only comes from
// accept.
export function respondErrorMessage(error: unknown) {
  const code = error instanceof ApiError ? error.code : undefined
  switch (code) {
    case 'pending_review':
      return 'Review your finished walks before accepting another one.'
    case 'acceptance_window_expired':
      return 'Time to answer this request ran out.'
    case 'booking_not_pending':
      return 'This request was already answered or cancelled.'
    case 'booking_not_found':
      return "This request couldn't be found."
    default:
      return genericErrorMessage(error)
  }
}
