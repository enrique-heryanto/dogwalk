import { SearchX } from 'lucide-react'
import { ButtonLink } from '@/components/ui/button'
import type { WalkerMatch } from '@/types/api'
import { WalkerRow } from './walker-row'

type WalkerListProps = {
  walkers: WalkerMatch[]
  // Each walker's profile, keeping the search in its URL.
  walkerHref: (walker: WalkerMatch) => string
  // Back to the schedule step, to change the dog, time or place.
  changeSearchHref: string
}

// Every matching walker, best match first (the API's order), or why there
// are none.
export function WalkerList({ walkers, walkerHref, changeSearchHref }: WalkerListProps) {
  if (walkers.length === 0) {
    return (
      <div className="flex flex-col items-center gap-3 rounded-3xl bg-surface p-6 text-center shadow-card">
        <span className="flex size-12 items-center justify-center rounded-full bg-apricot-soft text-primary">
          <SearchX className="size-6" aria-hidden="true" />
        </span>
        <div>
          <h2 className="font-display text-xl font-extrabold">No walkers free then</h2>
          <p className="text-helper text-text-muted">
            Try another time, or a pickup point closer to town.
          </p>
        </div>
        <ButtonLink to={changeSearchHref} className="mt-2 w-full">
          Change time or place
        </ButtonLink>
      </div>
    )
  }

  return (
    <ul className="flex flex-col gap-3">
      {walkers.map((walker) => (
        <li key={walker.id}>
          <WalkerRow walker={walker} to={walkerHref(walker)} />
        </li>
      ))}
    </ul>
  )
}
