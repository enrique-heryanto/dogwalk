import { useEffect, useEffectEvent } from 'react'
import { Link, Navigate, useParams } from 'react-router'
import { type QueryLike, QueryState } from '@/components/query-state'
import { BackLink } from '@/components/ui/back-link'
import { Skeleton } from '@/components/ui/skeleton'
import { UserAvatar } from '@/components/user-avatar'
import { paths } from '@/config/paths'
import { isBookingNotFound, useBooking } from '@/features/bookings/api'
import { BookingNotFound } from '@/features/bookings/components/booking-not-found'
import { sideOf } from '@/features/bookings/status'
import { addMessage, markReadInCache, useMarkRead, useMessages } from '@/features/chat/api'
import { MessageComposer } from '@/features/chat/components/message-composer'
import { MessageThread } from '@/features/chat/components/message-thread'
import { isChatOpen } from '@/features/chat/status'
import { useMe } from '@/features/profile/api'
import { useNow } from '@/hooks/use-now'
import { usePageVisible } from '@/hooks/use-page-visible'
import { isUnauthenticated } from '@/lib/api-client'
import { useRealtimeEvent } from '@/lib/realtime'
import type { BookingListItem, Message, MessagePage } from '@/types/api'
import { parseId } from '@/utils/route-params'

// `/chat/:id`: one booking's thread with its counterpart. The booking gives
// the counterpart and the dog, /me which messages are the caller's. New
// messages arrive over chat.message (both the counterpart's and the caller's
// own, deduped by addMessage) and from the send's response.
//
// While the tab is in front, the counterpart's newest unread message is
// marked read, which covers everything before it. The thread always scrolls
// to the newest message, so that one is on screen. chat.read (sent to both
// parties) flips whichever messages its reader didn't send: the caller's own
// when the counterpart reads, the counterpart's when another tab of ours does.
//
// The composer is pinned to the bottom: the page is at least a screen tall
// (100dvh minus AppShell's main padding), so it sits above the tab bar even
// in a short thread, and stays there while a long one scrolls. Once the chat
// has closed, a note takes its place; the thread stays readable.
export default function ChatThreadRoute() {
  const id = parseId(useParams().id)
  const now = useNow()
  const booking = useBooking(id)
  const me = useMe()
  const messages = useMessages(id)

  const add = (m: Message) => void messages.mutate(addMessage(m), { revalidate: false })
  useRealtimeEvent('chat.message', (m) => {
    if (m.booking_id === id) add(m)
  })

  const userId = me.data?.id
  useRealtimeEvent('chat.read', (r) => {
    if (r.booking_id !== id) return
    void messages.mutate(markReadInCache(r.up_to, r.read_at, (s) => s !== r.reader_id), {
      revalidate: false,
    })
  })

  const visible = usePageVisible()
  const { trigger: markRead } = useMarkRead(id)
  const newestUnread =
    userId === undefined
      ? undefined
      : messages.data
          ?.flatMap((p) => p.messages)
          .find((m) => m.sender_id !== userId && m.read_at === null)?.id
  const onRead = useEffectEvent((upTo: number) => {
    const readAt = new Date().toISOString()
    void messages.mutate(markReadInCache(upTo, readAt, (s) => s !== userId), { revalidate: false })
  })
  useEffect(() => {
    if (newestUnread === undefined || !visible) return
    // A failed mark leaves them unread; the next message or visit retries.
    markRead(newestUnread).then(() => onRead(newestUnread), () => {})
  }, [newestUnread, visible, markRead])

  const queries = [booking, me, messages]
  if (queries.some((q) => isUnauthenticated(q.error))) return <Navigate to={paths.login} replace />

  const notFound =
    id === null || isBookingNotFound(booking.error) || isBookingNotFound(messages.error)

  const all: QueryLike<{ booking: BookingListItem; userId: number; pages: MessagePage[] }> = {
    data:
      booking.data && me.data && messages.data
        ? { booking: booking.data, userId: me.data.id, pages: messages.data }
        : undefined,
    error: booking.error ?? me.error ?? messages.error,
    isLoading: queries.some((q) => q.isLoading),
    isValidating: queries.some((q) => q.isValidating),
    mutate: () => Promise.all([booking.mutate(), me.mutate(), messages.mutate()]),
  }

  return (
    <div className="flex min-h-[calc(100dvh-(--spacing(30)+env(safe-area-inset-top)+env(safe-area-inset-bottom)))] flex-col gap-6 md:min-h-[calc(100dvh-(--spacing(22)))]">
      {notFound ? (
        <>
          <header className="flex items-center gap-4">
            <BackLink to={paths.chat} />
          </header>
          <BookingNotFound />
        </>
      ) : (
        <QueryState
          query={all}
          what="this chat"
          placeholder={
            <div className="flex flex-col gap-4">
              <Skeleton className="h-12" />
              <Skeleton className="h-64" />
            </div>
          }
        >
          {({ booking: b, userId, pages }) => {
            const counterpart = sideOf(b, userId) === 'pet-owner' ? b.walker : b.owner
            return (
              <>
                <header className="flex items-center gap-3">
                  <BackLink to={paths.chat} />
                  <Link to={paths.booking(b.id)} className="flex min-w-0 items-center gap-3">
                    <UserAvatar
                      name={counterpart.name}
                      avatarUrl={counterpart.avatar_url}
                      size="sm"
                    />
                    <div className="min-w-0">
                      <h1 className="truncate font-bold">{counterpart.name}</h1>
                      <p className="truncate text-helper text-text-muted">
                        Walk with {b.dog.name} · {b.code}
                      </p>
                    </div>
                  </Link>
                </header>
                <MessageThread
                  messages={pages.flatMap((p) => p.messages)}
                  userId={userId}
                  hasMore={pages.at(-1)?.next_cursor != null}
                  loadingMore={messages.size > pages.length}
                  onMore={() => void messages.setSize(messages.size + 1)}
                />
                {/* The negative margin cancels AppShell's bottom padding, so
                    the canvas strip covers the thread between the composer and
                    the tab bar instead of messages showing through. */}
                <div className="sticky bottom-0 mt-auto -mb-[calc(--spacing(24)+env(safe-area-inset-bottom))] bg-canvas pt-2 pb-[calc(--spacing(24)+env(safe-area-inset-bottom))] md:-mb-12 md:pb-12">
                  {isChatOpen(b, now) ? (
                    <MessageComposer bookingId={b.id} onSent={add} />
                  ) : (
                    <p className="rounded-3xl bg-surface p-4 text-center text-helper text-text-muted shadow-card">
                      This chat has closed. You can still read it.
                    </p>
                  )}
                </div>
              </>
            )
          }}
        </QueryState>
      )}
    </div>
  )
}
