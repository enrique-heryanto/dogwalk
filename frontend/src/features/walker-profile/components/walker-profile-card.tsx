import { Footprints } from 'lucide-react'
import { Link } from 'react-router'
import { paths } from '@/config/paths'
import type { WalkerProfile } from '@/types/api'

// Dashboard tile: a summary of the caller's walker profile, or the pitch to
// create one when they don't have it yet.
export function WalkerProfileCard({ profile }: { profile: WalkerProfile | null }) {
  return (
    <Link
      to={paths.walkerSetup}
      className="flex h-full flex-col justify-between gap-4 rounded-3xl border border-border bg-surface p-4 motion-safe:transition-colors hover:bg-surface-prefix"
    >
      <span className="flex size-10 items-center justify-center rounded-full bg-apricot-soft text-primary">
        <Footprints className="size-5" aria-hidden="true" />
      </span>
      {profile ? (
        <div>
          <p className="font-bold">Walker profile</p>
          <p className="flex items-center gap-1.5 text-helper text-text-muted">
            <span
              aria-hidden="true"
              className={`size-2 rounded-full ${profile.accepting_bookings ? 'bg-primary' : 'bg-text-placeholder'}`}
            />
            {profile.accepting_bookings ? 'Accepting' : 'Paused'} · {profile.service_radius_km} km
          </p>
        </div>
      ) : (
        <div>
          <p className="font-bold">Become a walker</p>
          <p className="text-helper text-text-muted">Earn walking dogs nearby</p>
        </div>
      )}
    </Link>
  )
}
