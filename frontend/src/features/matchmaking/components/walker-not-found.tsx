import { UserX } from 'lucide-react'
import { ButtonLink } from '@/components/ui/button'

// For a walker id that isn't a bookable walker: unknown, or someone with no
// walker profile.
export function WalkerNotFound({ backHref }: { backHref: string }) {
  return (
    <div className="flex flex-col items-center gap-3 rounded-3xl bg-surface p-6 text-center shadow-card">
      <span className="flex size-12 items-center justify-center rounded-full bg-apricot-soft text-primary">
        <UserX className="size-6" aria-hidden="true" />
      </span>
      <div>
        <h1 className="font-display text-xl font-extrabold">We couldn&apos;t find this walker</h1>
        <p className="text-helper text-text-muted">The link may be wrong.</p>
      </div>
      <ButtonLink to={backHref} className="mt-2 w-full">
        Back to walkers
      </ButtonLink>
    </div>
  )
}
