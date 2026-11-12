import { Link } from 'react-router'
import { Button } from '@/components/ui/button'
import { paths } from '@/config/paths'
import type { Earning } from '@/types/api'
import { formatRupiah, formatSlot } from '@/utils/format'
import { earningKindLabel } from '../format'

// The loaded earnings, newest first, each linking to its booking, with "Show
// more" while there are pages left. Shows what the walk was worth and the fee
// taken, so the walker can check the sum.
export function EarningList({
  earnings,
  hasMore,
  loadingMore,
  onMore,
}: {
  earnings: Earning[]
  hasMore: boolean
  loadingMore: boolean
  onMore: () => void
}) {
  if (earnings.length === 0) {
    return (
      <div className="rounded-3xl border-2 border-dashed border-line p-6 text-center">
        <p className="font-bold">No earnings yet</p>
        <p className="text-helper text-text-muted">Walks you finish will show up here.</p>
      </div>
    )
  }

  return (
    <div className="flex flex-col gap-3">
      <ul className="flex flex-col gap-3">
        {earnings.map((e) => (
          <li key={e.id}>
            <Link
              to={paths.booking(e.booking_id)}
              className="flex items-start justify-between gap-4 rounded-3xl bg-surface p-4 shadow-card motion-safe:transition-shadow hover:shadow-card-hover"
            >
              <div className="flex min-w-0 flex-col gap-0.5">
                <p className="truncate font-bold">
                  {e.dog_name} · {e.owner_name}
                </p>
                <p className="text-helper text-text-muted">
                  {earningKindLabel[e.kind]} · {formatSlot(e.scheduled_at)}
                </p>
                <p className="text-helper text-text-muted tabular-nums">
                  {formatRupiah(e.gross_amount)} − {formatRupiah(e.fee_amount)} fee
                  {e.penalty_amount > 0 && <> − {formatRupiah(e.penalty_amount)} late penalty</>}
                </p>
              </div>
              <p className="shrink-0 font-bold tabular-nums">{formatRupiah(e.amount)}</p>
            </Link>
          </li>
        ))}
      </ul>
      {hasMore && (
        <Button type="button" variant="secondary" loading={loadingMore} onClick={onMore}>
          Show more earnings
        </Button>
      )}
    </div>
  )
}
