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

// Signed-in pages on a neutral canvas. The nav is a bar attached to the
// bottom of the screen on phones (top corners rounded, shadow cast upward),
// and an icon rail floating at the left edge (labels as hover tooltips)
// from md up.
export function AppShell() {
  return (
    <div data-shell="app" className="min-h-dvh bg-canvas md:pl-28">
      <main className="mx-auto max-w-app px-page-x pt-[calc(--spacing(6)+env(safe-area-inset-top))] pb-[calc(--spacing(24)+env(safe-area-inset-bottom))] md:max-w-2xl md:px-8 md:pt-10 md:pb-12 lg:max-w-5xl">
        <Outlet />
      </main>

      <nav
        aria-label="Main"
        className="fixed inset-x-0 bottom-0 z-10 rounded-t-3xl bg-surface px-2 pt-2 pb-[calc(--spacing(2)+env(safe-area-inset-bottom))] shadow-tab-bar md:inset-x-auto md:top-1/2 md:bottom-auto md:left-[calc(--spacing(6)+env(safe-area-inset-left))] md:-translate-y-1/2 md:rounded-3xl md:p-2 md:shadow-nav"
      >
        <ul className="flex justify-around md:flex-col md:gap-2">
          {navItems.map(({ to, label, icon: Icon }) => (
            <li key={to} className="flex-1 md:flex-none">
              <NavLink
                to={to}
                end
                className={({ isActive }) =>
                  `group relative flex flex-col items-center gap-0.5 rounded-2xl py-1 text-xs font-bold outline-offset-2 md:py-0 ${isActive ? 'text-primary' : 'text-text-muted hover:text-text'}`
                }
              >
                {({ isActive }) => (
                  <>
                    <span
                      className={`flex h-9 w-14 items-center justify-center rounded-pill motion-safe:transition-colors md:size-12 md:rounded-2xl ${isActive ? 'bg-apricot-soft' : 'group-hover:bg-canvas'}`}
                    >
                      <Icon className="size-6" strokeWidth={1.8} aria-hidden="true" />
                    </span>
                    {/* Under the icon on phones; a tooltip beside the rail from
                        md up. opacity-0 still leaves it as the link's name. */}
                    <span className="md:pointer-events-none md:absolute md:top-1/2 md:left-full md:ml-4 md:-translate-y-1/2 md:rounded-lg md:bg-espresso md:px-2.5 md:py-1.5 md:whitespace-nowrap md:text-text-on-dark md:opacity-0 md:shadow-card md:motion-safe:transition-opacity md:group-hover:opacity-100 md:group-focus-visible:opacity-100">
                      {label}
                    </span>
                  </>
                )}
              </NavLink>
            </li>
          ))}
        </ul>
      </nav>
    </div>
  )
}
