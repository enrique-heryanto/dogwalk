import { MessageCircle } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Navigate, useLocation, useNavigate, useParams } from 'react-router'
import { LocationMap } from '@/components/location-map'
import { type QueryLike, QueryState } from '@/components/query-state'
import { BackLink } from '@/components/ui/back-link'
import { ButtonLink } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { paths } from '@/config/paths'
import { isBookingNotFound, useBooking } from '@/features/bookings/api'
import { BookingDetails } from '@/features/bookings/components/booking-details'
import { BookingNotFound } from '@/features/bookings/components/booking-not-found'
import { isCheckoutFailedState } from '@/features/bookings/checkout'
import { useContinuePayment } from '@/features/bookings/hooks/use-continue-payment'
import { sideOf } from '@/features/bookings/status'
import { useMe } from '@/features/profile/api'
import { RequesterReviews } from '@/features/reviews/components/requester-reviews'
import { isUnauthenticated } from '@/lib/api-client'
import type { BookingListItem } from '@/types/api'
import { parseId } from '@/utils/route-params'

// One booking, from either side of it: the pickup point on a map first, then
// its details. Which side the caller is on comes from their id (/me) against
// the booking's owner_id/walker_id, so the page waits for both.
//
// An unpaid booking's owner can continue payment from here. If it turns out
// to be paid already (webhook still on its way), the payment-return page
// takes over and waits for the confirmation. Checkout lands here too when the
// booking was made but its payment page didn't open, and the page says so.
// A paid request's walker also gets the owner's and the dog's reviews (ST03),
// to weigh Accept against Decline.
export default function BookingDetailRoute() {
  const id = parseId(useParams().id)
  const booking = useBooking(id)
  const me = useMe()
  const payment = useContinuePayment(id)
  const checkoutFailed = useCheckoutFailedNotice()

  if ([booking, me].some((q) => isUnauthenticated(q.error))) {
    return <Navigate to={paths.login} replace />
  }
  if (payment.alreadyPaid && id !== null) {
    return <Navigate to={`${paths.bookingPayment(id)}?result=success`} replace />
  }

  const notFound = id === null || isBookingNotFound(booking.error)

  const both: QueryLike<{ booking: BookingListItem; userId: number }> = {
    data:
      booking.data && me.data ? { booking: booking.data, userId: me.data.id } : undefined,
    error: booking.error ?? me.error,
    isLoading: booking.isLoading || me.isLoading,
    isValidating: booking.isValidating || me.isValidating,
    mutate: () => Promise.all([booking.mutate(), me.mutate()]),
  }

  return (
    <div className="flex flex-col gap-6">
      <header className="flex items-center gap-4">
        <BackLink to={paths.home} />
      </header>

      {notFound ? (
        <BookingNotFound />
      ) : (
        <QueryState
          query={both}
          what="this booking"
          placeholder={
            <div className="flex flex-col gap-4">
              <Skeleton className="h-64" />
              <Skeleton className="h-60" />
            </div>
          }
        >
          {({ booking: b, userId }) => (
            <div className="flex flex-col gap-4">
              <LocationMap
                key={b.id}
                point={{ latitude: b.latitude, longitude: b.longitude }}
                label={b.address}
              />
              <BookingDetails
                booking={b}
                userId={userId}
                payment={{
                  start: () => {
                    checkoutFailed.dismiss()
                    payment.start()
                  },
                  paying: payment.paying,
                  error:
                    payment.error ??
                    (checkoutFailed.shown
                      ? "Your walk is held, but the payment page didn't open. Try again."
                      : undefined),
                }}
                requestReviews={
                  sideOf(b, userId) === 'walker' && b.status === 'pending' ? (
                    <RequesterReviews owner={b.owner} dog={b.dog} />
                  ) : undefined
                }
              />
              {/* Only a paid booking has a chat: the walker never sees an unpaid one. */}
              {b.paid_at !== null && (
                <ButtonLink variant="secondary" to={paths.chatThread(b.id)}>
                  <MessageCircle className="size-5" aria-hidden="true" />
                  Chat with {sideOf(b, userId) === 'pet-owner' ? b.walker.name : b.owner.name}
                </ButtonLink>
              )}
            </div>
          )}
        </QueryState>
      )}
    </div>
  )
}

// True when checkout sent the owner here because the payment page didn't
// open, until they try paying again. The router state is cleared right away,
// so a reload doesn't bring the notice back.
function useCheckoutFailedNotice() {
  const location = useLocation()
  const navigate = useNavigate()
  const [shown, setShown] = useState(() => isCheckoutFailedState(location.state))

  useEffect(() => {
    if (isCheckoutFailedState(location.state)) {
      void navigate(location.pathname, { replace: true, state: null })
    }
  }, [location, navigate])

  return { shown, dismiss: () => setShown(false) }
}
