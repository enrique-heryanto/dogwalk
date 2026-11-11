import { Navigate, useParams, useSearchParams } from 'react-router'
import { QueryState } from '@/components/query-state'
import { BackLink } from '@/components/ui/back-link'
import { Skeleton } from '@/components/ui/skeleton'
import { walkPrice } from '@/config/app'
import { paths } from '@/config/paths'
import { toWalkerSearch } from '@/features/bookings/schedule'
import { useDog } from '@/features/dogs/api'
import { isUserNotFound, useWalker } from '@/features/matchmaking/api'
import { SearchSummary } from '@/features/matchmaking/components/search-summary'
import { WalkerHandles } from '@/features/matchmaking/components/walker-handles'
import { WalkerHero } from '@/features/matchmaking/components/walker-hero'
import { WalkerNotFound } from '@/features/matchmaking/components/walker-not-found'
import { useUserReviews } from '@/features/reviews/api'
import { ReviewList } from '@/features/reviews/components/review-list'
import { isUnauthenticated } from '@/lib/api-client'
import { parseId } from '@/utils/route-params'

// The booking wizard's walker step: one walker from the results, with what
// they take on and their reviews, and Book to go on to checkout. The search
// (dog, time, pickup point) rides along in the URL, read-only here like on
// the results page.
//
// Phones and md: one column. lg: profile left, reviews right.
export default function BookWalkerRoute() {
  const id = parseId(useParams().id)
  const [params] = useSearchParams()
  const search = toWalkerSearch(params)
  const profile = useWalker(id)
  const reviews = useUserReviews(id, 'walker')
  const dog = useDog(search?.dog_id ?? null)

  if ([profile, reviews, dog].some((q) => isUnauthenticated(q.error))) {
    return <Navigate to={paths.login} replace />
  }

  // Booking needs the whole search; without it, the schedule step asks again.
  if (search === null) return <Navigate to={`${paths.bookSchedule}?${params}`} replace />

  const wizard = Object.fromEntries(params)
  const resultsHref = paths.bookWalkers(wizard)
  const firstPage = reviews.data?.[0]
  const lastPage = reviews.data?.at(-1)
  const loadingMore = reviews.size > (reviews.data?.length ?? 0)
  const notFound =
    id === null || isUserNotFound(profile.error) || (profile.data && profile.data.walker === null)

  return (
    <div className="flex flex-col gap-6">
      <header className="flex items-center gap-4">
        <BackLink to={resultsHref} />
      </header>

      <SearchSummary
        scheduledAt={search.scheduled_at}
        address={search.address}
        dog={dog.error ? null : dog.data}
      />

      {notFound ? (
        <WalkerNotFound backHref={resultsHref} />
      ) : (
        <QueryState
          query={profile}
          what="this walker"
          placeholder={
            <div className="flex flex-col gap-4 lg:grid lg:grid-cols-2 lg:gap-6">
              <Skeleton className="h-72" />
              <Skeleton className="h-72" />
            </div>
          }
        >
          {(data) =>
            data.walker && (
              <div className="flex flex-col gap-4 lg:grid lg:grid-cols-2 lg:items-start lg:gap-6">
                <div className="flex flex-col gap-4">
                  <WalkerHero
                    profile={data}
                    walker={data.walker}
                    rating={firstPage?.summary}
                    price={walkPrice}
                    bookHref={paths.bookCheckout({ ...wizard, walker: String(data.id) })}
                  />
                  <WalkerHandles walker={data.walker} />
                </div>

                <section className="flex flex-col gap-4 rounded-3xl bg-surface p-5 shadow-card">
                  <h2 className="font-display text-lg font-extrabold">Reviews</h2>
                  <QueryState
                    query={reviews}
                    what="reviews"
                    placeholder={
                      <div className="flex flex-col gap-3">
                        <Skeleton className="h-16" />
                        <Skeleton className="h-16" />
                      </div>
                    }
                  >
                    {(pages) => (
                      <ReviewList
                        label="Reviews"
                        reviews={pages.flatMap((page) => page.reviews)}
                        emptyText="No reviews yet. Their first walk could be yours."
                        hasMore={lastPage?.next_cursor != null}
                        loadingMore={loadingMore}
                        onMore={() => void reviews.setSize(reviews.size + 1)}
                      />
                    )}
                  </QueryState>
                </section>
              </div>
            )
          }
        </QueryState>
      )}
    </div>
  )
}
