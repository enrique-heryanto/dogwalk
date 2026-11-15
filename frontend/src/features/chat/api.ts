import useSWRInfinite from 'swr/infinite'
import type { ChatPage } from '@/types/api'

// The caller's open chats, latest activity first, a page (20) at a time:
// setSize(size + 1) loads the next one. The cursor is opaque and URL-safe, so
// it goes into the query string as is.
export function useChats() {
  return useSWRInfinite<ChatPage>((index, previous: ChatPage | null) => {
    if (index === 0) return '/chats'
    if (previous?.next_cursor == null) return null
    return `/chats?before=${previous.next_cursor}`
  })
}
