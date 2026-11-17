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
import { formatTime } from '@/utils/format'
import { useReportOwnerMissing, useStartBooking } from '../api'
import {
  canReportOwnerMissing,
  reportOwnerMissingErrorMessage,
  type StartWalkValues,
  startClosesAt,
  startOpensAt,
  startOpensMessage,
  startWalkErrorMessage,
  startWalkSchema,
} from '../start-walk'
import { isLate } from '../status'

// A confirmed walk, for its walker: Start walk, then the code the owner hands
// over at pickup (ST06). Only open from shortly before the walk until its slot
// ends (by the device clock; the server decides): before, the button is
// disabled; after, the walk is a no-show and there's nothing to start. A late
// walk (is_late) says so. From the scheduled time until they'd be late, the
// walker can also tap "I'm here, owner isn't": the owner then has until
// owner_deadline_at to hand over the code, or the walk is cancelled and the
// owner refunded (the walker earns nothing, so there's nothing to fake). After
// too many wrong codes (start_attempts_left 0) the walk can't be started. Once started, the booking's status moves on and
// the page stops showing this.
export function StartWalk({ booking }: { booking: BookingListItem }) {
  const [open, setOpen] = useState(false)
  const now = useNow(30_000)
  const report = useReportOwnerMissing(booking.id)
  const opensAt = startOpensAt(booking)
  const tooEarly = now < opensAt
  const owner = booking.owner.name
  const waiting = booking.owner_deadline_at !== null
  const late = isLate(booking, now)

  if (booking.start_attempts_left === 0) {
    return (
      <div className="flex flex-col gap-0.5 rounded-2xl bg-apricot-soft p-4" role="status">
        <p className="text-sm font-bold text-error">Too many wrong codes</p>
        <p className="text-helper text-text-muted">
          This walk can't be started any more. It will be cancelled at{' '}
          {formatTime(new Date(startClosesAt(booking)).toISOString())} and {owner} refunded in full.
        </p>
      </div>
    )
  }

  if (now >= startClosesAt(booking)) {
    return (
      <div className="flex flex-col gap-0.5 rounded-2xl bg-apricot-soft p-4" role="status">
        <p className="text-sm font-bold text-error">
          {waiting ? `${owner} didn't show up` : 'Too late to start'}
        </p>
        <p className="text-helper text-text-muted">
          {waiting
            ? `The walk will be cancelled and ${owner} refunded in full.`
            : `This walk's time slot is over, so it can't be started any more. It will be cancelled and ${owner} refunded in full.`}
        </p>
      </div>
    )
  }

  const showReport = !open && canReportOwnerMissing(booking, now)

  return (
    <div className="flex flex-col gap-3 rounded-2xl bg-apricot-soft p-4">
      <div className="flex min-w-0 flex-col gap-0.5">
        {waiting ? (
          <p className="text-sm font-bold text-text-label">Waiting for {owner}</p>
        ) : late ? (
          <p className="text-sm font-bold text-error">You're late for this walk</p>
        ) : (
          <p className="text-sm font-bold text-text-label">Ready for pickup?</p>
        )}
        <p className="text-helper text-text-muted">
          {tooEarly
            ? startOpensMessage(opensAt, now)
            : `Enter the start code ${owner} gives you when you pick up ${booking.dog.name}.`}
        </p>
        {waiting && booking.owner_deadline_at && (
          <p className="text-helper text-text-muted">
            If they don't hand it over by {formatTime(booking.owner_deadline_at)}, the walk is
            cancelled and {owner} refunded in full.
          </p>
        )}
        {late && (
          <p className="text-helper text-text-muted">
            Start as soon as you can: {owner} may cancel, and a late walk pays less.
          </p>
        )}
      </div>

      {open && !tooEarly ? (
        <StartWalkForm booking={booking} opensAt={opensAt} onCancel={() => setOpen(false)} />
      ) : (
        <div className="flex flex-wrap gap-2">
          <Button type="button" size="sm" disabled={tooEarly} onClick={() => setOpen(true)}>
            Start walk
          </Button>
          {showReport && (
            <Button
              type="button"
              size="sm"
              variant="secondary"
              loading={report.isMutating}
              onClick={() => void report.trigger().catch(() => {})}
            >
              I'm here, {owner} isn't
            </Button>
          )}
        </div>
      )}

      {report.error !== undefined && !waiting && (
        <FormAlert message={reportOwnerMissingErrorMessage(report.error)} />
      )}
    </div>
  )
}

// The error replaces the field's hint, so it carries the count. The server
// just used up one of the tries the booking (fetched before it) showed.
function triesLeftAfterMiss(left: number | null) {
  if (left === null) return ''
  const after = Math.max(left - 1, 0)
  return ` ${after} ${after === 1 ? 'try' : 'tries'} left.`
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
      const code = error instanceof ApiError ? error.code : undefined
      // Started, cancelled or out of tries since the page loaded, or a wrong
      // code used up a try: refetch to show where it is now.
      if (code === 'booking_not_startable' || code === 'start_code_locked' || code === 'invalid_start_code') {
        void mutate(`/bookings/${booking.id}`)
        void mutate('/bookings')
      }
      if (code === 'booking_not_startable' || code === 'start_code_locked') return
      const onField = handleServerError(error, {
        invalid_start_code: {
          field: 'start_code',
          message: `That code doesn't match. Check it with ${booking.owner.name}.${triesLeftAfterMiss(booking.start_attempts_left)}`,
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
        hint={
          booking.start_attempts_left === null
            ? undefined
            : `${booking.start_attempts_left} ${booking.start_attempts_left === 1 ? 'try' : 'tries'} left`
        }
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
