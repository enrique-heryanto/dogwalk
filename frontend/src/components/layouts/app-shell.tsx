import { NavLink, Outlet } from 'react-router'
import { paths } from '@/config/paths'

// Chat and history join the nav when their routes exist.
const navItems = [{ to: paths.home, label: 'Home' }]

// Mobile-first shell from the wireframe: page content above a fixed bottom nav.
export function AppShell() {
  return (
    <div className="mx-auto flex min-h-dvh max-w-app flex-col">
      <main className="flex-1 p-4">
        <Outlet />
      </main>
      <nav className="sticky bottom-0 flex justify-around border-t border-border bg-surface py-3">
        {navItems.map((item) => (
          <NavLink
            key={item.to}
            to={item.to}
            end
            className={({ isActive }) => (isActive ? 'font-semibold' : 'text-text-muted')}
          >
            {item.label}
          </NavLink>
        ))}
      </nav>
    </div>
  )
}
