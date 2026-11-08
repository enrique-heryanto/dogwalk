import { Button } from '@/components/ui/button'
import { FormAlert } from '@/components/ui/form-alert'
import { formatRupiah, formatTime } from '@/utils/format'
import { usePaymentCountdown } from '../hooks/use-payment-countdown'
import { PaymentTimer } from './payment-timer'

type PaymentDueProps = {
  walkerName: string
  deadline: string
  total: number
  onPay: () => void
  paying: boolean
  error: string | undefined
}

// An unpaid booking's hold, for its owner: time left to pay (ticking to
// payment_deadline_at) and Continue payment. Once the time is up the button
// goes; the server refuses new checkouts past the deadline anyway, and
// releases the slot a little later.
export function PaymentDue({ walkerName, deadline, total, onPay, paying, error }: PaymentDueProps) {
  const { left, expired, hurry } = usePaymentCountdown(deadline)

  if (expired) {
    return (
      <div className="flex flex-col gap-0.5 rounded-2xl bg-surface-muted p-4">
        <p className="text-sm font-bold text-text-label">Time to pay ran out</p>
        <p className="text-helper text-text-muted">{walkerName}'s slot is being released.</p>
      </div>
    )
  }

  return (
    <div className="flex flex-col gap-3 rounded-2xl bg-apricot-soft p-4">
      <div className="flex items-start justify-between gap-3">
        <div className="flex min-w-0 flex-col gap-0.5">
          <p className="text-sm font-bold text-text-label">Waiting for payment</p>
          <p className="text-helper text-text-muted">
            {walkerName} is held for you until {formatTime(deadline)}.
          </p>
        </div>
        <PaymentTimer left={left} hurry={hurry} />
      </div>
      {error && <FormAlert message={error} />}
      <Button type="button" size="sm" className="self-start" loading={paying} onClick={onPay}>
        Continue payment · {formatRupiah(total)}
      </Button>
    </div>
  )
}
