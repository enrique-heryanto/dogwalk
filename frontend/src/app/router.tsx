import type { ComponentType } from 'react'
import { createBrowserRouter } from 'react-router'
import { paths } from '@/config/paths'
import { RouteError } from './routes/error'
import { SignedInShell } from './shell'

// Every route module default-exports its page; lazy() keeps each page in its
// own chunk.
const page = (load: () => Promise<{ default: ComponentType }>) => () =>
  load().then((m) => ({ Component: m.default }))

export const router = createBrowserRouter([
  // Pathless root: only here so every page shares one error boundary.
  {
    ErrorBoundary: RouteError,
    children: [
      { path: paths.landing, lazy: page(() => import('./routes/landing')) },
      { path: paths.login, lazy: page(() => import('./routes/auth/login')) },
      { path: paths.register, lazy: page(() => import('./routes/auth/register')) },
      {
        Component: SignedInShell,
        children: [
          { path: paths.home, lazy: page(() => import('./routes/home')) },
          { path: paths.chat, lazy: page(() => import('./routes/chat')) },
          // Pattern for paths.chatThread(id).
          { path: '/chat/:id', lazy: page(() => import('./routes/chat/thread')) },
          { path: paths.history, lazy: page(() => import('./routes/history')) },
          { path: paths.earnings, lazy: page(() => import('./routes/earnings')) },
          { path: paths.profile, lazy: page(() => import('./routes/profile')) },
          { path: paths.dogs, lazy: page(() => import('./routes/dogs/list')) },
          { path: paths.dogNew, lazy: page(() => import('./routes/dogs/new')) },
          // Patterns for paths.dog(id) / paths.dogEdit(id). /dogs/new above wins over
          // :id: React Router ranks static segments first.
          { path: '/dogs/:id', lazy: page(() => import('./routes/dogs/detail')) },
          { path: '/dogs/:id/edit', lazy: page(() => import('./routes/dogs/edit')) },
          { path: '/bookings/:id', lazy: page(() => import('./routes/bookings/detail')) },
          {
            path: '/bookings/:id/payment',
            lazy: page(() => import('./routes/bookings/payment-return')),
          },
          { path: '/bookings/:id/review', lazy: page(() => import('./routes/bookings/review')) },
          { path: paths.bookSchedule, lazy: page(() => import('./routes/book/schedule')) },
          { path: '/book/walkers', lazy: page(() => import('./routes/book/walkers')) },
          { path: '/book/walkers/:id', lazy: page(() => import('./routes/book/walker')) },
          { path: '/book/checkout', lazy: page(() => import('./routes/book/checkout')) },
          { path: paths.walkerSetup, lazy: page(() => import('./routes/walker/setup')) },
          { path: paths.walkerRequests, lazy: page(() => import('./routes/walker/requests')) },
        ],
      },
      { path: '*', lazy: page(() => import('./routes/not-found')) },
    ],
  },
])
