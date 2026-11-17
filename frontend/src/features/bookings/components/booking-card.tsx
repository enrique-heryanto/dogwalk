import { ChevronRight } from 'lucide-react'
import { Link, Navigate } from 'react-router'
import { Button, ButtonLink } from '@/components/ui/button'
import { FormAlert } from '@/components/ui/form-alert'
import { UserAvatar } from '@/components/user-avatar'
import { paths } from '@/config/paths'
import { formatSlot, formatTime } from '@/utils/format'
import { useContinuePayment } from '../hooks/use-continue-payment'
import { usePaymentCountdown } from '../hooks/use-payment-countdown'
import { needsReview, type SidedBooking } from '../status'
import { PaymentTimer } from './payment-timer'
import { Badge, StatusBadge } from './status-badge'

// One walk (Home's upcoming, history), worded from the caller's side of it. The row links to
// the booking; an unpaid one of the caller's also gets a pay strip under it,
// and a finished one they haven't reviewed a review strip (a button can't sit
// inside the link).
export function BookingCard({ booking }: { booking: SidedBooking }) {
  const { dog, owner, walker } = booking
  const live = booking.status === 'in_progress'
  const unpaid = booking.side === 'pet-owner' && booking.status === 'awaiting_payment'
  const unreviewed = needsReview(booking)
  // Not while unreviewed: the backend won't take a new booking until then.
  const rebookable = booking.side === 'pet-owner' && booking.status === 'completed' && !unreviewed

  const title =
    booking.side === 'pet-owner'
      ? live
        ? `${dog.name} is out with ${walker.name}`
        : `${dog.name} with ${walker.name}`
      : `Walking ${dog.name} for ${owner.name}`

  const when =
    live && booking.started_at
      ? `Started ${formatTime(booking.started_at)}`
      : formatSlot(booking.scheduled_at)

  return (
    <div
      className={`flex flex-col rounded-3xl bg-surface shadow-card motion-safe:transition-shadow has-[a:hover]:shadow-card-hover ${live ? 'ring-2 ring-primary' : ''}`}
    >
      <Link to={paths.booking(booking.id)} className="flex items-center gap-3 rounded-3xl p-4">
        <UserAvatar name={dog.name} avatarUrl={dog.avatar_url} />
        <div className="flex min-w-0 flex-1 flex-col gap-1.5">
          <p className="line-clamp-2 leading-snug font-bold">{title}</p>
          <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
            <StatusBadge status={booking.status} side={booking.side} />
            {unreviewed && <Badge tone="warning">Needs review</Badge>}
            <p className="text-helper text-text-muted">{when}</p>
          </div>
        </div>
        <ChevronRight className="size-5 shrink-0 text-text-placeholder" aria-hidden="true" />
      </Link>

      {unpaid && <PayStrip bookingId={booking.id} deadline={booking.payment_deadline_at} />}
      {unreviewed && <ReviewStrip booking={booking} />}
      {rebookable && (
        <div className="mx-4 mb-4 flex items-center justify-between gap-2 rounded-2xl bg-surface-muted p-2 pl-3">
          <p className="min-w-0 text-helper font-bold text-text-muted">
            Walk {dog.name} with {walker.name} again?
          </p>
          <ButtonLink to={paths.bookAgain(booking)} size="sm" variant="secondary" className="shrink-0">
            Book again
          </ButtonLink>
        </div>
      )}
    </div>
  )
}

// Time left to pay and Continue payment, for an unpaid booking on Home.
// Paid already (webhook still on its way): the payment-return page takes
// over and waits for it.
function PayStrip({ bookingId, deadline }: { bookingId: number; deadline: string }) {
  const { left, expired, hurry } = usePaymentCountdown(deadline)
  const payment = useContinuePayment(bookingId)

  if (payment.alreadyPaid) {
    return <Navigate to={`${paths.bookingPayment(bookingId)}?result=success`} />
  }

  if (expired) {
    return (
      <p className="mx-4 mb-4 rounded-2xl bg-surface-muted px-3 py-2.5 text-helper font-bold text-text-muted">
        Time to pay ran out
      </p>
    )
  }

  return (
    <div className="mx-4 mb-4 flex flex-col gap-2 rounded-2xl bg-apricot-soft p-2 pl-3">
      <div className="flex items-center justify-between gap-2">
        <PaymentTimer left={left} hurry={hurry} suffix="left" />
        <Button type="button" size="sm" className="shrink-0" loading={payment.paying} onClick={payment.start}>
          Continue payment
        </Button>
      </div>
      {payment.error && <FormAlert message={payment.error} />}
    </div>
  )
}

// Who to rate and a Review button, for a finished walk the caller hasn't
// reviewed. The owner rates the walker; the walker rates the owner and the dog.
function ReviewStrip({ booking }: { booking: SidedBooking }) {
  const prompt =
    booking.side === 'pet-owner'
      ? `How was the walk with ${booking.walker.name}?`
      : `Rate ${booking.owner.name} and ${booking.dog.name}`

  return (
    <div className="mx-4 mb-4 flex items-center justify-between gap-2 rounded-2xl bg-apricot-soft p-2 pl-3">
      <p className="min-w-0 text-helper font-bold text-link">{prompt}</p>
      <ButtonLink to={paths.bookingReview(booking.id)} size="sm" className="shrink-0">
        Review
      </ButtonLink>
    </div>
  )
}
