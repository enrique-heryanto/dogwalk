import { Navigate } from 'react-router'
import { QueryState } from '@/components/query-state'
import { BackLink } from '@/components/ui/back-link'
import { Skeleton } from '@/components/ui/skeleton'
import { paths } from '@/config/paths'
import { useEarnings } from '@/features/earnings/api'
import { EarningList } from '@/features/earnings/components/earning-list'
import { isUnauthenticated } from '@/lib/api-client'
import { formatRupiah } from '@/utils/format'

// `/earnings`, from Home's Earnings tile: the caller's walker earnings ledger
// (GET /earnings) and its total. It's a record, not a balance to withdraw:
// payouts don't exist yet.
export default function EarningsRoute() {
  const earnings = useEarnings()

  if (isUnauthenticated(earnings.error)) return <Navigate to={paths.login} replace />

  return (
    <div className="flex flex-col gap-6">
      <header className="flex items-center gap-4">
        <BackLink to={paths.home} />
        <h1 className="font-display text-2xl font-extrabold md:text-3xl">Earnings</h1>
      </header>

      <QueryState
        query={earnings}
        what="your earnings"
        placeholder={
          <div className="flex flex-col gap-3">
            <Skeleton className="h-28" />
            <Skeleton className="h-[74px]" />
            <Skeleton className="h-[74px]" />
          </div>
        }
      >
        {(data) => (
          <div className="flex flex-col gap-6">
            <section className="flex flex-col gap-1 rounded-3xl bg-mahogany p-5 text-text-on-dark shadow-card">
              <p className="text-helper text-text-on-dark-muted">Total earned</p>
              <p className="font-display text-3xl font-extrabold tabular-nums">
                {formatRupiah(data.total_amount)}
              </p>
              <p className="text-helper text-text-on-dark-muted">
                After the {data.platform_fee_percent}% platform fee. Payouts are coming soon.
              </p>
            </section>
            <EarningList earnings={data.earnings} />
          </div>
        )}
      </QueryState>
    </div>
  )
}
