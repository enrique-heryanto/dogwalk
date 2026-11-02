import type { BookingStatus } from '@/types/api'
import { type BadgeTone, statusBadge } from '../status'

const tones: Record<BadgeTone, string> = {
  live: 'bg-primary text-text-on-dark',
  positive: 'bg-apricot-soft text-link',
  waiting: 'bg-surface-muted text-text-muted',
  warning: 'bg-error-bg text-error',
}

export function StatusBadge({ status }: { status: BookingStatus }) {
  const badge = statusBadge(status)
  if (!badge) return null

  return (
    <span
      className={`inline-flex items-center gap-1.5 rounded-pill px-2.5 py-1 text-xs font-bold ${tones[badge.tone]}`}
    >
      {badge.tone === 'live' && (
        <span className="size-1.5 rounded-full bg-text-on-dark motion-safe:animate-pulse" />
      )}
      {badge.label}
    </span>
  )
}
