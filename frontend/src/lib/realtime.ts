import { createContext, useContext, useEffect, useEffectEvent } from 'react'
import type { BookingChanged, ChatRead, Message } from '@/types/api'

// Payload of each server event by name (the SSE `event:` field), pushed over
// the one stream app/realtime-provider.tsx keeps open while signed in.
// Mirrors the server's list in internal/realtime/doc.go. Payload types live
// in types/api.ts with the other API entities.
export type RealtimeEvents = {
  'chat.message': Message
  'chat.read': ChatRead
  'booking.changed': BookingChanged
}

export type RealtimeListener = (data: unknown) => void

// Adds a listener for one event type; returns the function that removes it.
export type Subscribe = (type: string, listener: RealtimeListener) => () => void

export const RealtimeContext = createContext<Subscribe | null>(null)

// Calls handler with each `type` event's payload while the component is
// mounted. handler can be an inline function: it always sees the latest
// props without resubscribing. Events only patch or revalidate SWR caches;
// a reconnect already revalidates everything, since missed events aren't
// replayed.
export function useRealtimeEvent<K extends keyof RealtimeEvents>(
  type: K,
  handler: (data: RealtimeEvents[K]) => void,
) {
  const subscribe = useContext(RealtimeContext)
  const onEvent = useEffectEvent((data: unknown) => handler(data as RealtimeEvents[K]))

  useEffect(() => {
    if (!subscribe) throw new Error('useRealtimeEvent needs a RealtimeProvider above it')
    return subscribe(type, (data) => onEvent(data))
  }, [subscribe, type])
}
