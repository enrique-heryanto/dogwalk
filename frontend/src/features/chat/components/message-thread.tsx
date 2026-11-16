import { Check, CheckCheck } from 'lucide-react'
import { useEffect } from 'react'
import { Button } from '@/components/ui/button'
import { useNow } from '@/hooks/use-now'
import type { Message } from '@/types/api'
import { assetUrl, formatTimeOrSlot } from '@/utils/format'

// One booking's messages, oldest at the top: the caller's on the right, the
// counterpart's on the left. messages is newest first, as the API pages it.
// "Show older messages" loads the next page while there is one.
export function MessageThread({
  messages,
  userId,
  hasMore,
  loadingMore,
  onMore,
}: {
  messages: Message[]
  userId: number
  hasMore: boolean
  loadingMore: boolean
  onMore: () => void
}) {
  const now = useNow()
  const newestId = messages[0]?.id

  // Only a new latest message scrolls down; loading older pages doesn't. The
  // page bottom, not the last message: the pinned composer sits over the
  // bottom of the screen, and the thread ends right above it.
  useEffect(() => {
    if (newestId !== undefined) window.scrollTo({ top: document.documentElement.scrollHeight })
  }, [newestId])

  if (messages.length === 0) {
    return (
      <div className="rounded-3xl border-2 border-dashed border-line p-6 text-center">
        <p className="font-bold">No messages yet</p>
        <p className="text-helper text-text-muted">Say hello to get the walk sorted.</p>
      </div>
    )
  }

  return (
    <div className="flex flex-col gap-3">
      {hasMore && (
        <Button type="button" variant="secondary" size="sm" loading={loadingMore} onClick={onMore}>
          Show older messages
        </Button>
      )}
      {/* role=log: screen readers announce messages as they're added. */}
      <ol role="log" aria-label="Messages" className="flex flex-col gap-2">
        {messages.toReversed().map((m) => {
          const mine = m.sender_id === userId
          const image = assetUrl(m.image_url)
          return (
            <li key={m.id} className={`flex flex-col gap-1 ${mine ? 'items-end' : 'items-start'}`}>
              <div
                className={`flex max-w-[80%] flex-col gap-2 rounded-3xl p-1 ${
                  mine ? 'bg-primary text-text-on-dark' : 'bg-surface shadow-card'
                }`}
              >
                {image && (
                  // Fixed box: reserves its height before the photo loads, so
                  // the scroll to the newest message isn't cut short. Radius:
                  // the bubble's 24px minus its 4px padding, so the corners nest.
                  <img src={image} alt="Photo" className="aspect-[4/3] w-60 rounded-[20px] object-cover" />
                )}
                {m.body && <p className="px-3 py-1.5 break-words whitespace-pre-wrap">{m.body}</p>}
              </div>
              <p className="flex items-center gap-1 px-2 text-xs text-text-muted tabular-nums">
                <span className="sr-only">{mine ? 'You, ' : ''}</span>
                {formatTimeOrSlot(m.sent_at, now)}
                {/* The caller's own messages: one check sent, two read. */}
                {mine &&
                  (m.read_at ? (
                    <CheckCheck aria-label="Read" className="size-3.5 text-primary" />
                  ) : (
                    <Check aria-label="Sent" className="size-3.5" />
                  ))}
              </p>
            </li>
          )
        })}
      </ol>
    </div>
  )
}
