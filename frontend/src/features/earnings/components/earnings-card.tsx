import { Wallet } from 'lucide-react'
import { Link } from 'react-router'
import { paths } from '@/config/paths'
import type { Earnings } from '@/types/api'
import { formatRupiah } from '@/utils/format'

// Dashboard tile for walkers: everything earned so far, after the platform
// fee, linking to the full ledger.
export function EarningsCard({ earnings }: { earnings: Earnings }) {
  const count = earnings.earnings.length

  return (
    <Link
      to={paths.earnings}
      className="flex items-center gap-4 rounded-3xl bg-surface p-4 shadow-card motion-safe:transition-shadow hover:shadow-card-hover"
    >
      <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-apricot-soft text-primary">
        <Wallet className="size-5" aria-hidden="true" />
      </span>
      <div className="flex min-w-0 flex-1 flex-col">
        <p className="text-helper text-text-muted">Earnings</p>
        <p className="font-display text-xl font-extrabold tabular-nums">
          {formatRupiah(earnings.total_amount)}
        </p>
      </div>
      <p className="text-right text-helper text-text-muted">
        {count === 0 ? 'No walks yet' : `${count} ${count === 1 ? 'walk' : 'walks'}`}
      </p>
    </Link>
  )
}
