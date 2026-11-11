import { Link, Navigate } from 'react-router'
import { type QueryLike, QueryState } from '@/components/query-state'
import { BackLink } from '@/components/ui/back-link'
import { Skeleton } from '@/components/ui/skeleton'
import { paths } from '@/config/paths'
import { useBookings } from '@/features/bookings/api'
import { RequestCard } from '@/features/bookings/components/request-card'
import { incomingRequests } from '@/features/bookings/status'
import { useMe } from '@/features/profile/api'
import { useWalkerProfile } from '@/features/walker-profile/api'
import { WalkerProfileCard } from '@/features/walker-profile/components/walker-profile-card'
import { useNow } from '@/hooks/use-now'
import { isUnauthenticated } from '@/lib/api-client'
import type { BookingListItem, WalkerProfile } from '@/types/api'

type RequestsData = {
  requests: BookingListItem[]
  walkerProfile: WalkerProfile | null
  origin: { latitude: number; longitude: number } | null
}

// `/walker/requests` (Home's Incoming requests card): the caller's paid
// requests waiting on their accept/reject as a walker, most urgent first,
// each answerable right here or from its page (with the owner's and dog's
// reviews). An answered request drops off as /bookings revalidates; one whose
// window closes drops off by the clock. Without a walker profile there's
// nothing to answer, so the page offers to become one.
export default function WalkerRequestsRoute() {
  const bookings = useBookings()
  const me = useMe()
  const walkerProfile = useWalkerProfile()
  // Ticks often enough for the "min left" pills.
  const now = useNow(15_000)

  if ([bookings, me, walkerProfile].some((q) => isUnauthenticated(q.error))) {
    return <Navigate to={paths.login} replace />
  }

  const loaded =
    bookings.data && me.data && walkerProfile.data !== undefined
      ? {
          requests: incomingRequests(bookings.data, me.data.id, now),
          walkerProfile: walkerProfile.data,
          origin:
            me.data.latitude != null && me.data.longitude != null
              ? { latitude: me.data.latitude, longitude: me.data.longitude }
              : null,
        }
      : undefined
  const query: QueryLike<RequestsData> = {
    data: loaded,
    error: bookings.error ?? me.error ?? walkerProfile.error,
    isLoading: bookings.isLoading || me.isLoading || walkerProfile.isLoading,
    isValidating: bookings.isValidating || me.isValidating || walkerProfile.isValidating,
    mutate: () => Promise.all([bookings.mutate(), me.mutate(), walkerProfile.mutate()]),
  }

  return (
    <div className="flex flex-col gap-6">
      <header className="flex items-center gap-4">
        <BackLink to={paths.home} />
        <h1 className="font-display text-2xl font-extrabold md:text-3xl">Requests</h1>
      </header>

      <QueryState
        query={query}
        what="your requests"
        placeholder={
          <div className="flex flex-col gap-3">
            <Skeleton className="h-44" />
            <Skeleton className="h-44" />
          </div>
        }
      >
        {({ requests, walkerProfile: profile, origin }) =>
          profile === null ? (
            <div className="flex flex-col gap-3">
              <p className="text-text-muted">
                Requests come in once you&apos;re a walker. Set up your walker profile to start.
              </p>
              <div className="max-w-60">
                <WalkerProfileCard profile={null} />
              </div>
            </div>
          ) : requests.length === 0 ? (
            <div className="rounded-3xl border-2 border-dashed border-line p-6 text-center">
              <p className="font-bold">No requests right now</p>
              {profile.accepting_bookings ? (
                <p className="text-helper text-text-muted">
                  New requests show up here. Answer each before its time runs out.
                </p>
              ) : (
                <p className="text-helper text-text-muted">
                  You&apos;re not taking new bookings.{' '}
                  <Link
                    to={paths.walkerSetup}
                    className="font-bold text-link hover:text-link-hover"
                  >
                    Turn them back on
                  </Link>
                </p>
              )}
            </div>
          ) : (
            <ul className="flex flex-col gap-3 md:max-w-app">
              {requests.map((r) => (
                <li key={r.id}>
                  <RequestCard request={r} origin={origin} now={now} />
                </li>
              ))}
            </ul>
          )
        }
      </QueryState>
    </div>
  )
}
