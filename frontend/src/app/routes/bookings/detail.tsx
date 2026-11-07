import { Navigate, useParams } from 'react-router'
import { LocationMap } from '@/components/location-map'
import { type QueryLike, QueryState } from '@/components/query-state'
import { BackLink } from '@/components/ui/back-link'
import { Skeleton } from '@/components/ui/skeleton'
import { paths } from '@/config/paths'
import { isBookingNotFound, useBooking } from '@/features/bookings/api'
import { BookingDetails } from '@/features/bookings/components/booking-details'
import { BookingNotFound } from '@/features/bookings/components/booking-not-found'
import { useMe } from '@/features/profile/api'
import { isUnauthenticated } from '@/lib/api-client'
import type { BookingListItem } from '@/types/api'
import { parseId } from '@/utils/route-params'

// One booking, from either side of it: the pickup point on a map first, then
// its details. Which side the caller is on comes from their id (/me) against
// the booking's owner_id/walker_id, so the page waits for both.
export default function BookingDetailRoute() {
  const id = parseId(useParams().id)
  const booking = useBooking(id)
  const me = useMe()

  if ([booking, me].some((q) => isUnauthenticated(q.error))) {
    return <Navigate to={paths.login} replace />
  }

  const notFound = id === null || isBookingNotFound(booking.error)

  const both: QueryLike<{ booking: BookingListItem; userId: number }> = {
    data:
      booking.data && me.data ? { booking: booking.data, userId: me.data.id } : undefined,
    error: booking.error ?? me.error,
    isLoading: booking.isLoading || me.isLoading,
    isValidating: booking.isValidating || me.isValidating,
    mutate: () => Promise.all([booking.mutate(), me.mutate()]),
  }

  return (
    <div className="flex flex-col gap-6">
      <header className="flex items-center gap-4">
        <BackLink to={paths.home} />
      </header>

      {notFound ? (
        <BookingNotFound />
      ) : (
        <QueryState
          query={both}
          what="this booking"
          placeholder={
            <div className="flex flex-col gap-4">
              <Skeleton className="h-64" />
              <Skeleton className="h-60" />
            </div>
          }
        >
          {({ booking: b, userId }) => (
            <div className="flex flex-col gap-4">
              <LocationMap
                key={b.id}
                point={{ latitude: b.latitude, longitude: b.longitude }}
                label={b.address}
              />
              <BookingDetails booking={b} userId={userId} />
            </div>
          )}
        </QueryState>
      )}
    </div>
  )
}
