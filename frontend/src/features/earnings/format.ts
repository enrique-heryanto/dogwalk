import type { EarningKind } from '@/types/api'

// What a walker was paid for, in their words.
export const earningKindLabel: Record<EarningKind, string> = {
  walk: 'Walk',
  late_cancellation: 'Late cancellation by owner',
}
