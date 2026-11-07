import useSWR from 'swr'
import { ApiError } from '@/lib/api-client'
import type { BookingListItem } from '@/types/api'

// Every booking the caller is part of, as owner or as walker, newest first.
// Which side each one is on comes from its owner_id/walker_id (see status.ts).
export function useBookings() {
  return useSWR<BookingListItem[]>('/bookings')
}

// One booking the caller is on either side of, with its owner, walker and
// dog (the same shape as a list item). null id: nothing is fetched.
export function useBooking(id: number | null) {
  return useSWR<BookingListItem>(id === null ? null : `/bookings/${id}`)
}

// A missing booking and one the caller isn't part of look the same: the API
// answers both with booking_not_found.
export const isBookingNotFound = (error: unknown) =>
  error instanceof ApiError && error.code === 'booking_not_found'
