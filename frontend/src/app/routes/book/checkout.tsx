import { Navigate, useSearchParams } from 'react-router'
import { type QueryLike, QueryState } from '@/components/query-state'
import { BackLink } from '@/components/ui/back-link'
import { Skeleton } from '@/components/ui/skeleton'
import { walkPrice } from '@/config/app'
import { paths } from '@/config/paths'
import { CheckoutForm } from '@/features/bookings/components/checkout-form'
import { CheckoutSummary } from '@/features/bookings/components/checkout-summary'
import { toWalkerSearch } from '@/features/bookings/schedule'
import { isDogNotFound, useDog } from '@/features/dogs/api'
import { DogNotFound } from '@/features/dogs/components/dog-not-found'
import { isUserNotFound, useWalker } from '@/features/matchmaking/api'
import { WalkerNotFound } from '@/features/matchmaking/components/walker-not-found'
import { isUnauthenticated } from '@/lib/api-client'
import type { Dog, PublicProfile } from '@/types/api'
import { parseId } from '@/utils/route-params'

// The booking wizard's last step: a summary of the walk, instructions for the
// walker, and Pay. Everything picked so far rides in the URL (the schedule's
// params plus ?walker=<id>).
export default function BookCheckoutRoute() {
  const [params] = useSearchParams()
  const search = toWalkerSearch(params)
  const walkerId = parseId(params.get('walker') ?? undefined)
  const walker = useWalker(search && walkerId)
  const dog = useDog(search?.dog_id ?? null)

  if ([walker, dog].some((q) => isUnauthenticated(q.error))) {
    return <Navigate to={paths.login} replace />
  }

  // The schedule's params without the walker: the earlier steps' URLs.
  const wizard = Object.fromEntries([...params].filter(([key]) => key !== 'walker'))
  const resultsHref = paths.bookWalkers(wizard)

  // A half-filled URL goes back to the step that's missing its part.
  if (search === null) return <Navigate to={`${paths.bookSchedule}?${params}`} replace />
  if (walkerId === null) return <Navigate to={resultsHref} replace />

  const walkerGone =
    isUserNotFound(walker.error) || (walker.data !== undefined && walker.data.walker === null)

  const both: QueryLike<{ walker: PublicProfile; dog: Dog }> = {
    data: walker.data && dog.data ? { walker: walker.data, dog: dog.data } : undefined,
    error: walker.error ?? dog.error,
    isLoading: walker.isLoading || dog.isLoading,
    isValidating: walker.isValidating || dog.isValidating,
    mutate: () => Promise.all([walker.mutate(), dog.mutate()]),
  }

  return (
    <div className="flex flex-col gap-6">
      <header className="flex items-center gap-4">
        <BackLink to={paths.bookWalker(walkerId, wizard)} />
        <h1 className="font-display text-2xl font-extrabold">Review and pay</h1>
      </header>

      {walkerGone ? (
        <WalkerNotFound backHref={resultsHref} />
      ) : isDogNotFound(dog.error) ? (
        <DogNotFound />
      ) : (
        <QueryState
          query={both}
          what="your walk"
          placeholder={
            <div className="flex flex-col gap-4 lg:grid lg:grid-cols-2 lg:gap-6">
              <Skeleton className="h-72" />
              <Skeleton className="h-56" />
            </div>
          }
        >
          {(data) => (
            <div className="flex flex-col gap-4 lg:grid lg:grid-cols-2 lg:items-start lg:gap-6">
              <CheckoutSummary
                scheduledAt={search.scheduled_at}
                durationMinutes={data.dog.avg_walk_time_minutes}
                address={search.address}
                walker={data.walker}
                dog={data.dog}
                price={walkPrice}
              />
              <CheckoutForm
                booking={{
                  walker_id: data.walker.id,
                  dog_id: data.dog.id,
                  scheduled_at: search.scheduled_at,
                  address: search.address,
                  latitude: search.latitude,
                  longitude: search.longitude,
                }}
                dogName={data.dog.name}
                price={walkPrice}
              />
            </div>
          )}
        </QueryState>
      )}
    </div>
  )
}
