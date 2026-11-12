import { Navigate } from 'react-router'
import { type QueryLike, QueryState } from '@/components/query-state'
import { Skeleton } from '@/components/ui/skeleton'
import { paths } from '@/config/paths'
import { useBookings, usePastBookings } from '@/features/bookings/api'
import { BookingHistory } from '@/features/bookings/components/booking-history'
import { bookingHistory } from '@/features/bookings/status'
import { useMe } from '@/features/profile/api'
import { isUnauthenticated } from '@/lib/api-client'

// `/history`, the nav's History tab and Home's "See all": every booking the
// caller is part of, as owner or as walker: unreviewed ones first, then
// ongoing, then past. Which side each is on comes from their id (/me), so the
// page waits for all three queries. GET /bookings (active) comes whole; past
// walks are paged (GET /bookings/past), loaded on "Show more".
export default function HistoryRoute() {
  const bookings = useBookings()
  const past = usePastBookings()
  const me = useMe()

  if ([bookings, past, me].some((q) => isUnauthenticated(q.error))) {
    return <Navigate to={paths.login} replace />
  }

  const history: QueryLike<ReturnType<typeof bookingHistory>> = {
    data:
      bookings.data && past.data && me.data
        ? bookingHistory(bookings.data, past.data.flatMap((page) => page.bookings), me.data.id)
        : undefined,
    error: bookings.error ?? past.error ?? me.error,
    isLoading: bookings.isLoading || past.isLoading || me.isLoading,
    isValidating: bookings.isValidating || past.isValidating || me.isValidating,
    mutate: () => Promise.all([bookings.mutate(), past.mutate(), me.mutate()]),
  }
  const morePast = {
    hasMore: past.data?.at(-1)?.next_cursor != null,
    loadingMore: past.size > (past.data?.length ?? 0),
    onMore: () => void past.setSize(past.size + 1),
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
        {(data) => <BookingHistory {...data} {...morePast} />}
      </QueryState>
    </div>
  )
}
