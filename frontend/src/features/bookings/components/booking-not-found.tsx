import { CalendarX } from 'lucide-react'
import { ButtonLink } from '@/components/ui/button'
import { paths } from '@/config/paths'

// For a booking id the caller can't see: invalid, missing, or one they aren't
// part of (the API answers all of them with booking_not_found).
export function BookingNotFound() {
  return (
    <div className="flex flex-col items-center gap-3 rounded-3xl bg-surface p-6 text-center shadow-card">
      <span className="flex size-12 items-center justify-center rounded-full bg-apricot-soft text-primary">
        <CalendarX className="size-6" aria-hidden="true" />
      </span>
      <div>
        <h1 className="font-display text-xl font-extrabold">We couldn&apos;t find this booking</h1>
        <p className="text-helper text-text-muted">The link may be wrong.</p>
      </div>
      <ButtonLink to={paths.home} className="mt-2 w-full">
        Back home
      </ButtonLink>
    </div>
  )
}
