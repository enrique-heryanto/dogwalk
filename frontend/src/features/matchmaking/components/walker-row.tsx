import { ChevronRight } from 'lucide-react'
import { Link } from 'react-router'
import { UserAvatar } from '@/components/user-avatar'
import type { WalkerMatch } from '@/types/api'
import { formatMatchScore, formatMismatches } from '../format'

// One walker in the search results: who they are, how well they fit the dog,
// and how far they are from the pickup point. Opens their profile, which has
// their rating and reviews.
export function WalkerRow({ walker, to }: { walker: WalkerMatch; to: string }) {
  const full = walker.match_score === 100

  return (
    <Link
      to={to}
      className="flex items-center gap-3 rounded-3xl bg-surface p-4 shadow-card motion-safe:transition-shadow hover:shadow-card-hover"
    >
      <UserAvatar name={walker.name} avatarUrl={walker.avatar_url} />
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <p className="truncate font-bold">{walker.name}</p>
        <p className="flex flex-wrap items-center gap-x-2 gap-y-1 text-helper text-text-muted">
          <span
            className={`rounded-pill px-2.5 py-0.5 text-xs font-bold ${full ? 'bg-apricot-soft text-link' : 'bg-canvas text-text'}`}
          >
            {formatMatchScore(walker.match_score)}
          </span>
          <span>{walker.distance_km.toFixed(1)} km away</span>
        </p>
        {walker.mismatches.length > 0 && (
          <p className="text-xs text-text-muted">
            Doesn&apos;t cover: {formatMismatches(walker.mismatches)}
          </p>
        )}
      </div>
      <ChevronRight className="size-5 shrink-0 text-text-placeholder" aria-hidden="true" />
    </Link>
  )
}
