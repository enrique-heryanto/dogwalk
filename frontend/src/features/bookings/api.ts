import useSWR, { useSWRConfig } from 'swr'
import useSWRInfinite from 'swr/infinite'
import useSWRMutation from 'swr/mutation'
import { ApiError, api } from '@/lib/api-client'
import type { Booking, BookingListItem, BookingPage, Checkout } from '@/types/api'

// The caller's active bookings, as owner or as walker: not finished yet
// (including unpaid), or finished but not yet reviewed by them. Unordered and
// unpaged; finished ones are usePastBookings. Which side each one is on comes
// from its owner_id/walker_id (see status.ts).
export function useBookings() {
  return useSWR<BookingListItem[]>('/bookings')
}

// Everything that isn't in useBookings, latest walk first, a page (20) at a
// time: setSize(size + 1) loads the next one. The cursor is opaque and
// URL-safe, so it goes into the query string as is.
export function usePastBookings() {
  return useSWRInfinite<BookingPage>((index, previous: BookingPage | null) => {
    if (index === 0) return '/bookings/past'
    if (previous?.next_cursor == null) return null
    return `/bookings/past?before=${previous.next_cursor}`
  })
}

const PAYMENT_POLL_MS = 2_000

// One booking the caller is on either side of, with its owner, walker and
// dog (the same shape as a list item). null id: nothing is fetched.
//
// poll: refetch every couple of seconds while it's still awaiting_payment,
// for the payment-return page. The provider's redirect isn't proof of
// payment; the booking only moves to pending once its webhook lands.
export function useBooking(id: number | null, { poll = false } = {}) {
  return useSWR<BookingListItem>(id === null ? null : `/bookings/${id}`, {
    refreshInterval: (booking) =>
      poll && booking?.status === 'awaiting_payment' ? PAYMENT_POLL_MS : 0,
  })
}

// A missing booking and one the caller isn't part of look the same: the API
// answers both with booking_not_found.
export const isBookingNotFound = (error: unknown) =>
  error instanceof ApiError && error.code === 'booking_not_found'

// POST /bookings: the owner's choices from the wizard. Price, walk length and
// deadlines are never sent; the server derives them.
export type CreateBookingBody = {
  walker_id: number
  dog_id: number
  scheduled_at: string
  address: string
  latitude: number
  longitude: number
  instructions: string | null
}

// Holds the walker's slot (awaiting_payment) and opens the payment checkout.
// The response's booking has no owner/walker/dog summaries, so it isn't
// seeded into /bookings/:id; the /bookings list revalidates instead.
export function useCreateBooking() {
  return useSWRMutation<Checkout, unknown, '/bookings', CreateBookingBody>(
    '/bookings',
    (path, { arg }) => api.post<Checkout>(path, arg),
    { populateCache: false },
  )
}

// POST /bookings/:id/pay: a fresh checkout for an unpaid booking, e.g. when
// create couldn't open one. Revalidates the /bookings list.
export function usePayBooking() {
  return useSWRMutation<Checkout, unknown, '/bookings', number>(
    '/bookings',
    (_, { arg: id }) => api.post<Checkout>(`/bookings/${id}/pay`),
    { populateCache: false },
  )
}

// The walker answering a paid request: accept (pending -> confirmed, the
// owner gets their start code) or reject (pending -> rejected, the owner is
// refunded). No body. Same cache handling as useStartBooking: merged into
// the cached /bookings/:id, if there is one (the requests list answers
// without it), then the /bookings list revalidates, so the request drops off
// the list and Home.
function useRespondToBooking(id: number | null, action: 'accept' | 'reject') {
  const { mutate } = useSWRConfig()
  return useSWRMutation<Booking, unknown, string | null, void, BookingListItem | undefined>(
    id === null ? null : `/bookings/${id}`,
    (path) => api.post<Booking>(`${path}/${action}`),
    {
      populateCache: (booking, current) => (current ? { ...current, ...booking } : current),
      revalidate: false,
      onSuccess: () => void mutate('/bookings'),
    },
  )
}

export const useAcceptBooking = (id: number | null) => useRespondToBooking(id, 'accept')
export const useRejectBooking = (id: number | null) => useRespondToBooking(id, 'reject')

// POST /bookings/:id/start: the code the owner handed the walker at pickup.
export type StartBookingBody = { start_code: string }

// The walker starting a confirmed walk (confirmed -> in_progress). The
// response is the bare booking, without its owner/walker/dog summaries, so
// it's merged into the cached /bookings/:id instead of replacing it. The
// /bookings list then revalidates, so Home and History show it as live.
export function useStartBooking(id: number | null) {
  const { mutate } = useSWRConfig()
  return useSWRMutation<Booking, unknown, string | null, StartBookingBody, BookingListItem | undefined>(
    id === null ? null : `/bookings/${id}`,
    (path, { arg }) => api.post<Booking>(`${path}/start`, arg),
    {
      populateCache: (booking, current) => (current ? { ...current, ...booking } : current),
      revalidate: false,
      onSuccess: () => void mutate('/bookings'),
    },
  )
}

// POST /bookings/:id/owner-missing: the walker's "I'm here, owner isn't".
// Same cache handling as useStartBooking.
export function useReportOwnerMissing(id: number | null) {
  const { mutate } = useSWRConfig()
  return useSWRMutation<Booking, unknown, string | null, void, BookingListItem | undefined>(
    id === null ? null : `/bookings/${id}`,
    (path) => api.post<Booking>(`${path}/owner-missing`),
    {
      populateCache: (booking, current) => (current ? { ...current, ...booking } : current),
      revalidate: false,
      onSuccess: () => void mutate('/bookings'),
    },
  )
}

// POST /bookings/:id/end: the photo the walker took at the end (already
// shrunk), and why they're ending early, if they are and want to say.
export type EndBookingBody = { photo: File; earlyEndReason: string | null }

// The walker ending a walk (in_progress -> completed). Multipart, since it
// carries the photo. Merged into the cached /bookings/:id like
// useStartBooking, then the /bookings list revalidates.
export function useEndBooking(id: number | null) {
  const { mutate } = useSWRConfig()
  return useSWRMutation<Booking, unknown, string | null, EndBookingBody, BookingListItem | undefined>(
    id === null ? null : `/bookings/${id}`,
    (path, { arg }) => {
      const form = new FormData()
      form.append('photo', arg.photo)
      if (arg.earlyEndReason) form.append('early_end_reason', arg.earlyEndReason)
      return api.post<Booking>(`${path}/end`, form)
    },
    {
      populateCache: (booking, current) => (current ? { ...current, ...booking } : current),
      revalidate: false,
      // A completed walk adds to the walker's earnings.
      onSuccess: () => void Promise.all([mutate('/bookings'), mutate('/earnings')]),
    },
  )
}

// POST /bookings/:id/cancel: why, optional for the owner, required for the walker.
export type CancelBookingBody = { reason: string | null }

// Either side cancelling (the server decides which side the caller is and
// the refund). Merged into the cached /bookings/:id like useStartBooking,
// then the /bookings list revalidates.
export function useCancelBooking(id: number | null) {
  const { mutate } = useSWRConfig()
  return useSWRMutation<
    Booking,
    unknown,
    string | null,
    CancelBookingBody,
    BookingListItem | undefined
  >(
    id === null ? null : `/bookings/${id}`,
    (path, { arg }) => api.post<Booking>(`${path}/cancel`, arg),
    {
      populateCache: (booking, current) => (current ? { ...current, ...booking } : current),
      revalidate: false,
      // A late cancellation adds the kept share to the walker's earnings.
      onSuccess: () => void Promise.all([mutate('/bookings'), mutate('/earnings')]),
    },
  )
}
