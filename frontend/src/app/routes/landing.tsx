import { PawPrint } from 'lucide-react'
import { ButtonLink } from '@/components/ui/button'
import { Highlight } from '@/components/ui/highlight'
import { appName } from '@/config/app'
import { paths } from '@/config/paths'

export default function LandingRoute() {
  return (
    <div className="relative min-h-dvh overflow-hidden bg-mahogany text-text-on-dark">
      {/* Hero photo goes here once the asset exists (red toy poodle on a walk,
          1170×2532): <img className="absolute inset-0 size-full object-cover" alt="" />.
          Until then the mahogany background stands in. */}
      <div
        aria-hidden="true"
        className="absolute inset-x-0 top-0 h-[150px] bg-linear-to-b from-scrim/55 to-scrim/0"
      />
      <div
        aria-hidden="true"
        className="absolute inset-x-0 bottom-0 h-[440px] bg-linear-to-b from-scrim-mid/0 via-scrim-mid/70 via-40% to-scrim/94"
      />

      <div className="relative mx-auto flex min-h-dvh max-w-app flex-col justify-between px-page-x pt-[calc(--spacing(14)+env(safe-area-inset-top))] pb-[calc(--spacing(10)+env(safe-area-inset-bottom))]">
        <header className="flex items-center gap-2.5">
          <div className="flex size-10 items-center justify-center rounded-full bg-primary ring-3 ring-surface/90">
            <PawPrint size={22} strokeWidth={1.8} aria-hidden="true" />
          </div>
          <span className="font-display text-brand font-extrabold">{appName}</span>
        </header>

        <main className="flex flex-col gap-7">
          <div className="flex flex-col gap-3.5">
            <h1 className="font-display text-hero font-extrabold">
              Walks they’ll <Highlight tone="dark">wag</Highlight> about.
            </h1>
            <p className="text-text-on-dark-muted">
              Book a walker your pup will love, or earn by walking dogs in your neighborhood.
            </p>
          </div>

          <div className="flex flex-col gap-3">
            <ButtonLink to={paths.register} variant="primary-on-dark">
              Create account
            </ButtonLink>
            <ButtonLink to={paths.login} variant="secondary-on-dark">
              Log in
            </ButtonLink>
          </div>

          {/* Terms and Privacy pages don't exist yet. */}
          <p className="text-center text-xs leading-normal text-text-on-dark-subtle">
            By continuing you agree to our{' '}
            <a href="#" className="text-text-on-dark underline hover:text-link-on-dark-hover">
              Terms
            </a>{' '}
            and{' '}
            <a href="#" className="text-text-on-dark underline hover:text-link-on-dark-hover">
              Privacy Policy
            </a>
            .
          </p>
        </main>
      </div>
    </div>
  )
}
