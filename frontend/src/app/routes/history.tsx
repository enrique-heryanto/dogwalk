import { Navigate } from 'react-router'
import { type QueryLike, QueryState } from '@/components/query-state'
import { Skeleton } from '@/components/ui/skeleton'
import { paths } from '@/config/paths'
import { useBookings } from '@/features/bookings/api'
import { BookingHistory } from '@/features/bookings/components/booking-history'
import { bookingHistory, type SidedBooking } from '@/features/bookings/status'
import { useMe } from '@/features/profile/api'
import { isUnauthenticated } from '@/lib/api-client'

// `/history`, the nav's History tab and Home's "See all": every booking the
// caller is part of, as owner or as walker, ongoing ones first. Which side
// each is on comes from their id (/me), so the page waits for both.
// GET /bookings returns them all (no pagination).
export default function HistoryRoute() {
  const bookings = useBookings()
  const me = useMe()

  if ([bookings, me].some((q) => isUnauthenticated(q.error))) {
    return <Navigate to={paths.login} replace />
  }

  const history: QueryLike<{ ongoing: SidedBooking[]; past: SidedBooking[] }> = {
    data: bookings.data && me.data ? bookingHistory(bookings.data, me.data.id) : undefined,
    error: bookings.error ?? me.error,
    isLoading: bookings.isLoading || me.isLoading,
    isValidating: bookings.isValidating || me.isValidating,
    mutate: () => Promise.all([bookings.mutate(), me.mutate()]),
  }

  return (
    <div className="flex flex-col gap-6">
      <header className="flex min-h-12 items-center">
        <h1 className="font-display text-2xl font-extrabold md:text-3xl">Your walks</h1>
      </header>

      <QueryState
        query={history}
        what="your walks"
        placeholder={
          <div className="flex flex-col gap-3">
            <Skeleton className="h-6 w-28" />
            <Skeleton className="h-[74px]" />
            <Skeleton className="h-[74px]" />
            <Skeleton className="h-[74px]" />
          </div>
        }
      >
        {(data) => <BookingHistory ongoing={data.ongoing} past={data.past} />}
      </QueryState>
    </div>
  )
}
