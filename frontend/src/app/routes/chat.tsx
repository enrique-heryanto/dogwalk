import { Navigate } from 'react-router'
import { QueryState } from '@/components/query-state'
import { Skeleton } from '@/components/ui/skeleton'
import { paths } from '@/config/paths'
import { useChats } from '@/features/chat/api'
import { ChatList } from '@/features/chat/components/chat-list'
import { isUnauthenticated } from '@/lib/api-client'
import { useRealtimeEvent } from '@/lib/realtime'

// `/chat`, the nav's Chat tab: the caller's open chats (GET /chats), a page at
// a time. A chat.message event refetches the loaded pages, which moves that
// chat to the top and updates its unread count; chat.read refetches them too,
// so a thread read in another tab drops its count.
export default function ChatRoute() {
  const chats = useChats()
  const hasMore = chats.data?.at(-1)?.next_cursor != null
  const loadingMore = chats.size > (chats.data?.length ?? 0)

  useRealtimeEvent('chat.message', () => void chats.mutate())
  useRealtimeEvent('chat.read', () => void chats.mutate())

  if (isUnauthenticated(chats.error)) return <Navigate to={paths.login} replace />

  return (
    <div className="flex flex-col gap-6">
      <header className="flex min-h-12 items-center">
        <h1 className="font-display text-2xl font-extrabold md:text-3xl">Chats</h1>
      </header>

      <QueryState
        query={chats}
        what="your chats"
        placeholder={
          <div className="flex flex-col gap-3">
            <Skeleton className="h-[82px]" />
            <Skeleton className="h-[82px]" />
            <Skeleton className="h-[82px]" />
          </div>
        }
      >
        {(pages) => (
          <ChatList
            chats={pages.flatMap((page) => page.chats)}
            hasMore={hasMore}
            loadingMore={loadingMore}
            onMore={() => void chats.setSize(chats.size + 1)}
          />
        )}
      </QueryState>
    </div>
  )
}
