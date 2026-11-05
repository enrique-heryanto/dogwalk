import { PawPrint } from 'lucide-react'
import { ButtonLink } from '@/components/ui/button'
import { paths } from '@/config/paths'

// Shown instead of the booking form while the caller has no dogs: a walk is
// always for one of their dogs. Adding one comes back to booking with it
// picked.
export function NoDogsCard() {
  return (
    <section className="flex flex-col items-center gap-4 rounded-3xl bg-surface p-6 text-center shadow-card">
      <span className="flex size-12 items-center justify-center rounded-full bg-apricot-soft text-primary">
        <PawPrint className="size-6" aria-hidden="true" />
      </span>
      <div className="flex flex-col gap-1">
        <h2 className="font-display text-lg font-extrabold">Add a dog first</h2>
        <p className="text-helper text-text-muted">
          Walkers need to know who they&apos;re walking. Add your dog, then pick a time.
        </p>
      </div>
      <ButtonLink to={paths.dogNewForBooking} className="self-stretch">
        Add a dog
      </ButtonLink>
    </section>
  )
}
