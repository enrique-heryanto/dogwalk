import type { ReactNode } from 'react'
import type { BookingSide, BookingStatus } from '@/types/api'
import { type BadgeTone, statusBadge } from '../status'

const tones: Record<BadgeTone, string> = {
  live: 'bg-primary text-text-on-dark',
  positive: 'bg-apricot-soft text-link',
  waiting: 'bg-surface-muted text-text-muted',
  warning: 'bg-error-bg text-error',
}

// A small rounded label in one of the status tones.
export function Badge({ tone, children }: { tone: BadgeTone; children: ReactNode }) {
  return (
    <span
      className={`inline-flex items-center gap-1.5 rounded-pill px-2.5 py-1 text-xs font-bold ${tones[tone]}`}
    >
      {tone === 'live' && (
        <span className="size-1.5 rounded-full bg-text-on-dark motion-safe:animate-pulse" />
      )}
      {children}
    </span>
  )
}

// side: word it for the caller's side of the booking (see statusBadge).
export function StatusBadge({ status, side }: { status: BookingStatus; side?: BookingSide }) {
  const badge = statusBadge(status, side)
  return <Badge tone={badge.tone}>{badge.label}</Badge>
}
