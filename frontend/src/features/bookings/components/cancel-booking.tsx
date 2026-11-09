import { zodResolver } from '@hookform/resolvers/zod'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useSWRConfig } from 'swr'
import { Button } from '@/components/ui/button'
import { FormAlert } from '@/components/ui/form-alert'
import { TextAreaField } from '@/components/ui/textarea-field'
import { useNow } from '@/hooks/use-now'
import { ApiError } from '@/lib/api-client'
import { genericErrorMessage, useFieldErrors } from '@/lib/form-errors'
import type { BookingListItem, BookingSide } from '@/types/api'
import { useCancelBooking } from '../api'
import { type CancelValues, cancelSchema, ownerRefundPreview } from '../cancel'

// Cancelling a booking (ST05), behind a confirm step, from either side. The
// owner sees what they'd get back right now (it changes inside the late
// window, so it ticks) and may say why; the walker must say why, and the
// owner is refunded in full.
export function CancelBooking({ booking, side }: { booking: BookingListItem; side: BookingSide }) {
  const [confirming, setConfirming] = useState(false)
  const now = useNow(30_000)
  const isOwner = side === 'pet-owner'
  const preview = ownerRefundPreview(booking, now)

  return (
    <section
      aria-labelledby="cancel-booking-heading"
      className="flex flex-col gap-4 rounded-3xl bg-surface p-5 shadow-card"
    >
      <div className="flex flex-col gap-1">
        <h2 id="cancel-booking-heading" className="font-display text-lg font-extrabold">
          {isOwner ? 'Cancel booking' : "Can't make it?"}
        </h2>
        <p className="text-helper text-text-muted">
          {isOwner
            ? (preview.later ?? preview.now)
            : `If you cancel, ${booking.owner.name} gets a full refund. You'll need to tell them why.`}
        </p>
      </div>

      {confirming ? (
        <CancelForm
          booking={booking}
          isOwner={isOwner}
          refundNow={isOwner ? preview.now : undefined}
          onKeep={() => setConfirming(false)}
        />
      ) : (
        <Button type="button" variant="danger-soft" onClick={() => setConfirming(true)}>
          {isOwner ? 'Cancel booking' : 'Cancel walk'}
        </Button>
      )}
    </section>
  )
}

function CancelForm({
  booking,
  isOwner,
  refundNow,
  onKeep,
}: {
  booking: BookingListItem
  isOwner: boolean
  refundNow: string | undefined
  onKeep: () => void
}) {
  const cancel = useCancelBooking(booking.id)
  const { mutate } = useSWRConfig()
  const reasonRequired = `Tell ${booking.owner.name} why you're cancelling.`
  // The other side only hears about it once the booking was paid.
  const otherSide = isOwner ? (booking.paid_at ? booking.walker.name : null) : booking.owner.name

  const form = useForm({
    resolver: zodResolver(cancelSchema),
    defaultValues: { reason: '' },
    mode: 'onTouched',
  })
  const { register, handleSubmit, setError, setFocus, formState } = form
  const { errorFor, handleServerError } = useFieldErrors(form)

  const onSubmit = handleSubmit(async ({ reason }: CancelValues) => {
    if (!isOwner && !reason) {
      setError('reason', { message: reasonRequired })
      setFocus('reason')
      return
    }
    try {
      await cancel.trigger({ reason: reason || null })
    } catch (error) {
      const code = error instanceof ApiError ? error.code : undefined
      // Started, already cancelled or otherwise moved on since the page
      // loaded: refetch to show where it is now.
      if (code === 'booking_not_cancellable') {
        void mutate(`/bookings/${booking.id}`)
        void mutate('/bookings')
        return
      }
      if (
        handleServerError(error, {
          cancellation_reason_required: { field: 'reason', message: reasonRequired },
        })
      ) {
        return
      }
      setError('root.server', { message: genericErrorMessage(error) })
    }
  })

  return (
    <form noValidate onSubmit={onSubmit} className="flex flex-col gap-3">
      <TextAreaField
        label={isOwner ? 'Reason (optional)' : 'Why are you cancelling?'}
        hint={otherSide ? `${otherSide} will see this.` : undefined}
        rows={3}
        maxLength={500}
        autoFocus
        error={errorFor('reason')}
        {...register('reason')}
      />

      {refundNow && (
        <p role="status" className="text-sm font-bold">
          {refundNow}
        </p>
      )}

      {formState.errors.root?.server?.message && (
        <FormAlert message={formState.errors.root.server.message} />
      )}

      <div className="grid grid-cols-2 gap-3">
        <Button
          type="button"
          variant="secondary"
          disabled={formState.isSubmitting}
          onClick={onKeep}
        >
          {isOwner ? 'Keep booking' : 'Keep walk'}
        </Button>
        <Button type="submit" variant="danger" loading={formState.isSubmitting}>
          {isOwner ? 'Cancel booking' : 'Cancel walk'}
        </Button>
      </div>
    </form>
  )
}
