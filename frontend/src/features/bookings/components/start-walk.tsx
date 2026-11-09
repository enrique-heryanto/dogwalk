import { zodResolver } from '@hookform/resolvers/zod'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { useSWRConfig } from 'swr'
import { Button } from '@/components/ui/button'
import { FormAlert } from '@/components/ui/form-alert'
import { TextField } from '@/components/ui/text-field'
import { useNow } from '@/hooks/use-now'
import { ApiError } from '@/lib/api-client'
import { useFieldErrors } from '@/lib/form-errors'
import type { BookingListItem } from '@/types/api'
import { useStartBooking } from '../api'
import {
  type StartWalkValues,
  startOpensAt,
  startOpensMessage,
  startWalkErrorMessage,
  startWalkSchema,
} from '../start-walk'

// A confirmed walk, for its walker: Start walk, then the code the owner hands
// over at pickup (ST06). Disabled until shortly before the walk (by the
// device clock; the server decides). Once started, the booking's status
// moves on and the page stops showing this.
export function StartWalk({ booking }: { booking: BookingListItem }) {
  const [open, setOpen] = useState(false)
  const now = useNow(30_000)
  const opensAt = startOpensAt(booking)
  const tooEarly = now < opensAt

  return (
    <div className="flex flex-col gap-3 rounded-2xl bg-apricot-soft p-4">
      <div className="flex min-w-0 flex-col gap-0.5">
        <p className="text-sm font-bold text-text-label">Ready for pickup?</p>
        <p className="text-helper text-text-muted">
          {tooEarly
            ? startOpensMessage(opensAt, now)
            : `Enter the start code ${booking.owner.name} gives you when you pick up ${booking.dog.name}.`}
        </p>
      </div>

      {open && !tooEarly ? (
        <StartWalkForm booking={booking} opensAt={opensAt} onCancel={() => setOpen(false)} />
      ) : (
        <Button
          type="button"
          size="sm"
          className="self-start"
          disabled={tooEarly}
          onClick={() => setOpen(true)}
        >
          Start walk
        </Button>
      )}
    </div>
  )
}

function StartWalkForm({
  booking,
  opensAt,
  onCancel,
}: {
  booking: BookingListItem
  opensAt: number
  onCancel: () => void
}) {
  const start = useStartBooking(booking.id)
  const { mutate } = useSWRConfig()

  const form = useForm({
    resolver: zodResolver(startWalkSchema),
    defaultValues: { start_code: '' },
    mode: 'onTouched',
  })
  const { register, handleSubmit, setError, formState } = form
  const { errorFor, handleServerError } = useFieldErrors(form)

  const onSubmit = handleSubmit(async ({ start_code }: StartWalkValues) => {
    try {
      await start.trigger({ start_code })
    } catch (error) {
      // Started, cancelled or otherwise moved on since the page loaded:
      // refetch to show where it is now.
      if (error instanceof ApiError && error.code === 'booking_not_startable') {
        void mutate(`/bookings/${booking.id}`)
        void mutate('/bookings')
        return
      }
      const onField = handleServerError(error, {
        invalid_start_code: {
          field: 'start_code',
          message: `That code doesn't match. Check it with ${booking.owner.name}.`,
        },
      })
      if (onField) return
      setError('root.server', { message: startWalkErrorMessage(error, opensAt) })
    }
  })

  return (
    <form noValidate onSubmit={onSubmit} className="flex flex-col gap-3">
      <TextField
        label="Start code"
        inputMode="numeric"
        autoComplete="one-time-code"
        maxLength={6}
        autoFocus
        error={errorFor('start_code')}
        {...register('start_code')}
      />

      {formState.errors.root?.server?.message && (
        <FormAlert message={formState.errors.root.server.message} />
      )}

      <div className="flex gap-2">
        <Button type="submit" size="sm" loading={formState.isSubmitting}>
          Start walk
        </Button>
        <Button
          type="button"
          size="sm"
          variant="secondary"
          disabled={formState.isSubmitting}
          onClick={onCancel}
        >
          Cancel
        </Button>
      </div>
    </form>
  )
}
