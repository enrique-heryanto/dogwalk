import { PawPrint } from 'lucide-react'
import { useLocation, useNavigate } from 'react-router'
import { Button, ButtonLink } from '@/components/ui/button'
import { Highlight } from '@/components/ui/highlight'
import { paths } from '@/config/paths'

// Paw prints walking off to the right, fading as they go: left/right feet
// alternate up and down.
const trail = [
  { offset: '-translate-y-1.5', opacity: 'opacity-60' },
  { offset: 'translate-y-1.5', opacity: 'opacity-45' },
  { offset: '-translate-y-1.5', opacity: 'opacity-30' },
  { offset: 'translate-y-1.5', opacity: 'opacity-20' },
]

// Any unknown URL, signed in or not, so it sits on the cream bg outside the
// AppShell. The planned routes in config/paths.ts land here until they exist.
export default function NotFoundRoute() {
  const { pathname, key } = useLocation()
  const navigate = useNavigate()
  // React Router gives the first history entry the key "default": with nothing
  // to go back to inside the app, "Go back" would leave the site.
  const canGoBack = key !== 'default'

  return (
    <main className="mx-auto flex min-h-dvh max-w-app flex-col items-center justify-center px-page-x pt-[calc(--spacing(10)+env(safe-area-inset-top))] pb-[calc(--spacing(10)+env(safe-area-inset-bottom))] text-center">
      <p
        aria-hidden="true"
        className="flex items-center gap-[0.06em] font-display text-[112px] leading-none font-extrabold tracking-tight text-primary md:text-[144px]"
      >
        4
        <span className="flex size-[0.78em] -rotate-12 items-center justify-center rounded-full bg-apricot-soft">
          <PawPrint className="size-[0.48em]" strokeWidth={2.2} />
        </span>
        4
      </p>

      <div aria-hidden="true" className="mt-5 flex gap-3 text-apricot">
        {trail.map(({ offset, opacity }, i) => (
          <PawPrint key={i} className={`size-5 rotate-90 ${offset} ${opacity}`} strokeWidth={2.2} />
        ))}
      </div>

      <h1 className="mt-8 font-display text-title font-extrabold">
        This trail went <Highlight>cold</Highlight>.
      </h1>
      <p className="mt-5 text-text-muted">
        We sniffed around, but there’s nothing here. It may have moved, or the link is wrong.
      </p>
      {/* On its own line so a short path never wraps; a very long one still
          breaks rather than overflowing the column. */}
      <code className="mt-3 max-w-full rounded-lg bg-surface-muted px-2.5 py-1 font-mono text-helper break-all text-text-label">
        {pathname}
      </code>

      <div className="mt-9 flex w-full flex-col gap-3">
        <ButtonLink to={paths.home}>Back to home</ButtonLink>
        {canGoBack && (
          <Button variant="secondary" onClick={() => navigate(-1)}>
            Go back
          </Button>
        )}
      </div>
    </main>
  )
}
