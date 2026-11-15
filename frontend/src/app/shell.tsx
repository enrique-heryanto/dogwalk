import { AppShell } from '@/components/layouts/app-shell'
import { paths } from '@/config/paths'
import { useBookings } from '@/features/bookings/api'
import { toReviewCount } from '@/features/bookings/status'
import { useUnreadCount } from '@/features/chat/api'
import { useMe } from '@/features/profile/api'
import { useRealtimeEvent } from '@/lib/realtime'
import { RealtimeProvider } from './realtime-provider'

// The signed-in layout: AppShell plus what its nav counts, which AppShell
// (shared code) can't fetch itself. While loading, or on an error, there's no
// count; the pages handle their own errors and redirects.
export function SignedInShell() {
  return (
    <RealtimeProvider>
      <Shell />
    </RealtimeProvider>
  )
}

// Inside RealtimeProvider so it can listen for events. History counts the
// finished walks still waiting on the caller's review; Chat counts unread
// messages, refetched on each chat.message.
function Shell() {
  const bookings = useBookings()
  const me = useMe()
  const unread = useUnreadCount()
  const toReview = bookings.data && me.data ? toReviewCount(bookings.data, me.data.id) : 0
  const unreadCount = unread.data?.count ?? 0

  useRealtimeEvent('chat.message', () => void unread.mutate())

  return (
    <AppShell
      badges={{
        [paths.history]: {
          count: toReview,
          label: `${toReview} ${toReview === 1 ? 'walk' : 'walks'} to review`,
        },
        [paths.chat]: {
          count: unreadCount,
          label: `${unreadCount} unread ${unreadCount === 1 ? 'message' : 'messages'}`,
        },
      }}
    />
  )
}
