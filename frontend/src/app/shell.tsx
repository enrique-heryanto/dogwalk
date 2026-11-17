import { useEffect } from 'react'
import { useLocation } from 'react-router'
import { useSWRConfig } from 'swr'
import { AppShell } from '@/components/layouts/app-shell'
import { paths } from '@/config/paths'
import { useBookings } from '@/features/bookings/api'
import { incomingRequests, toReviewCount } from '@/features/bookings/status'
import { useUnreadCount } from '@/features/chat/api'
import { useMe } from '@/features/profile/api'
import { useNow } from '@/hooks/use-now'
import { usePageVisible } from '@/hooks/use-page-visible'
import { syncPushSubscription } from '@/lib/push'
import { useRealtimeEvent } from '@/lib/realtime'
import { RealtimeProvider } from './realtime-provider'

// The signed-in layout: AppShell plus what its nav counts, which AppShell
// (shared code) can't fetch itself. While loading, or on an error, there's no
// count; the pages handle their own errors and redirects.
export function SignedInShell() {
  // Best effort: a failure only means pushes may not arrive until the next load.
  useEffect(() => void syncPushSubscription().catch(() => {}), [])

  return (
    <RealtimeProvider>
      <Shell />
    </RealtimeProvider>
  )
}

// Inside RealtimeProvider so it can listen for events. Home counts open
// requests waiting on the caller as a walker; History counts the finished
// walks still waiting on the caller's review; Chat counts unread messages,
// refetched on chat.message and on our own chat.read.
function Shell() {
  const bookings = useBookings()
  const me = useMe()
  const unread = useUnreadCount()
  const { mutate } = useSWRConfig()
  // Drops a request from the badge once its window closes.
  const now = useNow()
  const toReview = bookings.data && me.data ? toReviewCount(bookings.data, me.data.id) : 0
  const requests =
    bookings.data && me.data ? incomingRequests(bookings.data, me.data.id, now).length : 0
  const unreadCount = unread.data?.count ?? 0

  const { pathname } = useLocation()
  const visible = usePageVisible()
  useRealtimeEvent('chat.message', (m) => {
    // Own messages never change the count. One landing in the thread on
    // screen is marked read at once, and that mark refreshes the count;
    // refetching here too races it and flashes the badge +1.
    if (m.sender_id === me.data?.id) return
    if (visible && pathname === paths.chatThread(m.booking_id)) return
    void unread.mutate()
  })
  // Any of our tabs reading a thread lowers the count; the counterpart
  // reading ours doesn't change it.
  useRealtimeEvent('chat.read', (r) => {
    if (r.reader_id === me.data?.id) void unread.mutate()
  })

  // Refreshes every page showing the booking: the list (Home, requests,
  // history, these badges) and its own page.
  useRealtimeEvent('booking.changed', (e) => {
    void bookings.mutate()
    void mutate(`/bookings/${e.booking_id}`)
  })

  return (
    <AppShell
      badges={{
        [paths.home]: {
          count: requests,
          label: `${requests} walk ${requests === 1 ? 'request' : 'requests'} to answer`,
        },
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
