// Route paths, so links never hand-build URLs. Add an entry when its route
// lands in app/router.tsx.
export const paths = {
  landing: '/',
  home: '/home',
  login: '/login',
  register: '/register',
  profile: '/profile',
  dogs: '/dogs',
  dogNew: '/dogs/new',
  // Add dog, opened from booking: saving returns to bookSchedule with the new
  // dog picked (routes/dogs/new.tsx).
  dogNewForBooking: '/dogs/new?then=book',
  dog: (id: number) => `/dogs/${id}`,
  dogEdit: (id: number) => `/dogs/${id}/edit`,
  walkerSetup: '/walker/setup',
  // The booking wizard. Its progress travels in the query string
  // (features/bookings/schedule.ts: toWizardSearch).
  bookSchedule: '/book/schedule',
  // Matchmaking results, the wizard's step after bookSchedule (same params).
  bookWalkers: (search: Record<string, string>) => `/book/walkers?${new URLSearchParams(search)}`,
  // A walker's profile and reviews, opened from the results (same params).
  bookWalker: (id: number, search: Record<string, string>) =>
    `/book/walkers/${id}?${new URLSearchParams(search)}`,
  // Booking summary, instructions and Pay: the wizard's last step, with the
  // picked walker added to its params.
  bookCheckout: (search: Record<string, string>) => `/book/checkout?${new URLSearchParams(search)}`,
  // Book again from a past walk: the schedule step with its dog, pickup and
  // walker filled in; with ?walker= it goes straight on to checkout.
  bookAgain: (b: {
    dog_id: number
    walker_id: number
    address: string
    latitude: number
    longitude: number
  }) =>
    `/book/schedule?${new URLSearchParams({
      dog: String(b.dog_id),
      address: b.address,
      lat: String(b.latitude),
      lng: String(b.longitude),
      walker: String(b.walker_id),
    })}`,
  booking: (id: number) => `/bookings/${id}`,
  // The backend redirects here after Stripe checkout
  // (<FRONTEND_URL>/bookings/:id/payment?result=success|cancel) — keep in sync.
  bookingPayment: (id: number) => `/bookings/${id}/payment`,
  // Post-walk review of a completed booking, from the caller's side of it.
  bookingReview: (id: number) => `/bookings/${id}/review`,
  // Every booking from both sides, ongoing and past (nav tab, Home's See all);
  // walks waiting on the caller's review are listed first.
  history: '/history',
  // The walker earnings ledger (Home's Earnings tile).
  earnings: '/earnings',
  // Paid requests waiting on the caller's accept/reject as a walker (Home's
  // Incoming requests card).
  walkerRequests: '/walker/requests',
  // The caller's open chats (nav tab).
  chat: '/chat',
  // One booking's chat thread, from the chat list and the booking's page.
  chatThread: (bookingId: number) => `/chat/${bookingId}`,
}
