import { z } from 'zod'
import type { Booking, BookingSide } from '@/types/api'
import { formatRupiah, formatTimeOrSlot } from '@/utils/format'
import { isLate } from './status'

// The cancel form's only input. Mirrors POST /bookings/:id/cancel's rule: at
// most 500 characters. It's required for the walker, which the form checks
// itself (the schema is shared by both sides).
export const cancelSchema = z.object({
  reason: z.string().trim().max(500, 'Use at most 500 characters'),
})

export type CancelValues = z.infer<typeof cancelSchema>

// Which bookings each side can cancel. Mirrors the backend's Cancel; the
// walker answers a pending request with accept/reject instead.
const cancellable: Record<BookingSide, Booking['status'][]> = {
  'pet-owner': ['awaiting_payment', 'pending', 'confirmed'],
  walker: ['confirmed'],
}

export const canCancel = (b: Pick<Booking, 'status'>, side: BookingSide) =>
  cancellable[side].includes(b.status)

type Policy = Pick<
  Booking,
  | 'status'
  | 'total_price'
  | 'scheduled_at'
  | 'free_cancellation_until'
  | 'late_cancellation_refund'
  | 'is_late'
  | 'late_at'
>

export type RefundPreview = {
  // What cancelling right now gets the owner back.
  now: string
  // When that changes, if it will: the cut-off for a full refund and what
  // comes back after it.
  later?: string
}

// What the owner gets back cancelling at `now`. The policy's numbers (the
// window, the share) only exist in the backend; this reads their effect off
// the booking (free_cancellation_until, late_cancellation_refund).
export function ownerRefundPreview(b: Policy, now: number): RefundPreview {
  if (b.status === 'awaiting_payment')
    return { now: "Nothing has been charged, so there's nothing to refund." }

  const full = `You'll get a full refund of ${formatRupiah(b.total_price)}.`
  // A late walk cancels for a full refund (the server's ownerRefund).
  if (
    b.status !== 'confirmed' ||
    isLate(b, now) ||
    !b.free_cancellation_until ||
    b.late_cancellation_refund === null
  ) {
    return { now: full }
  }

  const freeUntil = Date.parse(b.free_cancellation_until)
  const late = formatRupiah(b.late_cancellation_refund)
  if (now < freeUntil) {
    return {
      now: full,
      later: `Free cancellation until ${formatTimeOrSlot(b.free_cancellation_until, now)}. After that, you'd get ${late} back.`,
    }
  }

  const windowHours = (Date.parse(b.scheduled_at) - freeUntil) / 3_600_000
  return {
    now: `You'll get ${late} back.`,
    later: `Cancelling within ${formatHours(windowHours)} of the walk refunds only part of the price.`,
  }
}

// "2 hours", "1 hour", "90 minutes".
function formatHours(hours: number) {
  if (Number.isInteger(hours)) return hours === 1 ? '1 hour' : `${hours} hours`
  return `${Math.round(hours * 60)} minutes`
}
