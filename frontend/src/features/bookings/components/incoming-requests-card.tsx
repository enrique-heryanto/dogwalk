import { Clock, MapPin } from 'lucide-react'
import { UserAvatar } from '@/components/user-avatar'
import { ButtonLink } from '@/components/ui/button'
import { paths } from '@/config/paths'
import type { BookingListItem } from '@/types/api'
import { formatRupiah, formatSlot } from '@/utils/format'
import { distanceKm } from '@/utils/geo'

type Point = { latitude: number; longitude: number }

type IncomingRequestsCardProps = {
  // Non-empty, most urgent first (see incomingRequests).
  requests: BookingListItem[]
  // The walker's own location, for "1.2 km away"; null if they haven't set one.
  origin: Point | null
  now: number
}

// The walker's paid requests waiting on accept/reject: the most urgent one in
// full, and a button to review them all.
export function IncomingRequestsCard({ requests, origin, now }: IncomingRequestsCardProps) {
  const next = requests[0]!
  const minutesLeft = Math.max(1, Math.ceil((Date.parse(next.acceptance_deadline_at!) - now) / 60_000))
  const distance = origin ? distanceKm(origin, next) : null

  return (
    <section
      aria-labelledby="incoming-heading"
      className="flex flex-col gap-3 rounded-3xl border border-border bg-surface p-4"
    >
      <h2 id="incoming-heading" className="font-display text-lg font-extrabold">
        Incoming requests
      </h2>

      <div className="flex items-start gap-3 rounded-2xl bg-bg p-3">
        <UserAvatar name={next.owner.name} avatarUrl={next.owner.avatar_url} />
        <div className="flex min-w-0 flex-1 flex-col gap-0.5 text-helper text-text-muted">
          <p className="text-base leading-snug font-bold break-words text-text">
            {next.owner.name} · {next.dog.name}
          </p>
          <p>{formatSlot(next.scheduled_at)}</p>
          {distance !== null && (
            <p className="flex items-center gap-1">
              <MapPin className="size-3.5" aria-hidden="true" />
              {distance.toFixed(1)} km away
            </p>
          )}
          <p className="font-bold text-text">{formatRupiah(next.total_price)}</p>
        </div>
        <span className="flex shrink-0 items-center gap-1 rounded-pill bg-apricot-soft px-2.5 py-1 text-xs font-bold text-link">
          <Clock className="size-3.5" aria-hidden="true" />
          {minutesLeft} min left
        </span>
      </div>

      <ButtonLink to={paths.walkerRequests}>
        Review {requests.length} {requests.length === 1 ? 'request' : 'requests'}
      </ButtonLink>
    </section>
  )
}
