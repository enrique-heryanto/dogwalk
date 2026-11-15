import useSWR from 'swr'
import useSWRInfinite from 'swr/infinite'
import useSWRMutation from 'swr/mutation'
import { api, ApiError } from '@/lib/api-client'
import { genericErrorMessage } from '@/lib/form-errors'
import { photoErrorMessage } from '@/lib/image'
import type { ChatPage, Message, MessagePage, UnreadCount } from '@/types/api'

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

// How many messages wait on the caller across their open chats.
export function useUnreadCount() {
  return useSWR<UnreadCount>('/chats/unread')
}

// One booking's thread, newest first, a page (20) at a time: setSize(size + 1)
// loads older messages. null id: nothing is fetched.
export function useMessages(bookingId: number | null) {
  return useSWRInfinite<MessagePage>((index, previous: MessagePage | null) => {
    if (bookingId === null) return null
    if (index === 0) return `/bookings/${bookingId}/messages`
    if (previous?.next_cursor == null) return null
    return `/bookings/${bookingId}/messages?before=${previous.next_cursor}`
  })
}

// Cache updater for useMessages' mutate: m goes in front of the newest page.
// The sender gets their own chat.message event too, so one already loaded
// (by the POST's response or the event, whichever came first) is skipped.
export const addMessage =
  (m: Message) =>
  (pages: MessagePage[] | undefined): MessagePage[] | undefined => {
    if (!pages?.length) return pages
    if (pages.some((p) => p.messages.some((x) => x.id === m.id))) return pages
    const [first, ...rest] = pages
    return [{ ...first, messages: [m, ...first.messages] }, ...rest]
  }

export type SendMessageBody = { body: string; photo: File | null }

// POST /bookings/:id/messages (multipart): text, a photo, or both. The thread
// cache is updated by the caller with addMessage.
export function useSendMessage(bookingId: number | null) {
  return useSWRMutation<Message, unknown, string | null, SendMessageBody>(
    bookingId === null ? null : `/bookings/${bookingId}/messages`,
    (path, { arg }) => {
      const form = new FormData()
      if (arg.body.trim()) form.append('body', arg.body)
      if (arg.photo) form.append('photo', arg.photo)
      return api.post<Message>(path, form)
    },
  )
}

// Copy for a failed send. Branches on the code, never the server's message.
export function sendErrorMessage(error: unknown) {
  if (error instanceof ApiError) {
    if (error.code === 'chat_closed') return 'This chat has closed, so messages can no longer be sent.'
    if (error.code === 'message_empty') return 'Write a message or add a photo.'
  }
  return photoErrorMessage(error) ?? genericErrorMessage(error)
}
