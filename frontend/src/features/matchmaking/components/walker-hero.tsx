import { MapPin, Star } from 'lucide-react'
import { ButtonLink } from '@/components/ui/button'
import { UserAvatar } from '@/components/user-avatar'
import { Skeleton } from '@/components/ui/skeleton'
import type { PublicProfile, PublicWalkerProfile, ReviewSummary } from '@/types/api'
import { formatRupiah } from '@/utils/format'
import { formatReviewCount, formatScore } from '../format'

type WalkerHeroProps = {
  profile: PublicProfile
  walker: PublicWalkerProfile
  // From their reviews; undefined while those load.
  rating: ReviewSummary | undefined
  price: number
  // Next step of the booking wizard with this walker picked.
  bookHref: string
}

// Who the walker is, how they're rated, and the Book button. Owns the page's
// h1 (their name).
export function WalkerHero({ profile, walker, rating, price, bookHref }: WalkerHeroProps) {
  return (
    <section className="flex flex-col items-center gap-4 rounded-3xl bg-surface p-6 text-center shadow-card">
      <UserAvatar name={profile.name} avatarUrl={profile.avatar_url} size="lg" />
      <div className="flex min-w-0 flex-col items-center gap-1">
        <h1 className="font-display text-3xl font-extrabold break-words">{profile.name}</h1>
        <div className="flex flex-wrap items-center justify-center gap-x-2 gap-y-1 text-helper text-text-muted">
          {rating === undefined ? (
            <Skeleton className="h-4 w-24" />
          ) : rating.average_rating === null ? (
            <span>New walker</span>
          ) : (
            <span className="flex items-center gap-1">
              <Star className="size-4 fill-current text-primary" aria-hidden="true" />
              <span className="sr-only">Rated</span>
              <span className="font-bold text-text">{formatScore(rating.average_rating)}</span>
              <span>· {formatReviewCount(rating.review_count)}</span>
            </span>
          )}
          <span aria-hidden="true">·</span>
          <span className="flex items-center gap-1">
            <MapPin className="size-4" aria-hidden="true" />
            Walks within {walker.service_radius_km} km
          </span>
        </div>
      </div>
      <ButtonLink to={bookHref} className="w-full">
        Book · {formatRupiah(price)}
      </ButtonLink>
    </section>
  )
}
