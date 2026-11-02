import useSWR from 'swr'
import type { BookingListItem } from '@/types/api'

// Every booking the caller is part of, as owner or as walker, newest first.
// Which side each one is on comes from its owner_id/walker_id (see status.ts).
export function useBookings() {
  return useSWR<BookingListItem[]>('/bookings')
}
