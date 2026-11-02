import { ChevronRight } from 'lucide-react'
import { Link } from 'react-router'
import { UserAvatar } from '@/components/user-avatar'
import { paths } from '@/config/paths'
import { formatSlot, formatTime } from '@/utils/format'
import type { SidedBooking } from '../status'
import { StatusBadge } from './status-badge'

// One upcoming walk, worded from the caller's side of it.
export function BookingCard({ booking }: { booking: SidedBooking }) {
  const { dog, owner, walker } = booking
  const live = booking.status === 'in_progress'

  const title =
    booking.side === 'pet-owner'
      ? live
        ? `${dog.name} is out with ${walker.name}`
        : `${dog.name} with ${walker.name}`
      : `Walking ${dog.name} for ${owner.name}`

  const when =
    live && booking.started_at
      ? `Started ${formatTime(booking.started_at)}`
      : formatSlot(booking.scheduled_at)

  return (
    <Link
      to={paths.booking(booking.id)}
      className={`flex items-center gap-3 rounded-3xl border bg-surface p-4 motion-safe:transition-colors hover:bg-surface-prefix ${live ? 'border-primary' : 'border-border'}`}
    >
      <UserAvatar name={dog.name} avatarUrl={dog.avatar_url} />
      <div className="flex min-w-0 flex-1 flex-col gap-1.5">
        <p className="line-clamp-2 leading-snug font-bold">{title}</p>
        <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
          <StatusBadge status={booking.status} />
          <p className="text-helper text-text-muted">{when}</p>
        </div>
      </div>
      <ChevronRight className="size-5 shrink-0 text-text-placeholder" aria-hidden="true" />
    </Link>
  )
}
