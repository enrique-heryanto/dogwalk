import type { ReactNode } from 'react'
import type { SWRResponse } from 'swr'
import { ApiError } from '@/lib/api-client'

export type QueryLike<T> = Pick<SWRResponse<T>, 'data' | 'error' | 'isLoading' | 'isValidating'> & {
  mutate: () => Promise<unknown>
}

// Renders one SWR query's state, in this order:
//  1. data, whenever there is some. SWR keeps the last good data when a
//     background revalidation (tab focus, reconnect) fails, so stale content
//     stays up instead of being swapped for an error.
//  2. the error, with a retry, when there's no data to show.
//  3. the placeholder while the first load is in flight.
// children gets the data already narrowed to T.
export function QueryState<T>({
  query,
  what,
  placeholder,
  children,
}: {
  query: QueryLike<T>
  // Completes "Couldn't load …", e.g. "your dogs".
  what: string
  placeholder: ReactNode
  children: (data: T) => ReactNode
}) {
  if (query.data !== undefined) return children(query.data)
  if (query.error) {
    return (
      <LoadError
        error={query.error}
        what={what}
        retrying={query.isValidating}
        onRetry={() => void query.mutate()}
      />
    )
  }
  if (query.isLoading) return placeholder
  return null
}

function LoadError({
  error,
  what,
  retrying,
  onRetry,
}: {
  error: unknown
  what: string
  retrying: boolean
  onRetry: () => void
}) {
  // Never show the server's message (it may be reworded); branch on the kind.
  const offline = error instanceof ApiError && error.code === 'network_error'

  return (
    <div
      role="alert"
      className="flex w-full flex-col items-start gap-1 rounded-3xl bg-error-bg p-4 text-helper text-error"
    >
      <p>
        {offline
          ? `Couldn't load ${what}: can't reach the server. Check your connection.`
          : `Couldn't load ${what}.`}
      </p>
      <button
        type="button"
        onClick={onRetry}
        disabled={retrying}
        className="-mx-2 min-h-11 rounded-pill px-2 font-bold text-link underline hover:text-link-hover disabled:no-underline disabled:opacity-60"
      >
        {retrying ? 'Retrying…' : 'Try again'}
      </button>
    </div>
  )
}
