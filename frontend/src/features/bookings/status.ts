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

// Walks happening now or still ahead, from both sides: live ones first, then
// by scheduled time.
export function upcomingBookings(bookings: BookingListItem[], userId: number): SidedBooking[] {
  return bookings
    .map((b) => ({ ...b, side: sideOf(b, userId) }))
    .filter((b) => upcomingStatuses[b.side].includes(b.status))
    .sort((a, b) => {
      const live = Number(b.status === 'in_progress') - Number(a.status === 'in_progress')
      return live || Date.parse(a.scheduled_at) - Date.parse(b.scheduled_at)
    })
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

export const statusBadge = (status: BookingStatus) => badges[status]
