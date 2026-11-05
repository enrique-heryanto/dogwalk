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
  booking: (id: number) => `/bookings/${id}`,
  // The backend redirects here after Stripe checkout
  // (<FRONTEND_URL>/bookings/:id/payment?result=success|cancel) — keep in sync.
  bookingPayment: (id: number) => `/bookings/${id}/payment`,

  // Planned: already linked to (dashboard, booking wizard) but not in app/router.tsx yet, so they
  // show the not-found page until their route lands.
  chat: '/chat',
  history: '/history',
  // Matchmaking results, the wizard's step after bookSchedule.
  bookWalkers: (search: Record<string, string>) => `/book/walkers?${new URLSearchParams(search)}`,
  walkerRequests: '/walker/requests',
}
