import { z } from 'zod'
import { ApiError } from '@/lib/api-client'
import { genericErrorMessage } from '@/lib/form-errors'

// The checkout step's only input. Mirrors POST /bookings' instructions rule
// (api-contract.md): optional, at most 2000 characters.
export const checkoutSchema = z.object({
  instructions: z.string().trim().max(2000, 'Use at most 2000 characters'),
})

export type CheckoutValues = z.infer<typeof checkoutSchema>

// What went wrong creating the booking, in the owner's words. Branches on
// the code only (never the server's message).
export function createBookingErrorMessage(error: unknown, dogName: string) {
  const code = error instanceof ApiError ? error.code : undefined
  switch (code) {
    case 'invalid_schedule':
      return 'That time can no longer be booked. Go back and pick another time.'
    case 'pending_review':
      return 'Review your finished walks before booking another one.'
    case 'dog_already_booked':
      return `${dogName} already has a walk around that time.`
    case 'walker_unavailable':
      return 'This walker was just booked for that time. Pick another walker or time.'
    case 'walker_not_found':
    case 'walker_not_accepting_bookings':
      return "This walker isn't taking bookings right now. Pick another walker."
    case 'walker_out_of_range':
      return "This walker doesn't cover that pickup point. Pick another walker."
    case 'too_many_waiting_bookings':
      return 'You have too many bookings waiting on payment or a walker. Try again once one is settled.'
    case 'self_booking':
      return "You can't book yourself as the walker."
    case 'dog_not_found':
      return `${dogName} is no longer on your account.`
    default:
      return genericErrorMessage(error)
  }
}

// Router state for the booking page when checkout created the booking but
// its payment page didn't open, so the page can say so.
export const checkoutFailedState = { checkoutFailed: true }

export const isCheckoutFailedState = (state: unknown) =>
  typeof state === 'object' && state !== null && 'checkoutFailed' in state
