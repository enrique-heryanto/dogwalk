import { Star } from 'lucide-react'
import type { SWRInfiniteResponse } from 'swr/infinite'
import { QueryState } from '@/components/query-state'
import { Skeleton } from '@/components/ui/skeleton'
import type { DogSummary, PersonSummary, Review, ReviewPage } from '@/types/api'
import { formatReviewCount, formatScore } from '@/utils/format'
import { useDogReviews, useUserReviews } from '../api'
import { ReviewList } from './review-list'

type ListedReview = Pick<Review, 'id' | 'rating' | 'comment' | 'reviewer' | 'created_at'>

// What other walkers said about the owner and the dog behind an incoming
// request (ST03), for weighing accept against decline. Two cards that load
// and fail on their own.
export function RequesterReviews({ owner, dog }: { owner: PersonSummary; dog: DogSummary }) {
  const ownerReviews = useUserReviews(owner.id, 'pet-owner')
  const dogReviews = useDogReviews(dog.id)

  return (
    <>
      <ReviewsCard
        title={`${owner.name} as an owner`}
        query={ownerReviews}
        emptyText={`No walker has reviewed ${owner.name} yet.`}
      />
      <ReviewsCard
        title={dog.name}
        query={dogReviews}
        emptyText={`No walker has reviewed ${dog.name} yet.`}
      />
    </>
  )
}

function ReviewsCard<R extends ListedReview>({
  title,
  query,
  emptyText,
}: {
  title: string
  query: SWRInfiniteResponse<ReviewPage<R>>
  emptyText: string
}) {
  const summary = query.data?.[0]?.summary
  const hasMore = query.data?.at(-1)?.next_cursor != null
  const loadingMore = query.size > (query.data?.length ?? 0)

  return (
    <section className="flex flex-col gap-4 rounded-3xl bg-surface p-5 shadow-card">
      <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
        <h2 className="font-display text-lg font-extrabold break-words">{title}</h2>
        {summary && summary.average_rating !== null && (
          <p className="flex items-center gap-1 text-helper text-text-muted">
            <Star className="size-4 fill-current text-primary" aria-hidden="true" />
            <span className="font-bold text-text">{formatScore(summary.average_rating)}</span>
            <span>· {formatReviewCount(summary.review_count)}</span>
          </p>
        )}
      </div>
      <QueryState
        query={query}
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
            label={`Reviews: ${title}`}
            reviews={pages.flatMap((page) => page.reviews)}
            emptyText={emptyText}
            hasMore={hasMore}
            loadingMore={loadingMore}
            onMore={() => void query.setSize(query.size + 1)}
          />
        )}
      </QueryState>
    </section>
  )
}
