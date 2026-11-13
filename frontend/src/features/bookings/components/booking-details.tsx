import type { ReactNode } from 'react'
import { ButtonLink } from '@/components/ui/button'
import { UserAvatar } from '@/components/user-avatar'
import { paths } from '@/config/paths'
import type { BookingListItem, BookingSide } from '@/types/api'
import { useNow } from '@/hooks/use-now'
import { assetUrl, formatDate, formatRupiah, formatSlot, formatTime } from '@/utils/format'
import { canCancel } from '../cancel'
import { walkedMinutes } from '../end-walk'
import { isLate, needsReview, sideOf } from '../status'
import { CancelBooking } from './cancel-booking'
import { EndWalk } from './end-walk'
import { PaymentDue } from './payment-due'
import { RespondToRequest } from './respond-to-request'
import { StartWalk } from './start-walk'
import { StatusBadge } from './status-badge'
import { WalkProgress } from './walk-progress'

// Continue payment, wired by the route (see useContinuePayment).
export type PaymentAction = {
  start: () => void
  paying: boolean
  error: string | undefined
}

// Everything about one booking, worded from the caller's side of it. Owns the
// page's h1 (the booking code). The route shows the pickup map above it.
// While it's unpaid, the owner also gets a countdown and Continue payment;
// once confirmed, the owner sees the start code and the walker gets Start walk;
// in progress, both sides see its progress and the walker gets End walk. A confirmed walk the walker
// hasn't started in time is flagged late (is_late) for both sides. A finished walk shows both sides its
// summary: the walker's end photo, how long it ran, any early end, and a late walk's refund, plus a
// Leave a review card until the caller's side has reviewed it. Until
// the walk starts, either side can cancel it from a card at the bottom.
// A paid request (pending) gives its walker Accept / Decline and, right
// under it, requestReviews: the owner's and dog's reviews, which the route
// supplies (they come from the reviews feature).
export function BookingDetails({
  booking,
  userId,
  payment,
  requestReviews,
}: {
  booking: BookingListItem
  userId: number
  payment: PaymentAction
  requestReviews?: ReactNode
}) {
  const { dog, owner, walker } = booking
  const now = useNow(30_000)
  const side = sideOf(booking, userId)
  const isOwner = side === 'pet-owner'
  const other = isOwner ? walker : owner

  const title = isOwner ? `${dog.name} with ${walker.name}` : `Walking ${dog.name} for ${owner.name}`
  // Only useful until the walker enters it at pickup.
  const showStartCode =
    isOwner && booking.start_code !== null && (booking.status === 'pending' || booking.status === 'confirmed')
  const showPayment = isOwner && booking.status === 'awaiting_payment'
  const showRespond = !isOwner && booking.status === 'pending'
  const showStartWalk = !isOwner && booking.status === 'confirmed'
  const showEndWalk = !isOwner && booking.status === 'in_progress'
  // The walker's side of this lives in StartWalk, next to the start form.
  const showLate = isOwner && booking.status === 'confirmed' && isLate(booking, now)
  // The walker reported the owner missing; StartWalk has the walker's side.
  const showOwnerMissing = isOwner && booking.status === 'confirmed' && booking.owner_deadline_at !== null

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

        {showLate && (
          <div className="flex flex-col gap-0.5 rounded-2xl bg-apricot-soft p-4" role="status">
            <p className="text-sm font-bold text-error">{walker.name} is late</p>
            <p className="text-helper text-text-muted">
              You can cancel for a full refund, or keep waiting.
            </p>
          </div>
        )}

        {showOwnerMissing && booking.owner_deadline_at && (
          <div className="flex flex-col gap-0.5 rounded-2xl bg-apricot-soft p-4" role="status">
            <p className="text-sm font-bold text-error">{walker.name} is at pickup</p>
            <p className="text-helper text-text-muted">
              Hand over the start code by {formatTime(booking.owner_deadline_at)}, or the walk is
              cancelled
              {booking.late_cancellation_refund !== null &&
                ` and you'll get ${formatRupiah(booking.late_cancellation_refund)} back`}
              .
            </p>
          </div>
        )}

        {showRespond && <RespondToRequest booking={booking} />}
        {showStartWalk && <StartWalk booking={booking} />}
        {booking.status === 'in_progress' && <WalkProgress booking={booking} />}
        {showEndWalk && <EndWalk booking={booking} />}

        {booking.cancelled_at && (
          <div className="flex flex-col gap-0.5 rounded-2xl bg-surface-muted p-4">
            <p className="text-sm font-bold text-text-label">
              {cancelledByLabel(booking, side)} · {formatSlot(booking.cancelled_at)}
            </p>
            {booking.cancellation_reason && (
              <p className="text-helper break-words text-text-muted">
                {booking.cancellation_reason}
              </p>
            )}
            {booking.refund_amount !== null && (
              <p className="text-helper text-text-muted">{refundLabel(booking, isOwner)}</p>
            )}
          </div>
        )}
      </section>

      {showRespond && requestReviews}

      {needsReview({ ...booking, side }) && <ReviewDue booking={booking} isOwner={isOwner} />}
      {booking.status === 'completed' && <WalkSummary booking={booking} isOwner={isOwner} />}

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

      {canCancel(booking, side) && <CancelBooking booking={booking} side={side} />}
    </div>
  )
}

// A finished walk the caller hasn't reviewed: who they're rating and the way
// to the review page. Required before their next booking (owner) or accept
// (walker).
function ReviewDue({ booking, isOwner }: { booking: BookingListItem; isOwner: boolean }) {
  const who = isOwner ? booking.walker.name : `${booking.owner.name} and ${booking.dog.name}`

  return (
    <section className="flex flex-col gap-3 rounded-3xl bg-apricot-soft p-5">
      <div className="flex flex-col gap-1">
        <h2 className="font-display text-lg font-extrabold">Leave a review</h2>
        <p className="text-helper text-text-muted">
          How did it go with {who}? You can&apos;t {isOwner ? 'book' : 'accept'} another walk until
          you&apos;ve reviewed this one.
        </p>
      </div>
      <ButtonLink to={paths.bookingReview(booking.id)}>Review this walk</ButtonLink>
    </section>
  )
}

// How a finished walk went: the photo the walker took at the end, how long it
// ran against the plan, and, if it ended early, the walker's reason. A walk
// the walker never ended was ended automatically: it has no photo, and its
// length only says when the system stepped in, so neither is shown.
function WalkSummary({ booking, isOwner }: { booking: BookingListItem; isOwner: boolean }) {
  const photo = assetUrl(booking.end_photo_url)
  const autoEnded = booking.ended_by === 'system'
  // Completed walks always have ended_at, which walkedMinutes measures to.
  const minutes = booking.ended_at ? walkedMinutes(booking, Date.parse(booking.ended_at)) : 0
  const reviewedAt = isOwner ? booking.owner_reviewed_at : booking.walker_reviewed_at

  return (
    <Card title="Walk summary">
      {photo && (
        <img
          src={photo}
          alt={`${booking.dog.name} at the end of the walk`}
          className="aspect-[4/3] w-full rounded-2xl object-cover"
        />
      )}
      {autoEnded ? (
        <div className="flex flex-col gap-0.5 rounded-2xl bg-surface-muted p-4">
          <p className="text-sm font-bold text-text-label">Ended automatically</p>
          <p className="text-helper text-text-muted">
            {isOwner
              ? `${booking.walker.name} didn't end the walk, so it was ended for them.`
              : "You didn't end the walk, so it was ended for you."}
          </p>
        </div>
      ) : (
        <dl className="flex flex-col divide-y divide-line">
          <Row label="Walked" value={`${minutes} of ${booking.duration_minutes} min`} />
        </dl>
      )}
      {booking.ended_early && (
        <div className="flex flex-col gap-0.5 rounded-2xl bg-surface-muted p-4">
          <p className="text-sm font-bold text-text-label">Ended early</p>
          <p className="text-helper break-words text-text-muted">
            {booking.early_end_reason ?? 'No reason given.'}
          </p>
        </div>
      )}
      {booking.refund_amount !== null && (
        <div className="flex flex-col gap-0.5 rounded-2xl bg-surface-muted p-4">
          <p className="text-sm font-bold text-text-label">Walk started late</p>
          <p className="text-helper text-text-muted">
            {isOwner
              ? `You were refunded ${formatRupiah(booking.refund_amount)} for the wait.`
              : `${formatRupiah(booking.refund_amount)} of your earning went back to ${booking.owner.name}.`}
          </p>
        </div>
      )}
      {reviewedAt && (
        <p className="text-helper text-text-muted">You reviewed this walk on {formatDate(reviewedAt)}.</p>
      )}
    </Card>
  )
}

// The owner's refund on a cancelled booking, worded for the viewer: "Refunded
// Rp 25.000 of Rp 50.000" to the owner, "Gita was refunded in full" to the walker.
function refundLabel(b: BookingListItem, isOwner: boolean) {
  const amount = b.refund_amount ?? 0
  const full = amount === b.total_price
  if (isOwner) {
    return full
      ? `Refunded in full · ${formatRupiah(amount)}`
      : `Refunded ${formatRupiah(amount)} of ${formatRupiah(b.total_price)}`
  }
  return full
    ? `${b.owner.name} was refunded in full`
    : `${b.owner.name} was refunded ${formatRupiah(amount)} of ${formatRupiah(b.total_price)}`
}

// "Cancelled by you", "Cancelled by Ana", or just "Cancelled" for bookings
// cancelled before it was recorded who did.
function cancelledByLabel(b: BookingListItem, side: BookingSide) {
  if (!b.cancelled_by) return 'Cancelled'
  if (b.cancelled_by === 'system')
    return b.owner_missing_at
      ? "Cancelled automatically: the owner didn't show up"
      : 'Cancelled automatically: the walk was never started'
  if (b.cancelled_by === side) return 'Cancelled by you'
  return `Cancelled by ${b.cancelled_by === 'walker' ? b.walker.name : b.owner.name}`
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
