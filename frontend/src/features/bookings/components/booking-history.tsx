import type { ReactNode } from 'react'
import { Button, ButtonLink } from '@/components/ui/button'
import { paths } from '@/config/paths'
import { formatMonth } from '@/utils/format'
import type { SidedBooking } from '../status'
import { BookingCard } from './booking-card'

// Every walk the caller is part of, from both sides: finished walks still
// waiting on their review first (only while there are any), then what's still
// going on (live, booked, waiting on the walker or on payment) and past walks
// by month, latest first (see bookingHistory). Past is paged: "Show more"
// loads the next page while hasMore.
//
// Phones and md: one column. lg: to review across the top, then ongoing left,
// past right.
export function BookingHistory({
  toReview,
  ongoing,
  past,
  hasMore,
  loadingMore,
  onMore,
}: {
  toReview: SidedBooking[]
  ongoing: SidedBooking[]
  past: SidedBooking[]
  hasMore: boolean
  loadingMore: boolean
  onMore: () => void
}) {
  if (toReview.length === 0 && ongoing.length === 0 && past.length === 0) {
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
    <div className="flex flex-col gap-8">
      {toReview.length > 0 && (
        <Section
          id="to-review"
          title="To review"
          count={toReview.length}
          description="Reviews are required: you can't book or accept another walk until these are done."
        >
          <CardList bookings={toReview} grid label="Walks to review" />
        </Section>
      )}

      <div className="flex flex-col gap-8 lg:grid lg:grid-cols-2 lg:items-start lg:gap-8">
        <Section id="ongoing" title="Ongoing" count={ongoing.length}>
          {ongoing.length === 0 ? (
            <Empty>Nothing on right now.</Empty>
          ) : (
            <CardList bookings={ongoing} label="Ongoing walks" />
          )}
        </Section>

        {/* No count: only the loaded pages are known. */}
        <Section id="past" title="Past">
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
          {hasMore && (
            <Button type="button" variant="secondary" loading={loadingMore} onClick={onMore}>
              Show more walks
            </Button>
          )}
        </Section>
      </div>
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
  description,
  children,
}: {
  id: string
  title: string
  count?: number
  description?: string
  children: ReactNode
}) {
  return (
    <section aria-labelledby={`${id}-heading`} className="flex flex-col gap-3">
      <div className="flex flex-col gap-1">
        <h2 id={`${id}-heading`} className="flex items-baseline gap-2 font-display text-lg font-extrabold">
          {title}
          {!!count && <span className="text-helper font-bold text-text-muted">{count}</span>}
        </h2>
        {description && <p className="text-helper text-text-muted">{description}</p>}
      </div>
      {children}
    </section>
  )
}

// grid: two columns from lg, for a list spanning the page's full width.
// label: an unpaged (active) list, capped in height and scrolled inside.
// shortcut: renders every card, virtualize (e.g. TanStack Virtual) if active lists get long.
function CardList({
  bookings,
  grid = false,
  label,
}: {
  bookings: SidedBooking[]
  grid?: boolean
  label?: string
}) {
  const list = (
    <ul className={`flex flex-col gap-3 ${grid ? 'lg:grid lg:grid-cols-2 lg:items-start' : ''}`}>
      {bookings.map((b) => (
        <li key={b.id}>
          <BookingCard booking={b} />
        </li>
      ))}
    </ul>
  )
  if (!label) return list

  // Focusable so keyboard users can scroll it; -m-2 p-2 keeps card shadows
  // and focus outlines from being clipped.
  return (
    <div
      tabIndex={0}
      role="region"
      aria-label={label}
      className="-m-2 max-h-[32rem] overflow-y-auto overscroll-contain rounded-3xl p-2 focus-visible:shadow-focus focus-visible:outline-none"
    >
      {list}
    </div>
  )
}

function Empty({ children }: { children: ReactNode }) {
  return (
    <p className="rounded-3xl border-2 border-dashed border-line p-6 text-center text-helper text-text-muted">
      {children}
    </p>
  )
}
