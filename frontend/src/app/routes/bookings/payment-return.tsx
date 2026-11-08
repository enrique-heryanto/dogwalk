import { useEffect, useState } from 'react'
import { Navigate, useParams, useSearchParams } from 'react-router'
import { useSWRConfig } from 'swr'
import { QueryState } from '@/components/query-state'
import { BackLink } from '@/components/ui/back-link'
import { Skeleton } from '@/components/ui/skeleton'
import { paths } from '@/config/paths'
import { isBookingNotFound, useBooking } from '@/features/bookings/api'
import { BookingNotFound } from '@/features/bookings/components/booking-not-found'
import { PaymentResult } from '@/features/bookings/components/payment-result'
import { useContinuePayment } from '@/features/bookings/hooks/use-continue-payment'
import { isUnauthenticated } from '@/lib/api-client'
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
  const pay = useContinuePayment(id)
  const confirming = params.get('result') === 'success' || pay.alreadyPaid
  const booking = useBooking(id, { poll: confirming })
  const timedOut = useTimeout(confirming, CONFIRM_TIMEOUT_MS)

  // Once the payment's settled, the dashboard's list is stale.
  const { mutate } = useSWRConfig()
  const status = booking.data?.status
  useEffect(() => {
    if (status && status !== 'awaiting_payment') void mutate('/bookings')
  }, [status, mutate])

  if (isUnauthenticated(booking.error)) return <Navigate to={paths.login} replace />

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
              onPay={pay.start}
              paying={pay.paying}
              payError={pay.error}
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
