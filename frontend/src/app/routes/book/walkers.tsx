import { Navigate, useSearchParams } from 'react-router'
import { QueryState } from '@/components/query-state'
import { BackLink } from '@/components/ui/back-link'
import { Skeleton } from '@/components/ui/skeleton'
import { paths } from '@/config/paths'
import { toWalkerSearch } from '@/features/bookings/schedule'
import { useDog } from '@/features/dogs/api'
import { isSearchOutdated, useWalkerSearch, walkerSearchLimit } from '@/features/matchmaking/api'
import { SearchOutdated } from '@/features/matchmaking/components/search-outdated'
import { SearchSummary } from '@/features/matchmaking/components/search-summary'
import { WalkerList } from '@/features/matchmaking/components/walker-list'
import { isUnauthenticated } from '@/lib/api-client'

// The booking wizard's second step: the walkers who fit the dog best at the
// chosen time and pickup point, from the wizard's URL params. The search
// can't be changed here; Back returns to the schedule step with the same
// choices filled in.
export default function BookWalkersRoute() {
  const [params] = useSearchParams()
  const search = toWalkerSearch(params)
  const walkers = useWalkerSearch(search)
  const dog = useDog(search?.dog_id ?? null)

  if ([walkers, dog].some((q) => isUnauthenticated(q.error))) {
    return <Navigate to={paths.login} replace />
  }

  const scheduleHref = `${paths.bookSchedule}?${params}`
  // A half-filled search (edited URL, old link): the schedule step asks for
  // whatever's missing.
  if (search === null) return <Navigate to={scheduleHref} replace />

  const wizard = Object.fromEntries(params)
  const count = walkers.data?.length

  return (
    <div className="flex flex-col gap-6">
      <header className="flex items-center gap-4">
        <BackLink to={scheduleHref} />
        <div className="flex min-w-0 flex-col">
          <h1 className="font-display text-2xl font-extrabold">Available walkers</h1>
          {count !== undefined && count > 0 && (
            <p className="text-helper text-text-muted">
              {count < walkerSearchLimit
                ? `${count} ${count === 1 ? 'walker' : 'walkers'} free at that time, best match first`
                : `The ${count} best matches free at that time`}
            </p>
          )}
        </div>
      </header>

      <SearchSummary
        scheduledAt={search.scheduled_at}
        address={search.address}
        dog={dog.error ? null : dog.data}
      />

      {isSearchOutdated(walkers.error) ? (
        <SearchOutdated changeSearchHref={scheduleHref} />
      ) : (
        <QueryState
          query={walkers}
          what="walkers"
          placeholder={
            <div className="flex flex-col gap-3">
              <p role="status" className="text-helper text-text-muted">
                Finding walkers…
              </p>
              <Skeleton className="h-20" />
              <Skeleton className="h-20" />
              <Skeleton className="h-20" />
            </div>
          }
        >
          {(data) => (
            <WalkerList
              walkers={data}
              walkerHref={(walker) => paths.bookWalker(walker.id, wizard)}
              changeSearchHref={scheduleHref}
            />
          )}
        </QueryState>
      )}
    </div>
  )
}
