import { useNow } from '@/hooks/use-now'

// Under this much time left to pay, countdowns turn red.
const HURRY_MS = 5 * 60_000

// Time left on an unpaid booking's hold (to payment_deadline_at), ticking
// every second. Uses the device clock, so it's off by as much as that is.
export function usePaymentCountdown(deadline: string) {
  const now = useNow(1000)
  const left = Date.parse(deadline) - now
  return { left, expired: left <= 0, hurry: left < HURRY_MS }
}
