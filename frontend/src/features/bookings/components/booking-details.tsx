import type { ReactNode } from 'react'
import { UserAvatar } from '@/components/user-avatar'
import type { BookingListItem } from '@/types/api'
import { formatRupiah, formatSlot, formatTime } from '@/utils/format'
import { sideOf } from '../status'
import { PaymentDue } from './payment-due'
import { StartWalk } from './start-walk'
import { StatusBadge } from './status-badge'

// Continue payment, wired by the route (see useContinuePayment).
export type PaymentAction = {
  start: () => void
  paying: boolean
  error: string | undefined
}

// Everything about one booking, worded from the caller's side of it. Owns the
// page's h1 (the booking code). The route shows the pickup map above it.
// While it's unpaid, the owner also gets a countdown and Continue payment;
// once confirmed, the owner sees the start code and the walker gets Start walk.
export function BookingDetails({
  booking,
  userId,
  payment,
}: {
  booking: BookingListItem
  userId: number
  payment: PaymentAction
}) {
  const { dog, owner, walker } = booking
  const isOwner = sideOf(booking, userId) === 'pet-owner'
  const other = isOwner ? walker : owner

  const title = isOwner ? `${dog.name} with ${walker.name}` : `Walking ${dog.name} for ${owner.name}`
  // Only useful until the walker enters it at pickup.
  const showStartCode =
    isOwner && booking.start_code !== null && (booking.status === 'pending' || booking.status === 'confirmed')
  const showPayment = isOwner && booking.status === 'awaiting_payment'
  const showStartWalk = !isOwner && booking.status === 'confirmed'

  return (
    <div className="flex flex-col gap-4">
      <section className="flex flex-col gap-3 rounded-3xl bg-surface p-5 shadow-card">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h1 className="font-display text-2xl font-extrabold">#{booking.code}</h1>
          <StatusBadge status={booking.status} side={isOwner ? 'pet-owner' : 'walker'} />
        </div>
        <p className="font-bold">{title}</p>

        {showPayment && (
          <PaymentDue
            walkerName={walker.name}
            deadline={booking.payment_deadline_at}
            total={booking.total_price}
            onPay={payment.start}
            paying={payment.paying}
            error={payment.error}
          />
        )}

        {showStartCode && (
          <div className="flex items-center justify-between gap-4 rounded-2xl bg-apricot-soft p-4">
            <div className="flex min-w-0 flex-col gap-0.5">
              <p className="text-sm font-bold text-text-label">Start code</p>
              <p className="text-helper text-text-muted">Give it to {walker.name} at pickup.</p>
            </div>
            <p className="font-display text-3xl font-extrabold tracking-widest text-primary tabular-nums">
              {booking.start_code}
            </p>
          </div>
        )}

        {showStartWalk && <StartWalk booking={booking} />}

        {booking.cancelled_at && (
          <p className="text-helper text-text-muted">
            Cancelled {formatSlot(booking.cancelled_at)}
            {booking.cancellation_reason && `: ${booking.cancellation_reason}`}
          </p>
        )}
      </section>

      <Card title="When & where">
        <dl className="flex flex-col divide-y divide-line">
          <Row label="Scheduled" value={formatSlot(booking.scheduled_at)} />
          <Row label="Length" value={`${booking.duration_minutes} min`} />
          {booking.started_at && <Row label="Started" value={formatTime(booking.started_at)} />}
          {booking.ended_at && <Row label="Ended" value={formatTime(booking.ended_at)} />}
        </dl>
        <div className="flex flex-col gap-1">
          <p className="text-sm font-bold text-text-label">Pickup address</p>
          <p className="break-words">{booking.address}</p>
        </div>
      </Card>

      <Card title="Who">
        <ul className="flex flex-col gap-3">
          <Person name={dog.name} avatarUrl={dog.avatar_url} note={dog.breed} />
          <Person name={other.name} avatarUrl={other.avatar_url} note={isOwner ? 'Walker' : 'Owner'} />
        </ul>
      </Card>

      <Card title="Payment">
        <dl className="flex flex-col divide-y divide-line">
          <Row label="Total" value={formatRupiah(booking.total_price)} />
          {booking.paid_at && <Row label="Paid" value={formatSlot(booking.paid_at)} />}
        </dl>
      </Card>

      {booking.instructions && (
        <Card title="Instructions">
          <p className="break-words whitespace-pre-line">{booking.instructions}</p>
        </Card>
      )}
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

function Row({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex items-baseline justify-between gap-4 py-2.5 first:pt-0 last:pb-0">
      <dt className="text-text-muted">{label}</dt>
      <dd className="text-right font-bold">{value}</dd>
    </div>
  )
}

function Person({ name, avatarUrl, note }: { name: string; avatarUrl: string | null; note: string }) {
  return (
    <li className="flex items-center gap-3">
      <UserAvatar name={name} avatarUrl={avatarUrl} />
      <div className="flex min-w-0 flex-col">
        <p className="truncate font-bold">{name}</p>
        <p className="text-helper text-text-muted">{note}</p>
      </div>
    </li>
  )
}
