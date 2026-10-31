import type { ReactNode } from 'react'
import { SWRConfig } from 'swr'
import { ApiError, api } from '@/lib/api-client'

// SWR keys are API paths ("/dogs", "/bookings/12"), so one fetcher serves
// every useSWR call.
const fetcher = (path: string) => api.get(path)

export function AppProvider({ children }: { children: ReactNode }) {
  return (
    <SWRConfig
      value={{
        fetcher,
        // A 4xx won't change on retry (bad id, not yours, logged out), so only
        // retry network failures and 5xx.
        onErrorRetry: (error, _key, _config, revalidate, { retryCount }) => {
          if (error instanceof ApiError && error.status >= 400 && error.status < 500) return
          if (retryCount >= 3) return
          setTimeout(() => revalidate({ retryCount }), 2000 * 2 ** retryCount)
        },
      }}
    >
      {children}
    </SWRConfig>
  )
}
