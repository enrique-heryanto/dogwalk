import { z } from 'zod'
import { ApiError } from '@/lib/api-client'
import { ImageReadError } from '@/lib/image'
import type { Booking } from '@/types/api'

// The end walk form's text input; the photo is kept outside the form.
// Mirrors POST /bookings/:id/end's rule: at most 500 characters. It's
// required only when the walk is ending early, which the form checks itself.
export const endWalkSchema = z.object({
  early_end_reason: z.string().trim().max(500, 'Use at most 500 characters'),
})

export type EndWalkValues = z.infer<typeof endWalkSchema>

// A walk that ran under this share of its planned length counts as ended
// early. Mirrors the backend's earlyEndRatio, which decides ended_early; this
// copy decides whether to ask the walker why (required then).
const earlyEndRatio = 0.8

type Walk = Pick<Booking, 'started_at' | 'ended_at'>

// Whole minutes walked: up to `now` while in progress, else up to ended_at.
export function walkedMinutes(b: Walk, now: number) {
  if (!b.started_at) return 0
  const end = b.ended_at ? Date.parse(b.ended_at) : now
  return Math.max(0, Math.floor((end - Date.parse(b.started_at)) / 60_000))
}

// Whether ending the walk now would flag it as ended early (device clock).
export function isEndingEarly(b: Walk & Pick<Booking, 'duration_minutes'>, now: number) {
  if (!b.started_at) return false
  return now - Date.parse(b.started_at) < b.duration_minutes * earlyEndRatio * 60_000
}

// Copy for a photo the walker can fix by picking another one, or undefined
// when the error isn't about the photo. Branches on the code, never the
// server's message.
export function endPhotoErrorMessage(error: unknown) {
  if (error instanceof ImageReadError) return 'Choose a JPEG, PNG or WebP photo.'
  const code = error instanceof ApiError ? error.code : undefined
  switch (code) {
    case 'photo_unsupported_type':
      return 'Choose a JPEG, PNG or WebP photo.'
    case 'photo_too_large':
      return 'That photo is over 5 MB.'
    case 'photo_empty':
    case 'photo_required':
      return 'That photo is empty. Take another one.'
    default:
      return undefined
  }
}
