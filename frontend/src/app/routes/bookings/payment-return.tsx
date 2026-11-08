import { useEffect, useState } from 'react'
import { Navigate, useParams, useSearchParams } from 'react-router'
import { useSWRConfig } from 'swr'
import { QueryState } from '@/components/query-state'
import { BackLink } from '@/components/ui/back-link'
import { Skeleton } from '@/components/ui/skeleton'
import { paths } from '@/config/paths'
import { isBookingNotFound, useBooking, usePayBooking } from '@/features/bookings/api'
import { BookingNotFound } from '@/features/bookings/components/booking-not-found'
import { PaymentResult } from '@/features/bookings/components/payment-result'
import { ApiError, isUnauthenticated } from '@/lib/api-client'
import { genericErrorMessage } from '@/lib/form-errors'
import { parseId } from '@/utils/route-params'

// How long to keep polling for the payment webhook before saying it's slow.
const CONFIRM_TIMEOUT_MS = 60_000

// Where the payment provider sends the owner back:
// /bookings/:id/payment?result=success|cancel. The redirect isn't proof of
// payment, so the page reads the booking: after a success it polls until the
// webhook moves it out of awaiting_payment; after a cancel it offers to pay
// again while the slot is still held.
export default function PaymentReturnRoute() {
  const id = parseId(useParams().id)
  const [params] = useSearchParams()
  // Pay said the payment went through but isn't confirmed yet.
  const [alreadyPaid, setAlreadyPaid] = useState(false)
  const confirming = params.get('result') === 'success' || alreadyPaid
  const booking = useBooking(id, { poll: confirming })
  const timedOut = useTimeout(confirming, CONFIRM_TIMEOUT_MS)

  const pay = usePayBooking()
  const [payError, setPayError] = useState<string>()
  const [redirecting, setRedirecting] = useState(false)

  // Once the payment's settled, the dashboard's list is stale.
  const { mutate } = useSWRConfig()
  const status = booking.data?.status
  useEffect(() => {
    if (status && status !== 'awaiting_payment') void mutate('/bookings')
  }, [status, mutate])

  if (isUnauthenticated(booking.error)) return <Navigate to={paths.login} replace />

  const onPay = async () => {
    if (id === null) return
    setPayError(undefined)
    try {
      const { checkout_url } = await pay.trigger(id)
      if (checkout_url) {
        setRedirecting(true)
        window.location.assign(checkout_url)
      }
    } catch (error) {
      const code = error instanceof ApiError ? error.code : undefined
      if (code === 'payment_already_made') {
        setAlreadyPaid(true)
      } else if (code === 'booking_not_payable') {
        // Its status moved on (paid, expired, cancelled): show that instead.
        void booking.mutate()
      } else if (code === 'payment_window_expired') {
        setPayError('The time to pay for this walk has run out. Book it again to pick a new slot.')
      } else {
        setPayError(genericErrorMessage(error))
      }
    }
  }

  const notFound = id === null || isBookingNotFound(booking.error)

  return (
    <div className="flex flex-col gap-6">
      <header className="flex items-center gap-4">
        <BackLink to={paths.home} />
      </header>

      {notFound ? (
        <BookingNotFound />
      ) : (
        <QueryState query={booking} what="your booking" placeholder={<Skeleton className="h-72" />}>
          {(data) => (
            <PaymentResult
              booking={data}
              confirming={confirming}
              timedOut={timedOut}
              onPay={() => void onPay()}
              paying={pay.isMutating || redirecting}
              payError={payError}
            />
          )}
        </QueryState>
      )}
    </div>
  )
}

// True once `active` has been on for ms (resets when it turns off).
function useTimeout(active: boolean, ms: number) {
  const [done, setDone] = useState(false)
  useEffect(() => {
    if (!active) return
    const timer = setTimeout(() => setDone(true), ms)
    return () => {
      clearTimeout(timer)
      setDone(false)
    }
  }, [active, ms])
  return done
}
