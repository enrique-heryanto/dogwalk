import { History, House, MessageCircle } from 'lucide-react'
import { NavLink, Outlet } from 'react-router'
import { paths } from '@/config/paths'

// Chat and history are planned routes: they show the not-found page until
// they land in app/router.tsx.
const navItems = [
  { to: paths.home, label: 'Home', icon: House },
  { to: paths.chat, label: 'Chat', icon: MessageCircle },
  { to: paths.history, label: 'History', icon: History },
]

// Signed-in pages: content above a bottom nav, in the phone-width column
// (centered from md up, per the responsive rules).
export function AppShell() {
  return (
    <div className="mx-auto flex min-h-dvh max-w-app flex-col">
      <main className="flex-1 px-page-x pt-[calc(--spacing(6)+env(safe-area-inset-top))] pb-8">
        <Outlet />
      </main>
      <nav
        aria-label="Main"
        className="sticky bottom-0 border-t border-border bg-surface pb-[env(safe-area-inset-bottom)]"
      >
        <ul className="flex justify-around">
          {navItems.map(({ to, label, icon: Icon }) => (
            <li key={to}>
              <NavLink
                to={to}
                end
                className={({ isActive }) =>
                  `flex min-w-16 flex-col items-center gap-1 px-3 py-2.5 text-xs font-bold ${isActive ? 'text-primary' : 'text-text-muted hover:text-text'}`
                }
              >
                <Icon className="size-6" strokeWidth={1.8} aria-hidden="true" />
                {label}
              </NavLink>
            </li>
          ))}
        </ul>
      </nav>
    </div>
  )
}
