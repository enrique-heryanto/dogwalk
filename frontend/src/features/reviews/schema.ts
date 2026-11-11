import { z } from 'zod'

// Mirrors POST /bookings/:id/reviews (dogwalk/backend/docs/api-contract.md §9).
// The server decides; this only saves a round trip.

// 1 to 5 stars. Starts unset, so the empty form asks for one.
const rating = z
  .number({ error: 'Pick a rating' })
  .int()
  .min(1, 'Pick a rating')
  .max(5, 'Pick a rating')

// Optional; blank is sent as null.
const comment = z.string().trim().max(1000, 'Use at most 1000 characters')

// One schema for both sides. The walker's form starts with a dog object (so
// its rating is required); the owner's has none, and must send none.
export const reviewSchema = z.object({
  rating,
  comment,
  dog: z.object({ rating, comment }).optional(),
})

export type ReviewValues = z.infer<typeof reviewSchema>
