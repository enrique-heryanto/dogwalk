import { useEffect, useState } from 'react'
import { useSWRConfig } from 'swr'
import { ApiError } from '@/lib/api-client'
import { genericErrorMessage } from '@/lib/form-errors'
import { usePayBooking } from '../api'

// Pay for an unpaid booking: asks for its checkout (POST /bookings/:id/pay)
// and sends the owner there. Shared by the booking detail page, the Home
// booking card and the payment-return page.
//
// - payment_already_made: paid, the webhook just hasn't landed. alreadyPaid
//   turns on so the page can wait for it instead of offering Pay.
// - booking_not_payable: its status moved on (paid, expired, cancelled), so
//   the booking (and the /bookings list) is refetched to show that.
// - anything else: a message in error.
export function useContinuePayment(bookingId: number | null) {
  const pay = usePayBooking()
  const { mutate } = useSWRConfig()
  const [error, setError] = useState<string>()
  const [redirecting, setRedirecting] = useState(false)
  const [alreadyPaid, setAlreadyPaid] = useState(false)

  // Back from the provider can restore this page from the bfcache with
  // redirecting still on; clear it so Pay isn't stuck spinning.
  useEffect(() => {
    const onPageShow = (e: PageTransitionEvent) => {
      if (e.persisted) setRedirecting(false)
    }
    window.addEventListener('pageshow', onPageShow)
    return () => window.removeEventListener('pageshow', onPageShow)
  }, [])

  const start = async () => {
    if (bookingId === null) return
    setError(undefined)
    try {
      const { checkout_url } = await pay.trigger(bookingId)
      if (checkout_url) {
        setRedirecting(true)
        window.location.assign(checkout_url)
      } else {
        setError("The payment page didn't open. Try again.")
      }
    } catch (err) {
      const code = err instanceof ApiError ? err.code : undefined
      if (code === 'payment_already_made') {
        setAlreadyPaid(true)
      } else if (code === 'booking_not_payable') {
        void mutate(`/bookings/${bookingId}`)
        void mutate('/bookings')
      } else if (code === 'payment_window_expired') {
        setError('The time to pay for this walk has run out. Book it again to pick a new slot.')
      } else {
        setError(genericErrorMessage(err))
      }
    }
  }

  return {
    start: () => void start(),
    paying: pay.isMutating || redirecting,
    error,
    alreadyPaid,
  }
}
