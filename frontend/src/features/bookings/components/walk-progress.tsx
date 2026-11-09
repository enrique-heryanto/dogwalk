import { useNow } from '@/hooks/use-now'
import type { BookingListItem } from '@/types/api'
import { formatTime } from '@/utils/format'
import { walkedMinutes } from '../end-walk'

// A live walk's progress against its planned length, for both sides: a bar
// from started_at to the planned end, ticking along. It stays full once the
// planned length has passed; the walk only ends when the walker ends it.
export function WalkProgress({ booking }: { booking: BookingListItem }) {
  const now = useNow(15_000)
  if (!booking.started_at) return null

  const startedAt = Date.parse(booking.started_at)
  const plannedEnd = new Date(startedAt + booking.duration_minutes * 60_000).toISOString()
  const minutes = walkedMinutes(booking, now)
  const percent = Math.min(100, (minutes / booking.duration_minutes) * 100)

  return (
    <div className="flex flex-col gap-2">
      <div
        role="progressbar"
        aria-label="Walk progress"
        aria-valuemin={0}
        aria-valuemax={booking.duration_minutes}
        aria-valuenow={Math.min(minutes, booking.duration_minutes)}
        aria-valuetext={`${minutes} of ${booking.duration_minutes} minutes`}
        className="h-2 overflow-hidden rounded-pill bg-canvas-muted"
      >
        <div
          className="h-full rounded-pill bg-primary motion-safe:transition-[width]"
          style={{ width: `${percent}%` }}
        />
      </div>
      <div className="flex justify-between gap-4 text-helper text-text-muted">
        <span>Started {formatTime(booking.started_at)}</span>
        <span>Planned end {formatTime(plannedEnd)}</span>
      </div>
    </div>
  )
}
