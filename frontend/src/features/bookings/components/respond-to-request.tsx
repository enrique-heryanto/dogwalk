import { useState } from 'react'
import { Link } from 'react-router'
import { useSWRConfig } from 'swr'
import { Button } from '@/components/ui/button'
import { FormAlert } from '@/components/ui/form-alert'
import { paths } from '@/config/paths'
import { useNow } from '@/hooks/use-now'
import type { BookingListItem } from '@/types/api'
import { formatTime } from '@/utils/format'
import { useAcceptBooking, useRejectBooking } from '../api'
import { isPendingReview, isStaleRequest, minutesLeft, respondErrorMessage } from '../respond'

// A paid request, for its walker, on the booking's page (ST03, ST04): how
// long they have to answer, then Accept / Decline. Past the deadline (by the
// device clock; the server expires it) there's nothing left to answer. Once
// answered, the booking's status moves on and the page stops showing this.
export function RespondToRequest({ booking }: { booking: BookingListItem }) {
  const now = useNow(15_000)
  const deadline = booking.acceptance_deadline_at
  const owner = booking.owner.name

  if (deadline === null || now >= Date.parse(deadline)) {
    return (
      <div className="flex flex-col gap-0.5 rounded-2xl bg-surface-muted p-4" role="status">
        <p className="text-sm font-bold text-text-label">Time to answer ran out</p>
        <p className="text-helper text-text-muted">
          This request expires and {owner} is refunded in full.
        </p>
      </div>
    )
  }

  return (
    <div className="flex flex-col gap-3 rounded-2xl bg-apricot-soft p-4">
      <div className="flex min-w-0 flex-col gap-0.5">
        <p className="text-sm font-bold text-text-label">
          Answer by {formatTime(deadline)} · {minutesLeft(deadline, now)} min left
        </p>
        <p className="text-helper text-text-muted">
          If you don&apos;t, the request expires and {owner} is refunded.
        </p>
      </div>
      <RequestActions booking={booking} />
    </div>
  )
}

// Accept / Decline for one open request: on its page (RespondToRequest) and
// on the requests list (RequestCard). Declining refunds the owner, so it asks
// first. After an answer, the cached booking and /bookings catch up and the
// caller stops showing this; until then the buttons say what was done, so
// the request can't be answered twice.
export function RequestActions({ booking }: { booking: BookingListItem }) {
  const accept = useAcceptBooking(booking.id)
  const reject = useRejectBooking(booking.id)
  const { mutate } = useSWRConfig()
  const [confirmingDecline, setConfirmingDecline] = useState(false)
  const [answered, setAnswered] = useState<'accepted' | 'declined' | null>(null)
  const [error, setError] = useState<unknown>(undefined)
  const busy = accept.isMutating || reject.isMutating

  const respond = async (action: 'accept' | 'reject') => {
    setError(undefined)
    try {
      await (action === 'accept' ? accept : reject).trigger()
      setAnswered(action === 'accept' ? 'accepted' : 'declined')
    } catch (err) {
      setError(err)
      setConfirmingDecline(false)
      if (isStaleRequest(err)) {
        void mutate(`/bookings/${booking.id}`)
        void mutate('/bookings')
      }
    }
  }

  if (answered) {
    return (
      <p className="text-sm font-bold text-text-label" role="status">
        {answered === 'accepted' ? 'Accepted' : 'Declined'}
      </p>
    )
  }

  return (
    <div className="flex flex-col gap-3">
      {confirmingDecline ? (
        <div className="flex flex-col gap-2">
          <p className="text-helper text-text-muted">
            Decline this request? {booking.owner.name} gets a full refund.
          </p>
          <div className="flex flex-wrap gap-2">
            <Button
              type="button"
              size="sm"
              variant="danger"
              loading={reject.isMutating}
              onClick={() => void respond('reject')}
            >
              Decline
            </Button>
            <Button
              type="button"
              size="sm"
              variant="secondary"
              disabled={busy}
              onClick={() => setConfirmingDecline(false)}
            >
              Keep
            </Button>
          </div>
        </div>
      ) : (
        <div className="flex flex-wrap gap-2">
          <Button
            type="button"
            size="sm"
            loading={accept.isMutating}
            disabled={busy}
            onClick={() => void respond('accept')}
          >
            Accept
          </Button>
          <Button
            type="button"
            size="sm"
            variant="danger-soft"
            disabled={busy}
            onClick={() => {
              setError(undefined)
              setConfirmingDecline(true)
            }}
          >
            Decline
          </Button>
        </div>
      )}

      {error !== undefined && (
        <FormAlert
          message={respondErrorMessage(error)}
          action={
            isPendingReview(error) && (
              <Link to={paths.history} className="font-bold underline underline-offset-2">
                Go to reviews
              </Link>
            )
          }
        />
      )}
    </div>
  )
}
