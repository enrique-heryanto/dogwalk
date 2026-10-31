import { AuthLayout } from '@/components/layouts/auth-layout'
import { BackLink } from '@/components/ui/back-link'
import { Highlight } from '@/components/ui/highlight'
import { paths } from '@/config/paths'
import { RegisterForm } from '@/features/auth/components/register-form'

export default function RegisterRoute() {
  return (
    <AuthLayout>
      <div className="mx-auto flex w-full max-w-app flex-1 flex-col gap-6 px-page-x pt-[calc(--spacing(14)+env(safe-area-inset-top))] pb-[calc(--spacing(10)+env(safe-area-inset-bottom))] lg:justify-center lg:py-14">
        <BackLink to={paths.landing} />
        <div className="flex flex-col gap-2">
          <h1 className="font-display text-title font-extrabold">
            Let’s get your pup <Highlight>walking</Highlight>
          </h1>
          <p className="text-text-muted">Create your account. It only takes a minute.</p>
        </div>
        <RegisterForm />
      </div>
    </AuthLayout>
  )
}
