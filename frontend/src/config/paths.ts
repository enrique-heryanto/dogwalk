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
  dog: (id: number) => `/dogs/${id}`,
  dogEdit: (id: number) => `/dogs/${id}/edit`,
  booking: (id: number) => `/bookings/${id}`,
  // The backend redirects here after Stripe checkout
  // (<FRONTEND_URL>/bookings/:id/payment?result=success|cancel) — keep in sync.
  bookingPayment: (id: number) => `/bookings/${id}/payment`,

  // Planned: linked from the dashboard but not in app/router.tsx yet, so they
  // show the not-found page until their route lands.
  chat: '/chat',
  history: '/history',
  bookSchedule: '/book/schedule',
  walkerSetup: '/walker/setup',
  walkerRequests: '/walker/requests',
}
