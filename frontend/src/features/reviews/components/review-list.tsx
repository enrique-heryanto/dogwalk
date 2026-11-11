import { Star } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { UserAvatar } from '@/components/user-avatar'
import type { Review } from '@/types/api'
import { formatDate } from '@/utils/format'

type ReviewListProps = {
  // Someone's (Review) or a dog's (DogReview): only what both have is shown.
  reviews: Pick<Review, 'id' | 'rating' | 'comment' | 'reviewer' | 'created_at'>[]
  // Shown instead of the list when there are none.
  emptyText: string
  // There's another page to load.
  hasMore: boolean
  loadingMore: boolean
  onMore: () => void
}

// Reviews, newest first, with "Show more" while there are pages left: a
// walker's (their page), an owner's or a dog's (an incoming request).
export function ReviewList({ reviews, emptyText, hasMore, loadingMore, onMore }: ReviewListProps) {
  if (reviews.length === 0) {
    return <p className="text-text-muted">{emptyText}</p>
  }

  return (
    <div className="flex flex-col gap-4">
      <ul className="flex flex-col divide-y divide-line">
        {reviews.map((review) => (
          <li key={review.id} className="flex flex-col gap-2 py-4 first:pt-0 last:pb-0">
            <div className="flex items-center gap-3">
              <UserAvatar name={review.reviewer.name} avatarUrl={review.reviewer.avatar_url} size="sm" />
              <div className="flex min-w-0 flex-1 flex-col">
                <p className="truncate font-bold">{review.reviewer.name}</p>
                <p className="text-xs text-text-muted">{formatDate(review.created_at)}</p>
              </div>
              <Stars rating={review.rating} />
            </div>
            {review.comment && <p className="break-words whitespace-pre-line">{review.comment}</p>}
          </li>
        ))}
      </ul>
      {hasMore && (
        <Button type="button" variant="secondary" loading={loadingMore} onClick={onMore}>
          Show more reviews
        </Button>
      )}
    </div>
  )
}

function Stars({ rating }: { rating: number }) {
  return (
    <span role="img" aria-label={`${rating} out of 5`} className="flex shrink-0 gap-0.5">
      {[1, 2, 3, 4, 5].map((n) => (
        <Star
          key={n}
          aria-hidden="true"
          className={`size-4 ${n <= rating ? 'fill-current text-primary' : 'text-line'}`}
        />
      ))}
    </span>
  )
}
