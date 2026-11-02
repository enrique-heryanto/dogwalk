import { BrandMark } from '@/components/brand-mark'
import { ButtonLink } from '@/components/ui/button'
import { Highlight } from '@/components/ui/highlight'
import { paths } from '@/config/paths'

// Phones get the design as-is: a full-width column pinned to the bottom of the
// photo. From md up the copy anchors bottom-left of the full-bleed photo, the
// headline grows, and the two buttons sit side by side.
export default function LandingRoute() {
  return (
    <div className="relative min-h-dvh overflow-hidden bg-mahogany text-text-on-dark">
      {/* Hero photo goes here once the asset exists (red toy poodle on a walk,
          1170×2532): <img className="absolute inset-0 size-full object-cover" alt="" />.
          Until then the mahogany background stands in. The source is portrait, so
          wide screens will want a landscape crop (or object-position tuning). */}
      <div
        aria-hidden="true"
        className="absolute inset-x-0 top-0 h-[150px] bg-linear-to-b from-scrim/55 to-scrim/0"
      />
      <div
        aria-hidden="true"
        className="absolute inset-x-0 bottom-0 h-[440px] bg-linear-to-b from-scrim-mid/0 via-scrim-mid/70 via-40% to-scrim/94 md:h-[65%]"
      />
      {/* On wide screens the copy sits on the left, so darken that side too. */}
      <div
        aria-hidden="true"
        className="absolute inset-y-0 left-0 hidden w-2/3 bg-linear-to-r from-scrim/60 to-scrim/0 md:block"
      />

      <div className="relative mx-auto flex min-h-dvh max-w-app flex-col justify-between px-page-x pt-[calc(--spacing(14)+env(safe-area-inset-top))] pb-[calc(--spacing(10)+env(safe-area-inset-bottom))] md:max-w-7xl md:px-12 md:pt-[calc(--spacing(10)+env(safe-area-inset-top))] md:pb-[calc(--spacing(16)+env(safe-area-inset-bottom))] lg:px-16">
        <header>
          <BrandMark />
        </header>

        <main className="flex flex-col gap-7 md:max-w-xl md:gap-9 lg:max-w-2xl">
          <div className="flex flex-col gap-3.5 md:gap-5">
            <h1 className="font-display text-hero font-extrabold md:text-hero-md lg:text-hero-lg">
              Walks they’ll <Highlight tone="dark">wag</Highlight> about.
            </h1>
            <p className="text-text-on-dark-muted md:max-w-md md:text-lg">
              Book a walker your pup will love, or earn by walking dogs in your neighborhood.
            </p>
          </div>

          <div className="flex flex-col gap-3 md:flex-row md:gap-4">
            <ButtonLink to={paths.register} variant="primary-on-dark" className="md:px-10">
              Create account
            </ButtonLink>
            <ButtonLink to={paths.login} variant="secondary-on-dark" className="md:px-10">
              Log in
            </ButtonLink>
          </div>

          {/* Terms and Privacy pages don't exist yet. */}
          <p className="text-center text-xs leading-normal text-text-on-dark-subtle md:text-left md:text-sm">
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
