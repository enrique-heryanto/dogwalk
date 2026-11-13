import { AppShell } from '@/components/layouts/app-shell'
import { paths } from '@/config/paths'
import { useBookings } from '@/features/bookings/api'
import { toReviewCount } from '@/features/bookings/status'
import { useMe } from '@/features/profile/api'
import { RealtimeProvider } from './realtime-provider'

// The signed-in layout: AppShell plus what its nav counts, which AppShell
// (shared code) can't fetch itself. The History tab shows how many finished
// walks still wait on the caller's review. While loading, or on an error,
// there's no count; the pages handle their own errors and redirects.
export function SignedInShell() {
  const bookings = useBookings()
  const me = useMe()
  const toReview = bookings.data && me.data ? toReviewCount(bookings.data, me.data.id) : 0

  return (
    <RealtimeProvider>
      <AppShell
        badges={{
          [paths.history]: {
            count: toReview,
            label: `${toReview} ${toReview === 1 ? 'walk' : 'walks'} to review`,
          },
        }}
      />
    </RealtimeProvider>
  )
}
