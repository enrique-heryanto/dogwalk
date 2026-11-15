import { Link } from 'react-router'
import { Button } from '@/components/ui/button'
import { UserAvatar } from '@/components/user-avatar'
import { paths } from '@/config/paths'
import { useNow } from '@/hooks/use-now'
import type { Chat } from '@/types/api'
import { formatTimeOrSlot } from '@/utils/format'

// The loaded chats, latest activity first, each linking to its thread, with
// "Show more" while there are pages left.
export function ChatList({
  chats,
  hasMore,
  loadingMore,
  onMore,
}: {
  chats: Chat[]
  hasMore: boolean
  loadingMore: boolean
  onMore: () => void
}) {
  const now = useNow()

  if (chats.length === 0) {
    return (
      <div className="rounded-3xl border-2 border-dashed border-line p-6 text-center">
        <p className="font-bold">No chats yet</p>
        <p className="text-helper text-text-muted">A chat opens once a walk is booked and paid.</p>
      </div>
    )
  }

  return (
    <div className="flex flex-col gap-3">
      <ul className="flex flex-col gap-3">
        {chats.map((c) => {
          const unread = c.unread_count > 0
          return (
            <li key={c.booking.id}>
              <Link
                to={paths.chatThread(c.booking.id)}
                className="flex items-center gap-3 rounded-3xl bg-surface p-4 shadow-card motion-safe:transition-shadow hover:shadow-card-hover"
              >
                <UserAvatar name={c.counterpart.name} avatarUrl={c.counterpart.avatar_url} />
                <div className="flex min-w-0 flex-1 flex-col gap-0.5">
                  <div className="flex items-baseline justify-between gap-2">
                    <p className="truncate font-bold">
                      {c.counterpart.name} · {c.dog.name}
                    </p>
                    <p className="shrink-0 text-xs text-text-muted tabular-nums">
                      {formatTimeOrSlot(c.activity_at, now)}
                    </p>
                  </div>
                  <div className="flex items-center justify-between gap-2">
                    <p
                      className={`truncate text-helper ${unread ? 'font-bold text-text' : 'text-text-muted'}`}
                    >
                      {preview(c)}
                    </p>
                    {unread && (
                      <span className="flex h-5 min-w-5 shrink-0 items-center justify-center rounded-pill bg-primary px-1 text-[11px] leading-none font-bold text-text-on-dark">
                        {c.unread_count > 9 ? '9+' : c.unread_count}
                        <span className="sr-only"> unread</span>
                      </span>
                    )}
                  </div>
                </div>
              </Link>
            </li>
          )
        })}
      </ul>
      {hasMore && (
        <Button type="button" variant="secondary" loading={loadingMore} onClick={onMore}>
          Show more chats
        </Button>
      )}
    </div>
  )
}

// The last message in one line. Anything not from the counterpart is the
// caller's, so no /me lookup is needed for the "You: " prefix.
function preview({ last_message: m, counterpart }: Chat) {
  if (!m) return 'No messages yet'
  const text = m.body ?? 'Photo'
  return m.sender_id === counterpart.id ? text : `You: ${text}`
}
