import type { ReactNode } from 'react'
import { UserAvatar } from '@/components/user-avatar'
import {
  dogSexes,
  dogSizes,
  energyLevels,
  leashBehaviors,
  temperaments,
  traitOption,
} from '@/constants/dog-traits'
import type { Dog } from '@/types/api'
import { formatAge, formatBirthDate } from '../format'
import {
  EnergyIcon,
  EscapeArtistIcon,
  ReactiveIcon,
  SizeIcon,
  leashIcons,
  temperamentIcons,
} from '@/constants/dog-trait-icons'

// Everything about one dog, read-only. Owns the page's h1 (the dog's name,
// in the hero card), so the route's header only has the Back / Edit buttons.
//
// Phones and md: one column. lg: hero + traits left, walks + notes right.
export function DogDetails({ dog }: { dog: Dog }) {
  const size = traitOption(dogSizes, dog.size)
  const leash = traitOption(leashBehaviors, dog.leash_behavior)
  const temperament = traitOption(temperaments, dog.temperament)
  const LeashIcon = leashIcons[dog.leash_behavior]
  const TemperamentIcon = temperamentIcons[dog.temperament]

  return (
    <div className="flex flex-col gap-4 lg:grid lg:grid-cols-2 lg:items-start lg:gap-6">
      <div className="flex flex-col gap-4">
        <section className="flex flex-col items-center gap-3 rounded-3xl bg-surface p-6 text-center shadow-card">
          <UserAvatar name={dog.name} avatarUrl={dog.avatar_url} size="lg" />
          <div className="flex min-w-0 flex-col gap-0.5">
            <h1 className="font-display text-3xl font-extrabold break-words">{dog.name}</h1>
            <p className="text-text-muted">{dog.breed}</p>
            <p className="text-helper text-text-muted">
              {traitOption(dogSexes, dog.sex).label} · {formatAge(dog.birth_date)}
            </p>
          </div>
        </section>

        <Card title="Traits">
          <dl className="grid grid-cols-2 gap-2">
            <TraitTile icon={<SizeIcon />} label="Size" value={size.label} note={size.description} />
            <TraitTile
              icon={<EnergyIcon />}
              label="Energy"
              value={traitOption(energyLevels, dog.energy_level).label}
            />
            <TraitTile icon={<LeashIcon />} label="On the leash" value={leash.label} />
            <TraitTile icon={<TemperamentIcon />} label="Temperament" value={temperament.label} />
          </dl>
          {dog.is_reactive || dog.is_escape_artist ? (
            <ul className="flex flex-wrap gap-2">
              {dog.is_reactive && <Flag icon={<ReactiveIcon />} label="Reactive" />}
              {dog.is_escape_artist && <Flag icon={<EscapeArtistIcon />} label="Escape artist" />}
            </ul>
          ) : (
            <p className="text-helper text-text-muted">Not reactive · Not an escape artist</p>
          )}
        </Card>
      </div>

      <div className="flex flex-col gap-4">
        <Card title="Walks">
          <dl className="flex flex-col divide-y divide-line">
            <Row label="Usual walk length" value={`${dog.avg_walk_time_minutes} min`} />
            <Row label="Born" value={formatBirthDate(dog.birth_date)} />
          </dl>
        </Card>

        <Card title="Care notes">
          <dl className="flex flex-col gap-4">
            <Note label="Treats & feeding" text={dog.feeding_permissions} />
            <Note label="Special needs" text={dog.special_needs} />
            <Note label="Vaccinations" text={dog.vaccination_info} />
            <Note label="Anything else" text={dog.other_notes} />
          </dl>
        </Card>
      </div>
    </div>
  )
}

function Card({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="flex flex-col gap-4 rounded-3xl bg-surface p-5 shadow-card">
      <h2 className="font-display text-lg font-extrabold">{title}</h2>
      {children}
    </section>
  )
}

function TraitTile({
  icon,
  label,
  value,
  note,
}: {
  icon: ReactNode
  label: string
  value: string
  note?: string
}) {
  return (
    <div className="flex flex-col gap-1 rounded-2xl bg-canvas p-3">
      <span aria-hidden="true" className="text-primary [&>svg]:size-5">
        {icon}
      </span>
      <dt className="text-xs text-text-muted">{label}</dt>
      <dd className="text-sm leading-tight font-bold">
        {value}
        {note && <span className="block text-xs font-normal text-text-muted">{note}</span>}
      </dd>
    </div>
  )
}

function Flag({ icon, label }: { icon: ReactNode; label: string }) {
  return (
    <li className="flex items-center gap-1.5 rounded-pill bg-apricot-soft px-3 py-1 text-helper font-bold text-primary [&>svg]:size-4">
      {icon}
      {label}
    </li>
  )
}

function Row({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex items-baseline justify-between gap-4 py-2.5 first:pt-0 last:pb-0">
      <dt className="text-text-muted">{label}</dt>
      <dd className="font-bold">{value}</dd>
    </div>
  )
}

function Note({ label, text }: { label: string; text: string }) {
  return (
    <div className="flex flex-col gap-1">
      <dt className="text-sm font-bold text-text-label">{label}</dt>
      <dd className={`whitespace-pre-line break-words ${text ? 'text-text' : 'text-text-placeholder'}`}>
        {text || 'Nothing added'}
      </dd>
    </div>
  )
}
