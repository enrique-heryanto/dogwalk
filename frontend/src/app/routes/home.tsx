import { PawPrint } from 'lucide-react'
import { Link, Navigate } from 'react-router'
import { QueryState, type QueryLike } from '@/components/query-state'
import { UserAvatar } from '@/components/user-avatar'
import { ButtonLink } from '@/components/ui/button'
import { Highlight } from '@/components/ui/highlight'
import { Skeleton } from '@/components/ui/skeleton'
import { paths } from '@/config/paths'
import { useBookings } from '@/features/bookings/api'
import { BookingCard } from '@/features/bookings/components/booking-card'
import { IncomingRequestsCard } from '@/features/bookings/components/incoming-requests-card'
import { type SidedBooking, incomingRequests, upcomingBookings } from '@/features/bookings/status'
import { useDogs } from '@/features/dogs/api'
import { MyDogsCard } from '@/features/dogs/components/my-dogs-card'
import { useMe } from '@/features/profile/api'
import { WalkerProfileCard } from '@/features/walker-profile/components/walker-profile-card'
import { useEarnings } from '@/features/earnings/api'
import { EarningsCard } from '@/features/earnings/components/earnings-card'
import { useWalkerProfile } from '@/features/walker-profile/api'
import { useNow } from '@/hooks/use-now'
import { isUnauthenticated } from '@/lib/api-client'

const UPCOMING_LIMIT = 3

// The signed-in home. Owner and walker dashboards are one screen, since any
// account can be both: walker-only parts (incoming requests) just don't show
// for someone with nothing on that side.
//
// Each section loads and fails on its own: one failing request shows an
// error with a retry in that section, and the rest of the page still works.
export default function HomeRoute() {
  const me = useMe()
  const dogs = useDogs()
  const walkerProfile = useWalkerProfile()
  const bookings = useBookings()
  const earnings = useEarnings()
  const now = useNow()

  // No auth guard exists yet. A 401 from any of these means the session is
  // gone (never had one, or the cookie expired while the page was open).
  if ([me, dogs, walkerProfile, bookings].some((q) => isUnauthenticated(q.error))) {
    return <Navigate to={paths.login} replace />
  }

  // Which side the caller is on is decided per booking from their id, so
  // these need both /me and /bookings.
  const userId = me.data?.id
  const requests =
    bookings.data && userId !== undefined ? incomingRequests(bookings.data, userId, now) : []
  const upcoming: QueryLike<SidedBooking[]> = {
    data:
      bookings.data && userId !== undefined
        ? upcomingBookings(bookings.data, userId).slice(0, UPCOMING_LIMIT)
        : undefined,
    error: me.error ?? bookings.error,
    isLoading: me.isLoading || bookings.isLoading,
    isValidating: me.isValidating || bookings.isValidating,
    mutate: () => Promise.all([me.mutate(), bookings.mutate()]),
  }
  const origin =
    me.data?.latitude != null && me.data.longitude != null
      ? { latitude: me.data.latitude, longitude: me.data.longitude }
      : null

  // Phones: one column. md: the same column, wider. lg: the dashboard on the
  // left, Upcoming as a sidebar on the right.
  return (
    <div className="flex flex-col gap-6 lg:grid lg:grid-cols-[minmax(0,1fr)_minmax(0,22rem)] lg:items-start lg:gap-x-8 lg:gap-y-8">
      <header className="flex min-h-12 items-center justify-between gap-4 lg:col-span-2">
        <QueryState
          query={me}
          what="your profile"
          placeholder={
            <>
              <Skeleton className="h-12 w-40" />
              <Skeleton className="size-12 rounded-full" />
            </>
          }
        >
          {(profile) => (
            <>
              <div>
                <p className="text-helper text-text-muted">Welcome back</p>
                <h1 className="font-display text-2xl font-extrabold md:text-3xl">
                  Hi, {profile.name.split(' ')[0]}
                </h1>
              </div>
              <Link
                to={paths.profile}
                aria-label="Your profile"
                className="rounded-full shadow-card ring-3 ring-surface"
              >
                <UserAvatar name={profile.name} avatarUrl={profile.avatar_url} />
              </Link>
            </>
          )}
        </QueryState>
      </header>

      <div className="flex flex-col gap-6">
        {/* Only shown when there's something to answer. While loading, or if
            /bookings fails, it stays hidden; the Upcoming section reports it. */}
        {requests.length > 0 && (
          <IncomingRequestsCard requests={requests} origin={origin} now={now} />
        )}

        <section className="relative overflow-hidden rounded-3xl bg-mahogany p-5 text-text-on-dark shadow-card md:p-7">
          {/* Photo goes here once the asset exists:
              <img className="absolute inset-0 size-full object-cover" alt="" />.
              Until then the mahogany background and the paw stand in. */}
          <PawPrint
            aria-hidden="true"
            strokeWidth={1.4}
            className="absolute top-4 right-4 size-24 -rotate-12 text-apricot/15 md:top-6 md:right-6 md:size-36"
          />
          <div
            aria-hidden="true"
            className="absolute inset-0 bg-linear-to-b from-scrim-mid/0 via-scrim-mid/40 to-scrim/90"
          />
          <div className="relative flex min-h-36 flex-col justify-end gap-4 md:min-h-48">
            <div className="flex flex-col gap-1">
              <h2 className="font-display text-2xl font-extrabold md:text-4xl">
                Time for a <Highlight tone="dark">walk</Highlight>?
              </h2>
              <p className="text-helper text-text-on-dark-muted md:text-base">
                Find a trusted walker near you.
              </p>
            </div>
            <ButtonLink to={paths.bookSchedule} variant="primary-on-dark" className="self-start px-6">
              Book now
            </ButtonLink>
          </div>
        </section>

        <div className="grid grid-cols-2 gap-3 md:gap-4">
          <QueryState query={dogs} what="your dogs" placeholder={<Skeleton className="h-32" />}>
            {(list) => <MyDogsCard dogs={list} />}
          </QueryState>
          {/* data is null (not undefined) for "no walker profile", which is
              loaded data: the card shows "Become a walker". */}
          <QueryState
            query={walkerProfile}
            what="your walker profile"
            placeholder={<Skeleton className="h-32" />}
          >
            {(profile) => <WalkerProfileCard profile={profile} />}
          </QueryState>
        </div>

        {/* Walkers only: anyone with a walker profile. An account that
            stopped walking still has one, so its past earnings stay here. */}
        {walkerProfile.data && (
          <QueryState
            query={earnings}
            what="your earnings"
            placeholder={<Skeleton className="h-[74px]" />}
          >
            {(data) => <EarningsCard earnings={data} />}
          </QueryState>
        )}
      </div>

      <section aria-labelledby="upcoming-heading" className="flex flex-col gap-3">
        <div className="flex items-baseline justify-between">
          <h2 id="upcoming-heading" className="font-display text-lg font-extrabold">
            Upcoming
          </h2>
          <Link to={paths.history} className="text-helper font-bold text-link hover:text-link-hover">
            See all
          </Link>
        </div>

        <QueryState
          query={upcoming}
          what="your walks"
          placeholder={
            <>
              <Skeleton className="h-[74px]" />
              <Skeleton className="h-[74px]" />
            </>
          }
        >
          {(list) =>
            list.length === 0 ? (
              <div className="rounded-3xl border-2 border-dashed border-line p-6 text-center">
                <p className="font-bold">No walks coming up</p>
                <p className="text-helper text-text-muted">Booked walks will show up here.</p>
              </div>
            ) : (
              <ul className="flex flex-col gap-3">
                {list.map((b) => (
                  <li key={b.id}>
                    <BookingCard booking={b} />
                  </li>
                ))}
              </ul>
            )
          }
        </QueryState>
      </section>
    </div>
  )
}
