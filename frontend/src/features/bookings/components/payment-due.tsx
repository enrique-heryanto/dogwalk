import { Button } from '@/components/ui/button'
import { FormAlert } from '@/components/ui/form-alert'
import { formatCountdown, formatRupiah, formatTime } from '@/utils/format'
import { usePaymentCountdown } from '../hooks/use-payment-countdown'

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

  return (
    <div className="flex flex-col gap-4 rounded-2xl bg-apricot-soft p-4">
      <div className="flex items-center justify-between gap-4">
        <div className="flex min-w-0 flex-col gap-0.5">
          <p className="text-sm font-bold text-text-label">
            {expired ? 'Time to pay ran out' : 'Waiting for payment'}
          </p>
          <p className="text-helper text-text-muted">
            {expired
              ? `${walkerName}'s slot is being released.`
              : `${walkerName} is held for you until ${formatTime(deadline)}.`}
          </p>
        </div>
        {!expired && (
          <p
            role="timer"
            aria-label={`Time left to pay: ${formatCountdown(left)}`}
            className={`font-display text-3xl font-extrabold tabular-nums ${hurry ? 'text-error' : 'text-primary'}`}
          >
            {formatCountdown(left)}
          </p>
        )}
      </div>

      {!expired && (
        <>
          {error && <FormAlert message={error} />}
          <Button type="button" loading={paying} onClick={onPay}>
            Continue payment · {formatRupiah(total)}
          </Button>
        </>
      )}
    </div>
  )
}
