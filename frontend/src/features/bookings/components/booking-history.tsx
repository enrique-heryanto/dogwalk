import type { ReactNode } from 'react'
import { ButtonLink } from '@/components/ui/button'
import { paths } from '@/config/paths'
import { formatMonth } from '@/utils/format'
import type { SidedBooking } from '../status'
import { BookingCard } from './booking-card'

// Every walk the caller is part of, from both sides: what's still going on
// (live, booked, waiting on the walker or on payment) and, under it, past
// walks by month, latest first (see bookingHistory).
//
// Phones and md: one column. lg: ongoing left, past right.
export function BookingHistory({
  ongoing,
  past,
}: {
  ongoing: SidedBooking[]
  past: SidedBooking[]
}) {
  if (ongoing.length === 0 && past.length === 0) {
    return (
      <div className="flex flex-col items-center gap-4 rounded-3xl border-2 border-dashed border-line p-8 text-center">
        <div>
          <p className="font-bold">No walks yet</p>
          <p className="text-helper text-text-muted">
            Walks you book, and ones you walk, will show up here.
          </p>
        </div>
        <ButtonLink to={paths.bookSchedule} className="px-6">
          Book a walk
        </ButtonLink>
      </div>
    )
  }

  return (
    <div className="flex flex-col gap-8 lg:grid lg:grid-cols-2 lg:items-start lg:gap-8">
      <Section id="ongoing" title="Ongoing" count={ongoing.length}>
        {ongoing.length === 0 ? (
          <Empty>Nothing on right now.</Empty>
        ) : (
          <CardList bookings={ongoing} />
        )}
      </Section>

      <Section id="past" title="Past" count={past.length}>
        {past.length === 0 ? (
          <Empty>Finished walks will show up here.</Empty>
        ) : (
          byMonth(past).map(([label, bookings]) => (
            <div key={label} className="flex flex-col gap-3">
              <h3 className="text-sm font-bold text-text-muted">{label}</h3>
              <CardList bookings={bookings} />
            </div>
          ))
        )}
      </Section>
    </div>
  )
}

// Consecutive bookings grouped by the month of their walk (input is already
// sorted, so each month is one run).
function byMonth(bookings: SidedBooking[]) {
  const groups: [string, SidedBooking[]][] = []
  for (const b of bookings) {
    const label = formatMonth(b.scheduled_at)
    const last = groups.at(-1)
    if (last?.[0] === label) last[1].push(b)
    else groups.push([label, [b]])
  }
  return groups
}

function Section({
  id,
  title,
  count,
  children,
}: {
  id: string
  title: string
  count: number
  children: ReactNode
}) {
  return (
    <section aria-labelledby={`${id}-heading`} className="flex flex-col gap-3">
      <h2 id={`${id}-heading`} className="flex items-baseline gap-2 font-display text-lg font-extrabold">
        {title}
        {count > 0 && <span className="text-helper font-bold text-text-muted">{count}</span>}
      </h2>
      {children}
    </section>
  )
}

function CardList({ bookings }: { bookings: SidedBooking[] }) {
  return (
    <ul className="flex flex-col gap-3">
      {bookings.map((b) => (
        <li key={b.id}>
          <BookingCard booking={b} />
        </li>
      ))}
    </ul>
  )
}

function Empty({ children }: { children: ReactNode }) {
  return (
    <p className="rounded-3xl border-2 border-dashed border-line p-6 text-center text-helper text-text-muted">
      {children}
    </p>
  )
}
