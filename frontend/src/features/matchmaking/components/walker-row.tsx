import { ChevronRight, Star } from 'lucide-react'
import { Link } from 'react-router'
import { UserAvatar } from '@/components/user-avatar'
import type { WalkerMatch } from '@/types/api'

const rating = new Intl.NumberFormat('en-GB', { minimumFractionDigits: 1, maximumFractionDigits: 1 })

// One walker in the search results: who they are, how they're rated, and how
// far they are from the pickup point. Opens their profile.
export function WalkerRow({ walker, to }: { walker: WalkerMatch; to: string }) {
  const { average, count } = walker.rating

  return (
    <Link
      to={to}
      className="flex items-center gap-3 rounded-3xl bg-surface p-4 shadow-card motion-safe:transition-shadow hover:shadow-card-hover"
    >
      <UserAvatar name={walker.name} avatarUrl={walker.avatar_url} />
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <p className="truncate font-bold">{walker.name}</p>
        <p className="flex flex-wrap items-center gap-x-2 gap-y-1 text-helper text-text-muted">
          {average === null || count === 0 ? (
            <span>New walker</span>
          ) : (
            <span className="flex items-center gap-1">
              <Star className="size-4 fill-current text-primary" aria-hidden="true" />
              <span className="sr-only">Rated</span>
              <span className="font-bold text-text">{rating.format(average)}</span>
              <span>
                · {count} {count === 1 ? 'review' : 'reviews'}
              </span>
            </span>
          )}
          <span aria-hidden="true">·</span>
          <span>{walker.distance_km.toFixed(1)} km away</span>
        </p>
        {walker.handles_temperament && (
          <span className="self-start rounded-pill bg-apricot-soft px-2.5 py-0.5 text-xs font-bold text-link">
            Temperament match
          </span>
        )}
      </div>
      <ChevronRight className="size-5 shrink-0 text-text-placeholder" aria-hidden="true" />
    </Link>
  )
}
