import { MapPin } from 'lucide-react'

// Shown until the user has saved a location. Owners can book without one
// (each booking has its own pickup point), but a walker's service area is
// centred on it, so a walker profile can't be created until it's set.
export function LocationMissingAlert({ targetId }: { targetId: string }) {
  return (
    <div
      role="status"
      className="flex gap-3 rounded-3xl bg-apricot-soft p-4 text-sm text-text-label"
    >
      <span className="flex size-9 shrink-0 items-center justify-center rounded-full bg-surface text-primary">
        <MapPin className="size-5" aria-hidden="true" />
      </span>
      <div className="flex flex-col gap-1">
        <p className="font-bold text-text">You haven't set your address and location</p>
        <p>You'll need them to become a walker, since your service area is centred on them.</p>
        <a
          href={`#${targetId}`}
          className="self-start font-bold text-link underline hover:text-link-hover"
        >
          Add them now
        </a>
      </div>
    </div>
  )
}
