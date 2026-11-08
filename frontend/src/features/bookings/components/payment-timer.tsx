import { Clock } from 'lucide-react'
import { formatCountdown } from '@/utils/format'

// Time left to pay as a small pill; red when it's nearly up. suffix: a word
// after the time ("left") where nothing around it says what it counts.
export function PaymentTimer({
  left,
  hurry,
  suffix,
}: {
  left: number
  hurry: boolean
  suffix?: string
}) {
  return (
    <span
      role="timer"
      aria-label={`${formatCountdown(left)} left to pay`}
      className={`inline-flex shrink-0 items-center gap-1 rounded-pill px-2.5 py-1 text-sm font-bold tabular-nums ${hurry ? 'bg-error-bg text-error' : 'bg-surface text-primary'}`}
    >
      <Clock className="size-3.5" aria-hidden="true" />
      {formatCountdown(left)}
      {suffix && <span className="font-medium">{suffix}</span>}
    </span>
  )
}
