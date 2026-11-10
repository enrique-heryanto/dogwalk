import { z } from 'zod'
import { ApiError } from '@/lib/api-client'
import { genericErrorMessage } from '@/lib/form-errors'
import type { Booking } from '@/types/api'
import { formatTimeOrSlot } from '@/utils/format'

// The start walk form's only input. Mirrors POST /bookings/:id/start's rule:
// exactly 6 digits.
export const startWalkSchema = z.object({
  start_code: z
    .string()
    .trim()
    .regex(/^\d{6}$/, 'Enter the 6-digit code'),
})

export type StartWalkValues = z.infer<typeof startWalkSchema>

// How long before scheduled_at a walk can be started. Mirrors the backend's
// startEarlyWindow; the server has the final say.
const startEarlyMinutes = 15
const startEarlyWindowMs = startEarlyMinutes * 60_000

// When the walker may start the walk (ms since epoch).
export const startOpensAt = (b: Pick<Booking, 'scheduled_at'>) =>
  Date.parse(b.scheduled_at) - startEarlyWindowMs

// When the walker can no longer start it: the owner's deadline if the walker
// reported them missing (from the server), else the end of its slot, mirroring
// the backend's noShowAt. From then the walk is a no-show and gets cancelled.
// The server has the final say (start_window_closed).
export const startClosesAt = (
  b: Pick<Booking, 'scheduled_at' | 'duration_minutes' | 'owner_deadline_at'>,
) =>
  b.owner_deadline_at
    ? Date.parse(b.owner_deadline_at)
    : Date.parse(b.scheduled_at) + b.duration_minutes * 60_000

// Whether the walker can tap "I'm here, owner isn't": from scheduled_at until
// the walk would be late (late_at, from the server), once.
export const canReportOwnerMissing = (
  b: Pick<Booking, 'scheduled_at' | 'late_at' | 'owner_missing_at'>,
  now: number,
) =>
  b.owner_missing_at === null &&
  b.late_at !== null &&
  now >= Date.parse(b.scheduled_at) &&
  now < Date.parse(b.late_at)

// Copy for a failed "I'm here, owner isn't".
export function reportOwnerMissingErrorMessage(error: unknown) {
  const code = error instanceof ApiError ? error.code : undefined
  switch (code) {
    case 'too_early_to_report':
      return "You can report this from the walk's scheduled time."
    case 'report_window_closed':
      return "It's too late to report this: the walk already counts as late."
    default:
      return genericErrorMessage(error)
  }
}

// Explains when a not-yet-open walk can be started, and why then.
export const startOpensMessage = (opensAt: number, now: number) =>
  `You can start from ${formatTimeOrSlot(new Date(opensAt).toISOString(), now)}, ${startEarlyMinutes} minutes before pickup.`

// Form-level copy for a failed start. invalid_start_code is shown on the
// field, and booking_not_startable refetches the booking, so neither lands here.
export function startWalkErrorMessage(error: unknown, opensAt: number) {
  const code = error instanceof ApiError ? error.code : undefined
  switch (code) {
    case 'too_early_to_start':
      return startOpensMessage(opensAt, Date.now())
    case 'start_window_closed':
      return "This walk's time slot is over, so it can't be started any more. It will be cancelled and the owner refunded."
    default:
      return genericErrorMessage(error)
  }
}
