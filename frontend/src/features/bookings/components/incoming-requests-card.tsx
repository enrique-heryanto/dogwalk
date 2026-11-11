import { ButtonLink } from '@/components/ui/button'
import { paths } from '@/config/paths'
import type { BookingListItem } from '@/types/api'
import { type Point, RequestSummary } from './request-summary'

type IncomingRequestsCardProps = {
  // Non-empty, most urgent first (see incomingRequests).
  requests: BookingListItem[]
  // The walker's own location, for "1.2 km away"; null if they haven't set one.
  origin: Point | null
  now: number
}

// The walker's paid requests waiting on accept/reject: the most urgent one in
// full, and a button to review them all.
export function IncomingRequestsCard({ requests, origin, now }: IncomingRequestsCardProps) {
  return (
    <section
      aria-labelledby="incoming-heading"
      className="flex flex-col gap-3 rounded-3xl bg-surface p-4 shadow-card"
    >
      <h2 id="incoming-heading" className="font-display text-lg font-extrabold">
        Incoming requests
      </h2>

      <div className="rounded-2xl bg-canvas p-3">
        <RequestSummary request={requests[0]!} origin={origin} now={now} />
      </div>

      <ButtonLink to={paths.walkerRequests}>
        Review {requests.length} {requests.length === 1 ? 'request' : 'requests'}
      </ButtonLink>
    </section>
  )
}
