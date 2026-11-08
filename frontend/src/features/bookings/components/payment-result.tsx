import { CircleCheck, CircleX, Clock, LoaderCircle, type LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import { Button, ButtonLink } from '@/components/ui/button'
import { FormAlert } from '@/components/ui/form-alert'
import { paths } from '@/config/paths'
import type { BookingListItem } from '@/types/api'
import { formatRupiah, formatTime } from '@/utils/format'
import { statusBadge } from '../status'

type PaymentResultProps = {
  booking: BookingListItem
  // Still waiting for the payment webhook (back from a successful checkout,
  // or the API said it's paid but unconfirmed).
  confirming: boolean
  // Confirming has taken longer than we wait for.
  timedOut: boolean
  onPay: () => void
  paying: boolean
  payError: string | undefined
}

// Where the owner lands back from the payment provider: what happened to the
// payment, read from the booking's status (never from the redirect alone).
export function PaymentResult({
  booking,
  confirming,
  timedOut,
  onPay,
  paying,
  payError,
}: PaymentResultProps) {
  const viewBooking = <ButtonLink to={paths.booking(booking.id)}>View booking</ButtonLink>

  switch (booking.status) {
    case 'awaiting_payment':
      if (confirming && !timedOut) {
        return (
          <ResultCard
            icon={LoaderCircle}
            spin
            title="Confirming your payment…"
            text="This usually takes a few seconds. Keep this page open."
            live
          />
        )
      }
      if (confirming) {
        return (
          <ResultCard
            icon={Clock}
            title="Still confirming your payment"
            text="The payment provider hasn't confirmed it yet. It can take a minute; the booking updates on its own once it does."
            actions={viewBooking}
          />
        )
      }
      return (
        <ResultCard
          icon={CircleX}
          tone="warning"
          title="Payment not finished"
          text={`Your walk with ${booking.walker.name} is held until ${formatTime(booking.payment_deadline_at)}. Pay before then to send them the request.`}
          actions={
            <>
              {payError && <FormAlert message={payError} />}
              <Button type="button" loading={paying} onClick={onPay}>
                Pay {formatRupiah(booking.total_price)}
              </Button>
              <ButtonLink to={paths.home} variant="secondary">
                Not now
              </ButtonLink>
            </>
          }
        />
      )

    case 'pending':
      return (
        <ResultCard
          icon={CircleCheck}
          tone="positive"
          title="Payment received"
          text={
            booking.acceptance_deadline_at
              ? `We've sent your request to ${booking.walker.name}. They have until ${formatTime(booking.acceptance_deadline_at)} to accept.`
              : `We've sent your request to ${booking.walker.name}.`
          }
          actions={viewBooking}
          live
        />
      )

    case 'confirmed':
    case 'in_progress':
    case 'completed':
      return (
        <ResultCard
          icon={CircleCheck}
          tone="positive"
          title="Payment received"
          text={`${booking.walker.name} has accepted the walk.`}
          actions={viewBooking}
          live
        />
      )

    case 'payment_expired':
      return (
        <ResultCard
          icon={Clock}
          tone="warning"
          title="Payment window closed"
          text="The walk wasn't paid in time, so the slot was released. You can book again."
          actions={<ButtonLink to={paths.bookSchedule}>Book a walk</ButtonLink>}
        />
      )

    default:
      return (
        <ResultCard
          icon={CircleX}
          title={`This booking is ${statusBadge(booking.status).label.toLowerCase()}`}
          text="There's nothing to pay for it now."
          actions={viewBooking}
        />
      )
  }
}

const tones = {
  neutral: 'bg-surface-muted text-text-muted',
  positive: 'bg-apricot-soft text-primary',
  warning: 'bg-error-bg text-error',
}

function ResultCard({
  icon: Icon,
  spin = false,
  tone = 'neutral',
  title,
  text,
  actions,
  live = false,
}: {
  icon: LucideIcon
  spin?: boolean
  tone?: keyof typeof tones
  title: string
  text: string
  actions?: ReactNode
  // Announce it to screen readers when it replaces an earlier state.
  live?: boolean
}) {
  return (
    <section
      role={live ? 'status' : undefined}
      className="flex flex-col items-center gap-4 rounded-3xl bg-surface p-6 text-center shadow-card"
    >
      <span className={`flex size-14 items-center justify-center rounded-full ${tones[tone]}`}>
        <Icon className={`size-7 ${spin ? 'motion-safe:animate-spin' : ''}`} aria-hidden="true" />
      </span>
      <div className="flex flex-col gap-1">
        <h1 className="font-display text-2xl font-extrabold">{title}</h1>
        <p className="text-text-muted">{text}</p>
      </div>
      {actions && <div className="flex w-full flex-col gap-2">{actions}</div>}
    </section>
  )
}
