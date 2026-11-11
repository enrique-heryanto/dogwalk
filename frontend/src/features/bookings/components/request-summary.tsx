import { Clock, MapPin } from 'lucide-react'
import { UserAvatar } from '@/components/user-avatar'
import type { BookingListItem } from '@/types/api'
import { formatRupiah, formatSlot } from '@/utils/format'
import { distanceKm } from '@/utils/geo'
import { minutesLeft } from '../respond'

export type Point = { latitude: number; longitude: number }

type RequestSummaryProps = {
  // An open request (isOpenRequest): pending, with its deadline still ahead.
  request: BookingListItem
  // The walker's own location, for "1.2 km away"; null if they haven't set one.
  origin: Point | null
  now: number
}

// One incoming request at a glance: who, which dog, when, how far, what it
// pays, and how long is left to answer (Home's card, the requests list).
export function RequestSummary({ request, origin, now }: RequestSummaryProps) {
  const distance = origin ? distanceKm(origin, request) : null

  return (
    <div className="flex items-start gap-3">
      <UserAvatar name={request.owner.name} avatarUrl={request.owner.avatar_url} />
      <div className="flex min-w-0 flex-1 flex-col gap-0.5 text-helper text-text-muted">
        <p className="text-base leading-snug font-bold break-words text-text">
          {request.owner.name} · {request.dog.name}
        </p>
        <p>{formatSlot(request.scheduled_at)}</p>
        {distance !== null && (
          <p className="flex items-center gap-1">
            <MapPin className="size-3.5" aria-hidden="true" />
            {distance.toFixed(1)} km away
          </p>
        )}
        <p className="font-bold text-text">{formatRupiah(request.total_price)}</p>
      </div>
      <span className="flex shrink-0 items-center gap-1 rounded-pill bg-apricot-soft px-2.5 py-1 text-xs font-bold text-link">
        <Clock className="size-3.5" aria-hidden="true" />
        {minutesLeft(request.acceptance_deadline_at!, now)} min left
      </span>
    </div>
  )
}
