import { CircleCheck } from 'lucide-react'
import { Navigate, useNavigate, useParams } from 'react-router'
import { type QueryLike, QueryState } from '@/components/query-state'
import { BackLink } from '@/components/ui/back-link'
import { ButtonLink } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { paths } from '@/config/paths'
import { isBookingNotFound, useBooking } from '@/features/bookings/api'
import { BookingNotFound } from '@/features/bookings/components/booking-not-found'
import { needsReview, sideOf, type SidedBooking } from '@/features/bookings/status'
import { useMe } from '@/features/profile/api'
import { ReviewForm } from '@/features/reviews/components/review-form'
import { isUnauthenticated } from '@/lib/api-client'
import { formatSlot } from '@/utils/format'
import { parseId } from '@/utils/route-params'

// `/bookings/:id/review`, from a History card's Review strip or a finished
// booking's page: the caller's post-walk review, from their side of the
// booking (owner rates the walker; walker rates the owner and the dog).
// Sending it goes to History, where any other walks still waiting on a
// review are listed first.
export default function BookingReviewRoute() {
  const id = parseId(useParams().id)
  const booking = useBooking(id)
  const me = useMe()
  const navigate = useNavigate()

  if ([booking, me].some((q) => isUnauthenticated(q.error))) {
    return <Navigate to={paths.login} replace />
  }

  const notFound = id === null || isBookingNotFound(booking.error)

  const sided: QueryLike<SidedBooking> = {
    data:
      booking.data && me.data ? { ...booking.data, side: sideOf(booking.data, me.data.id) } : undefined,
    error: booking.error ?? me.error,
    isLoading: booking.isLoading || me.isLoading,
    isValidating: booking.isValidating || me.isValidating,
    mutate: () => Promise.all([booking.mutate(), me.mutate()]),
  }

  return (
    <div className="mx-auto flex w-full max-w-app flex-col gap-6">
      <header className="flex items-center gap-4">
        <BackLink to={id === null ? paths.history : paths.booking(id)} />
      </header>

      {notFound ? (
        <BookingNotFound />
      ) : (
        <QueryState
          query={sided}
          what="this walk"
          placeholder={
            <div className="flex flex-col gap-4">
              <Skeleton className="h-16" />
              <Skeleton className="h-64" />
            </div>
          }
        >
          {(b) => (
            <div className="flex flex-col gap-4">
              <div className="flex flex-col gap-1">
                <h1 className="font-display text-2xl font-extrabold">Review your walk</h1>
                <p className="text-helper text-text-muted">
                  #{b.code} · {b.dog.name} · {formatSlot(b.scheduled_at)}
                </p>
              </div>
              {needsReview(b) ? (
                <ReviewForm
                  bookingId={b.id}
                  side={b.side}
                  person={b.side === 'pet-owner' ? b.walker : b.owner}
                  dog={b.dog}
                  onDone={() => void navigate(paths.history, { replace: true })}
                />
              ) : (
                <NotReviewable booking={b} />
              )}
            </div>
          )}
        </QueryState>
      )}
    </div>
  )
}

// A walk with nothing to review: the caller's side already did, or it isn't
// finished (still on, or it never happened).
function NotReviewable({ booking }: { booking: SidedBooking }) {
  const done = booking.status === 'completed'
  return (
    <div className="flex flex-col items-center gap-3 rounded-3xl bg-surface p-6 text-center shadow-card">
      <span className="flex size-12 items-center justify-center rounded-full bg-apricot-soft text-primary">
        <CircleCheck className="size-6" aria-hidden="true" />
      </span>
      <div>
        <p className="font-display text-xl font-extrabold">
          {done ? "You've reviewed this walk" : 'Nothing to review yet'}
        </p>
        <p className="text-helper text-text-muted">
          {done ? 'Thanks for the feedback.' : 'Walks can be reviewed once they finish.'}
        </p>
      </div>
      <ButtonLink to={done ? paths.history : paths.booking(booking.id)} className="mt-2 w-full">
        {done ? 'Back to your walks' : 'See the booking'}
      </ButtonLink>
    </div>
  )
}
