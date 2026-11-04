import { MapPin } from 'lucide-react'
import { ButtonLink } from '@/components/ui/button'
import { paths } from '@/config/paths'

// Shown instead of the create form until the user has saved a location: a
// walker's service area is a circle around it, so the API refuses to create
// a walker profile without one.
export function LocationRequiredCard() {
  return (
    <section className="flex flex-col items-center gap-4 rounded-3xl bg-surface p-6 text-center shadow-card">
      <span className="flex size-12 items-center justify-center rounded-full bg-apricot-soft text-primary">
        <MapPin className="size-6" aria-hidden="true" />
      </span>
      <div className="flex flex-col gap-1">
        <h2 className="font-display text-lg font-extrabold">Set your location first</h2>
        <p className="text-helper text-text-muted">
          Your service area is a circle around the location on your profile.
        </p>
      </div>
      <ButtonLink to={paths.profile} className="self-stretch">
        Go to your profile
      </ButtonLink>
    </section>
  )
}
