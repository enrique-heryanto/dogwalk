import { AuthLayout } from '@/components/layouts/auth-layout'
import { BackLink } from '@/components/ui/back-link'
import { Highlight } from '@/components/ui/highlight'
import { paths } from '@/config/paths'
import { LoginForm } from '@/features/auth/components/login-form'

export default function LoginRoute() {
  return (
    <AuthLayout>
      {/* Photo header, phones and tablets only. Asset: happy poodle close-up,
          1170×990; until then the mahogany background stands in. */}
      <div className="h-[330px] shrink-0 bg-mahogany lg:hidden">
        <div className="mx-auto max-w-app px-page-x pt-[calc(--spacing(14)+env(safe-area-inset-top))]">
          <BackLink to={paths.landing} variant="floating" />
        </div>
      </div>

      {/* The sheet overlaps the photo by 40px. From lg up the photo moves to
          the side panel and the sheet becomes a plain, vertically centered column. */}
      <div className="-mt-10 flex flex-1 flex-col rounded-t-sheet bg-bg px-page-x pt-8 pb-[calc(--spacing(10)+env(safe-area-inset-bottom))] lg:mt-0 lg:justify-center lg:rounded-none lg:py-14">
        <div className="mx-auto flex w-full max-w-app flex-1 flex-col gap-6 md:flex-none">
          <div className="hidden lg:block">
            <BackLink to={paths.landing} />
          </div>
          <div className="flex flex-col gap-2">
            <h1 className="font-display text-title font-extrabold">
              Welcome <Highlight>back!</Highlight>
            </h1>
            <p className="text-text-muted">Log in to see your walks and pups.</p>
          </div>
          <LoginForm />
        </div>
      </div>
    </AuthLayout>
  )
}
