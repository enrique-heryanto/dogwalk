import type { BookingListItem, BookingSide, BookingStatus } from '@/types/api'

export type SidedBooking = BookingListItem & { side: BookingSide }

// The caller's side of a booking. Any account can be owner on one booking and
// walker on another, so this is per booking, never from the user's role.
export const sideOf = (b: BookingListItem, userId: number): BookingSide =>
  b.owner_id === userId ? 'pet-owner' : 'walker'

// Paid requests waiting on the caller's accept/reject as walker, most urgent
// first. Ones whose window has closed are dropped before the server expires them.
export function incomingRequests(bookings: BookingListItem[], userId: number, now: number) {
  return bookings
    .filter(
      (b) =>
        sideOf(b, userId) === 'walker' &&
        b.status === 'pending' &&
        b.acceptance_deadline_at !== null &&
        Date.parse(b.acceptance_deadline_at) > now,
    )
    .sort((a, b) => Date.parse(a.acceptance_deadline_at!) - Date.parse(b.acceptance_deadline_at!))
}

// Which statuses count as upcoming, per side. A walker's pending bookings are
// incoming requests instead, and they never see awaiting_payment.
const upcomingStatuses: Record<BookingSide, BookingStatus[]> = {
  'pet-owner': ['in_progress', 'confirmed', 'pending', 'awaiting_payment'],
  walker: ['in_progress', 'confirmed'],
}

// Live ones first, then soonest.
const liveThenSoonest = (a: BookingListItem, b: BookingListItem) => {
  const live = Number(b.status === 'in_progress') - Number(a.status === 'in_progress')
  return live || Date.parse(a.scheduled_at) - Date.parse(b.scheduled_at)
}

// Walks happening now or still ahead, from both sides: live ones first, then
// by scheduled time.
export function upcomingBookings(bookings: BookingListItem[], userId: number): SidedBooking[] {
  return bookings
    .map((b) => ({ ...b, side: sideOf(b, userId) }))
    .filter((b) => upcomingStatuses[b.side].includes(b.status))
    .sort(liveThenSoonest)
}

// Not finished yet, for history: Home's upcoming plus a walker's requests
// still waiting on them. (A walker only ever sees paid bookings, so unpaid
// ones are always the caller's own.)
const ongoingStatuses: BookingStatus[] = ['in_progress', 'confirmed', 'pending', 'awaiting_payment']

// Every booking from both sides, split for the history page: ongoing (live
// first, then soonest) and past (finished, cancelled, declined, expired;
// latest walk first).
export function bookingHistory(bookings: BookingListItem[], userId: number) {
  const sided = bookings.map((b): SidedBooking => ({ ...b, side: sideOf(b, userId) }))
  return {
    ongoing: sided.filter((b) => ongoingStatuses.includes(b.status)).sort(liveThenSoonest),
    past: sided
      .filter((b) => !ongoingStatuses.includes(b.status))
      .sort((a, b) => Date.parse(b.scheduled_at) - Date.parse(a.scheduled_at)),
  }
}

export type BadgeTone = 'live' | 'positive' | 'waiting' | 'warning'

const badges: Record<BookingStatus, { label: string; tone: BadgeTone }> = {
  in_progress: { label: 'Live', tone: 'live' },
  confirmed: { label: 'Booked', tone: 'positive' },
  pending: { label: 'Awaiting walker', tone: 'waiting' },
  awaiting_payment: { label: 'Unpaid', tone: 'warning' },
  completed: { label: 'Completed', tone: 'positive' },
  cancelled: { label: 'Cancelled', tone: 'waiting' },
  rejected: { label: 'Declined', tone: 'warning' },
  expired: { label: 'Expired', tone: 'waiting' },
  payment_expired: { label: 'Payment expired', tone: 'waiting' },
}

// A paid request is "Awaiting walker" to its owner, but to the walker it's
// theirs to answer.
const walkerBadges: Partial<Record<BookingStatus, { label: string; tone: BadgeTone }>> = {
  pending: { label: 'New request', tone: 'warning' },
}

// The badge for a status, worded for the caller's side when it's given.
export const statusBadge = (status: BookingStatus, side?: BookingSide) =>
  (side === 'walker' && walkerBadges[status]) || badges[status]
