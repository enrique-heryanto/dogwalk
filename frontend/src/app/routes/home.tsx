import { PawPrint } from 'lucide-react'
import type { ReactNode } from 'react'
import { Link, Navigate } from 'react-router'
import type { SWRResponse } from 'swr'
import { UserAvatar } from '@/components/user-avatar'
import { ButtonLink } from '@/components/ui/button'
import { Highlight } from '@/components/ui/highlight'
import { paths } from '@/config/paths'
import { useBookings } from '@/features/bookings/api'
import { BookingCard } from '@/features/bookings/components/booking-card'
import { IncomingRequestsCard } from '@/features/bookings/components/incoming-requests-card'
import { type SidedBooking, incomingRequests, upcomingBookings } from '@/features/bookings/status'
import { useDogs } from '@/features/dogs/api'
import { MyDogsCard } from '@/features/dogs/components/my-dogs-card'
import { useMe } from '@/features/profile/api'
import { WalkerProfileCard } from '@/features/walker-profile/components/walker-profile-card'
import { useWalkerProfile } from '@/features/walker-profile/api'
import { useNow } from '@/hooks/use-now'
import { ApiError } from '@/lib/api-client'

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

const isUnauthenticated = (err: unknown) => err instanceof ApiError && err.status === 401

type QueryLike<T> = Pick<SWRResponse<T>, 'data' | 'error' | 'isLoading' | 'isValidating'> & {
  mutate: () => Promise<unknown>
}

// Renders one SWR query's state, in this order:
//  1. data, whenever there is some. SWR keeps the last good data when a
//     background revalidation (tab focus, reconnect) fails, so stale content
//     stays up instead of being swapped for an error.
//  2. the error, with a retry, when there's no data to show.
//  3. the placeholder while the first load is in flight.
// children gets the data already narrowed to T.
function QueryState<T>({
  query,
  what,
  placeholder,
  children,
}: {
  query: QueryLike<T>
  // Completes "Couldn't load …", e.g. "your dogs".
  what: string
  placeholder: ReactNode
  children: (data: T) => ReactNode
}) {
  if (query.data !== undefined) return children(query.data)
  if (query.error) {
    return (
      <LoadError
        error={query.error}
        what={what}
        retrying={query.isValidating}
        onRetry={() => void query.mutate()}
      />
    )
  }
  if (query.isLoading) return placeholder
  return null
}

function LoadError({
  error,
  what,
  retrying,
  onRetry,
}: {
  error: unknown
  what: string
  retrying: boolean
  onRetry: () => void
}) {
  // Never show the server's message (it may be reworded); branch on the kind.
  const offline = error instanceof ApiError && error.code === 'network_error'

  return (
    <div
      role="alert"
      className="flex w-full flex-col items-start gap-1 rounded-3xl bg-error-bg p-4 text-helper text-error"
    >
      <p>
        {offline
          ? `Couldn't load ${what}: can't reach the server. Check your connection.`
          : `Couldn't load ${what}.`}
      </p>
      <button
        type="button"
        onClick={onRetry}
        disabled={retrying}
        className="-mx-2 min-h-11 rounded-pill px-2 font-bold text-link underline hover:text-link-hover disabled:no-underline disabled:opacity-60"
      >
        {retrying ? 'Retrying…' : 'Try again'}
      </button>
    </div>
  )
}

function Skeleton({ className }: { className?: string }) {
  return (
    <div
      aria-hidden="true"
      className={`rounded-3xl bg-canvas-muted motion-safe:animate-pulse ${className ?? ''}`}
    />
  )
}
