import { zodResolver } from '@hookform/resolvers/zod'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { Link, useNavigate } from 'react-router'
import { Button } from '@/components/ui/button'
import { FormAlert } from '@/components/ui/form-alert'
import { TextAreaField } from '@/components/ui/textarea-field'
import { paths } from '@/config/paths'
import { ApiError } from '@/lib/api-client'
import { useFieldErrors } from '@/lib/form-errors'
import { formatRupiah } from '@/utils/format'
import { type CreateBookingBody, useCreateBooking } from '../api'
import {
  type CheckoutValues,
  checkoutFailedState,
  checkoutSchema,
  createBookingErrorMessage,
} from '../checkout'

type CheckoutFormProps = {
  // Everything POST /bookings needs except the instructions typed here.
  booking: Omit<CreateBookingBody, 'instructions'>
  dogName: string
  price: number
}

// Instructions for the walker, then Pay: creates the booking (holding the
// walker's slot) and sends the owner to the payment provider's checkout.
// The provider sends them back to /bookings/:id/payment afterwards.
//
// If the booking was created but the checkout didn't open, the slot is still
// held: the owner lands on that booking's page (replacing checkout in history,
// so Back can't book it twice), which says so and offers Continue payment.
export function CheckoutForm({ booking, dogName, price }: CheckoutFormProps) {
  const create = useCreateBooking()
  const navigate = useNavigate()
  // Set once the browser is leaving for the checkout, so the button stays busy.
  const [redirecting, setRedirecting] = useState(false)
  // The last failure was pending_review: the alert links to History, where
  // the walks to review are listed first.
  const [reviewsDue, setReviewsDue] = useState(false)

  const form = useForm({
    resolver: zodResolver(checkoutSchema),
    defaultValues: { instructions: '' },
    mode: 'onTouched',
  })
  const { register, handleSubmit, setError, formState } = form
  const { errorFor, handleServerError } = useFieldErrors(form)

  const goToCheckout = (url: string) => {
    setRedirecting(true)
    window.location.assign(url)
  }

  const onSubmit = handleSubmit(async ({ instructions }: CheckoutValues) => {
    setReviewsDue(false)
    try {
      const { checkout_url, booking: created } = await create.trigger({
        ...booking,
        instructions: instructions || null,
      })
      if (checkout_url) {
        goToCheckout(checkout_url)
      } else {
        void navigate(paths.booking(created.id), { replace: true, state: checkoutFailedState })
      }
    } catch (error) {
      if (handleServerError(error)) return
      setReviewsDue(error instanceof ApiError && error.code === 'pending_review')
      setError('root.server', { message: createBookingErrorMessage(error, dogName) })
    }
  })

  const busy = formState.isSubmitting || redirecting

  return (
    <form
      noValidate
      onSubmit={onSubmit}
      className="flex flex-col gap-5 rounded-3xl bg-surface p-5 shadow-card"
    >
      <TextAreaField
        label="Instructions for the walker"
        hint="Optional: gate codes, where the leash is, anything they should know."
        rows={4}
        maxLength={2000}
        error={errorFor('instructions')}
        {...register('instructions')}
      />

      {formState.errors.root?.server?.message && (
        <FormAlert
          message={formState.errors.root.server.message}
          action={
            reviewsDue && (
              <Link to={paths.history} className="font-bold underline underline-offset-2">
                Go to reviews
              </Link>
            )
          }
        />
      )}

      <div className="flex flex-col gap-2">
        <Button type="submit" loading={busy}>
          Pay {formatRupiah(price)}
        </Button>
        <p className="text-center text-helper text-text-muted">
          You&apos;ll pay on a secure checkout page. The walker has to accept before the walk is
          confirmed.
        </p>
      </div>
    </form>
  )
}
