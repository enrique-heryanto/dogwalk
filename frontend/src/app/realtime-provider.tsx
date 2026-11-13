import { type ReactNode, useCallback, useEffect, useRef } from 'react'
import { useSWRConfig } from 'swr'
import { env } from '@/config/env'
import { RealtimeContext, type RealtimeListener } from '@/lib/realtime'

const eventsUrl = `${env.apiUrl}/api/v1/events`

// Keeps the signed-in user's one SSE stream open and hands its events to
// useRealtimeEvent listeners by name. Mounted by SignedInShell, so the stream
// only exists while a signed-in page is on screen.
export function RealtimeProvider({ children }: { children: ReactNode }) {
  const { mutate } = useSWRConfig()
  const listeners = useRef(new Map<string, Set<RealtimeListener>>())
  const source = useRef<EventSource | null>(null)

  const dispatch = useCallback((e: MessageEvent<string>) => {
    const data: unknown = JSON.parse(e.data)
    listeners.current.get(e.type)?.forEach((listener) => listener(data))
  }, [])

  const subscribe = useCallback(
    (type: string, listener: RealtimeListener) => {
      let set = listeners.current.get(type)
      if (!set) {
        set = new Set()
        listeners.current.set(type, set)
        // Named SSE events only reach listeners added by that name, never
        // onmessage. Null before the first connect, which adds every type.
        source.current?.addEventListener(type, dispatch)
      }
      set.add(listener)
      return () => {
        set.delete(listener)
      }
    },
    [dispatch],
  )

  useEffect(() => {
    let es: EventSource
    let retry: ReturnType<typeof setTimeout> | undefined
    let failures = 0
    let opened = false

    const connect = () => {
      es = new EventSource(eventsUrl, { withCredentials: true })
      source.current = es
      for (const type of listeners.current.keys()) es.addEventListener(type, dispatch)

      es.onopen = () => {
        // The server doesn't replay events, so refetch whatever changed while
        // the stream was down. The first open follows the pages' own fetches.
        if (opened) void mutate(() => true)
        opened = true
        failures = 0
      }
      es.onerror = () => {
        // CONNECTING: the browser is already retrying on its own. CLOSED: it
        // gave up after a non-200 answer (the gateway's 502 while the API
        // restarts, or a 401), so reconnect ourselves with backoff.
        // shortcut: an expired session also retries (at most once a minute)
        // until the user leaves the signed-in pages; stop on 401 once there's
        // an auth guard.
        if (es.readyState !== EventSource.CLOSED) return
        retry = setTimeout(connect, Math.min(60_000, 2000 * 2 ** failures++))
      }
    }

    connect()
    return () => {
      clearTimeout(retry)
      es.close()
      source.current = null
    }
  }, [mutate, dispatch])

  return <RealtimeContext value={subscribe}>{children}</RealtimeContext>
}
