import type { ReactNode } from 'react'
import { UserAvatar } from '@/components/user-avatar'
import { formatRupiah, formatSlot } from '@/utils/format'

type Party = { name: string; avatar_url: string | null }

type CheckoutSummaryProps = {
  scheduledAt: string
  // The dog's usual walk length, which the booking takes on.
  durationMinutes: number
  address: string
  walker: Party
  dog: Party
  price: number
}

// What the owner is about to pay for: when, where, who walks which dog, and
// the total. Read-only; each choice is changed on its own wizard step.
export function CheckoutSummary({
  scheduledAt,
  durationMinutes,
  address,
  walker,
  dog,
  price,
}: CheckoutSummaryProps) {
  return (
    <section className="flex flex-col gap-4 rounded-3xl bg-surface p-5 shadow-card">
      <h2 className="font-display text-lg font-extrabold">Your walk</h2>

      <ul className="flex flex-col gap-3">
        <Person party={dog} note={`${durationMinutes} min walk`} />
        <Person party={walker} note="Walker" />
      </ul>

      <dl className="flex flex-col divide-y divide-line border-t border-line pt-3">
        <Row label="When" value={formatSlot(scheduledAt)} />
        <Row label="Pickup" value={<span className="break-words">{address}</span>} />
        <Row label="Total" value={<span className="text-lg">{formatRupiah(price)}</span>} />
      </dl>
    </section>
  )
}

function Person({ party, note }: { party: Party; note: string }) {
  return (
    <li className="flex items-center gap-3">
      <UserAvatar name={party.name} avatarUrl={party.avatar_url} />
      <div className="flex min-w-0 flex-col">
        <p className="truncate font-bold">{party.name}</p>
        <p className="text-helper text-text-muted">{note}</p>
      </div>
    </li>
  )
}

function Row({ label, value }: { label: string; value: ReactNode }) {
  return (
    <div className="flex items-baseline justify-between gap-4 py-2.5 last:pb-0">
      <dt className="shrink-0 text-text-muted">{label}</dt>
      <dd className="min-w-0 text-right font-bold">{value}</dd>
    </div>
  )
}
