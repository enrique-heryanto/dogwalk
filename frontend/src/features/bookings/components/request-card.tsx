import { ChevronRight } from 'lucide-react'
import { Link } from 'react-router'
import { paths } from '@/config/paths'
import type { BookingListItem } from '@/types/api'
import { type Point, RequestSummary } from './request-summary'
import { RequestActions } from './respond-to-request'

type RequestCardProps = {
  // An open request (isOpenRequest).
  request: BookingListItem
  origin: Point | null
  now: number
}

// One request on the requests list: the summary, a way to its page (the
// owner's and dog's reviews, instructions, the pickup map), and Accept /
// Decline right here, outside the link (a button can't sit inside one).
export function RequestCard({ request, origin, now }: RequestCardProps) {
  return (
    <article
      aria-label={`Request from ${request.owner.name} for ${request.dog.name}`}
      className="flex flex-col gap-3 rounded-3xl bg-surface p-4 shadow-card"
    >
      <RequestSummary request={request} origin={origin} now={now} />
      <Link
        to={paths.booking(request.id)}
        className="flex items-center justify-between gap-2 rounded-2xl bg-canvas px-3 py-2.5 text-helper font-bold text-link hover:text-link-hover"
      >
        Details &amp; reviews
        <ChevronRight className="size-4 shrink-0" aria-hidden="true" />
      </Link>
      <RequestActions booking={request} />
    </article>
  )
}
