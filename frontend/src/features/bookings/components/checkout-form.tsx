import { zodResolver } from '@hookform/resolvers/zod'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { Button } from '@/components/ui/button'
import { FormAlert } from '@/components/ui/form-alert'
import { TextAreaField } from '@/components/ui/textarea-field'
import { genericErrorMessage, useFieldErrors } from '@/lib/form-errors'
import { formatRupiah } from '@/utils/format'
import { type CreateBookingBody, useCreateBooking, usePayBooking } from '../api'
import { type CheckoutValues, checkoutSchema, createBookingErrorMessage } from '../checkout'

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
// held: Pay then retries the checkout for that booking instead of creating
// another one.
export function CheckoutForm({ booking, dogName, price }: CheckoutFormProps) {
  const create = useCreateBooking()
  const pay = usePayBooking()
  // The booking created without a checkout, to retry paying for.
  const [heldId, setHeldId] = useState<number | null>(null)
  // Set once the browser is leaving for the checkout, so the button stays busy.
  const [redirecting, setRedirecting] = useState(false)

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
    if (heldId !== null) {
      try {
        const { checkout_url } = await pay.trigger(heldId)
        if (checkout_url) goToCheckout(checkout_url)
      } catch (error) {
        setError('root.server', { message: genericErrorMessage(error) })
      }
      return
    }

    try {
      const { checkout_url, booking: created } = await create.trigger({
        ...booking,
        instructions: instructions || null,
      })
      if (checkout_url) {
        goToCheckout(checkout_url)
      } else {
        setHeldId(created.id)
        setError('root.server', {
          message:
            "Your walk is held, but the payment page didn't open. Try paying again.",
        })
      }
    } catch (error) {
      if (handleServerError(error)) return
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
        disabled={heldId !== null}
        error={errorFor('instructions')}
        {...register('instructions')}
      />

      {formState.errors.root?.server?.message && (
        <FormAlert message={formState.errors.root.server.message} />
      )}

      <div className="flex flex-col gap-2">
        <Button type="submit" loading={busy}>
          {heldId !== null ? 'Try payment again' : `Pay ${formatRupiah(price)}`}
        </Button>
        <p className="text-center text-helper text-text-muted">
          You&apos;ll pay on a secure checkout page. The walker has to accept before the walk is
          confirmed.
        </p>
      </div>
    </form>
  )
}
