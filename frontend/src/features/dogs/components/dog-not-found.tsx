import { PawPrint } from 'lucide-react'
import { ButtonLink } from '@/components/ui/button'
import { paths } from '@/config/paths'

// For a dog id that isn't one of the caller's dogs: invalid, deleted, or
// someone else's (the API answers all of them with dog_not_found).
export function DogNotFound() {
  return (
    <div className="flex flex-col items-center gap-3 rounded-3xl bg-surface p-6 text-center shadow-card">
      <span className="flex size-12 items-center justify-center rounded-full bg-apricot-soft text-primary">
        <PawPrint className="size-6" aria-hidden="true" />
      </span>
      <div>
        <h1 className="font-display text-xl font-extrabold">We couldn&apos;t find this dog</h1>
        <p className="text-helper text-text-muted">It may have been removed, or the link is wrong.</p>
      </div>
      <ButtonLink to={paths.dogs} className="mt-2 w-full">
        Back to your dogs
      </ButtonLink>
    </div>
  )
}
