import { Check, X } from 'lucide-react'
import {
  ageGroups,
  dogSizes,
  energyLevels,
  leashBehaviors,
  temperaments,
  type TraitOption,
} from '@/constants/dog-traits'
import type { PublicWalkerProfile } from '@/types/api'

// The dogs a walker takes on, from their walker profile: what walker search
// scores them on, in the same wording as the dog form.
export function WalkerHandles({ walker }: { walker: PublicWalkerProfile }) {
  return (
    <section className="flex flex-col gap-4 rounded-3xl bg-surface p-5 shadow-card">
      <h2 className="font-display text-lg font-extrabold">Dogs they walk</h2>
      <dl className="flex flex-col gap-4">
        <Pills label="Sizes" options={dogSizes} values={walker.accepted_sizes} />
        <Pills label="Energy" options={energyLevels} values={walker.accepted_energy_levels} />
        <Pills label="On the leash" options={leashBehaviors} values={walker.handled_leash_behaviors} />
        <Pills label="Ages" options={ageGroups} values={walker.accepted_age_groups} />
        {walker.handled_temperaments.length > 0 && (
          <Pills label="Good with" options={temperaments} values={walker.handled_temperaments} />
        )}
      </dl>
      <ul className="flex flex-col gap-2 border-t border-line pt-4">
        <Flag yes={walker.handles_reactive_dogs} label="Reactive dogs" />
        <Flag yes={walker.handles_escape_artists} label="Escape artists" />
      </ul>
    </section>
  )
}

// The options a walker accepts, in the options' display order.
function Pills<T extends string>({
  label,
  options,
  values,
}: {
  label: string
  options: readonly TraitOption<T>[]
  values: T[]
}) {
  return (
    <div className="flex flex-col gap-1.5">
      <dt className="text-sm font-bold text-text-label">{label}</dt>
      <dd className="flex flex-wrap gap-1.5">
        {options
          .filter((o) => values.includes(o.value))
          .map((o) => (
            <span
              key={o.value}
              className="rounded-pill bg-apricot-soft px-3 py-1 text-helper font-bold text-link"
            >
              {o.label}
            </span>
          ))}
      </dd>
    </div>
  )
}

function Flag({ yes, label }: { yes: boolean; label: string }) {
  const Icon = yes ? Check : X
  return (
    <li className={`flex items-center gap-2 ${yes ? 'text-text' : 'text-text-muted'}`}>
      <Icon className={`size-4 ${yes ? 'text-primary' : ''}`} aria-hidden="true" />
      <span>
        <span className="sr-only">{yes ? 'Walks' : "Doesn't walk"} </span>
        {label}
      </span>
    </li>
  )
}
