import type { Booking } from '@/types/api'

// How long a chat still takes messages after the walk ends or a paid booking
// is cancelled. Mirrors the backend's chatOpenAfter (internal/chat/model.go).
const OPEN_AFTER_MS = 60 * 60_000

// Whether the booking's chat still takes messages at now, mirroring the
// backend's chatOpen (internal/chat/service.go). Only decides what the page
// offers: the server still refuses a late send with chat_closed.
export function isChatOpen(
  b: Pick<Booking, 'status' | 'paid_at' | 'ended_at' | 'cancelled_at'>,
  now: number,
) {
  switch (b.status) {
    case 'pending':
    case 'confirmed':
    case 'in_progress':
      return true
    case 'completed':
      return b.ended_at !== null && now < Date.parse(b.ended_at) + OPEN_AFTER_MS
    case 'cancelled':
      return (
        b.paid_at !== null &&
        b.cancelled_at !== null &&
        now < Date.parse(b.cancelled_at) + OPEN_AFTER_MS
      )
    default:
      return false
  }
}
