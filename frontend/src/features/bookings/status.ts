import type { BookingListItem, BookingSide, BookingStatus } from '@/types/api'

// Whether a confirmed walk is late as of now: already flagged, or past late_at
// by the device clock (the server sets is_late only when its job runs).
// late_at is null once flagged or when the owner was reported missing.
export const isLate = (b: Pick<BookingListItem, 'is_late' | 'late_at'>, now: number) =>
  b.is_late || (b.late_at !== null && now >= Date.parse(b.late_at))

export type SidedBooking = BookingListItem & { side: BookingSide }

// The caller's side of a booking. Any account can be owner on one booking and
// walker on another, so this is per booking, never from the user's role.
export const sideOf = (b: BookingListItem, userId: number): BookingSide =>
  b.owner_id === userId ? 'pet-owner' : 'walker'

// A paid request still waiting on the caller's accept/reject as its walker.
// One whose window has closed (by the device clock) no longer counts, even
// before the server expires it.
export const isOpenRequest = (b: BookingListItem, userId: number, now: number) =>
  sideOf(b, userId) === 'walker' &&
  b.status === 'pending' &&
  b.acceptance_deadline_at !== null &&
  Date.parse(b.acceptance_deadline_at) > now

// The caller's open requests (isOpenRequest), most urgent first, then the
// soonest walk.
export function incomingRequests(bookings: BookingListItem[], userId: number, now: number) {
  return bookings
    .filter((b) => isOpenRequest(b, userId, now))
    .sort(
      (a, b) =>
        Date.parse(a.acceptance_deadline_at!) - Date.parse(b.acceptance_deadline_at!) ||
        Date.parse(a.scheduled_at) - Date.parse(b.scheduled_at),
    )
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

// A finished walk the caller hasn't reviewed yet, from their side of it.
// Reviews are mandatory: while any is left, the API refuses that side's next
// booking (owner) or accept (walker) with pending_review.
export const needsReview = (b: SidedBooking) =>
  b.status === 'completed' &&
  (b.side === 'pet-owner' ? b.owner_reviewed_at : b.walker_reviewed_at) === null

// How many walks the caller still has to review, from both sides (nav badge).
export const toReviewCount = (bookings: BookingListItem[], userId: number) =>
  bookings.filter((b) => needsReview({ ...b, side: sideOf(b, userId) })).length

// The history page's sections, from both sides. active (GET /bookings) splits
// into to review (finished but unreviewed, oldest walk first, so they're
// cleared in order) and ongoing (live first, then soonest). past is the loaded
// GET /bookings/past pages (finished, cancelled, declined, expired; already
// latest walk first). A walk waiting on a review is only in toReview, and
// moves to past once reviewed.
export function bookingHistory(active: BookingListItem[], past: BookingListItem[], userId: number) {
  const sided = active.map((b): SidedBooking => ({ ...b, side: sideOf(b, userId) }))
  const byWalk = (a: SidedBooking, b: SidedBooking) => Date.parse(a.scheduled_at) - Date.parse(b.scheduled_at)
  return {
    toReview: sided.filter(needsReview).sort(byWalk),
    ongoing: sided.filter((b) => ongoingStatuses.includes(b.status)).sort(liveThenSoonest),
    past: past.map((b): SidedBooking => ({ ...b, side: sideOf(b, userId) })),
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
