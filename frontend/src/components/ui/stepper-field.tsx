import { Minus, Plus } from 'lucide-react'
import { useId, type Ref } from 'react'
import { Field } from './field'
import { describedBy } from './field-styles'

type StepperFieldProps = {
  label: string
  name: string
  // undefined while the box is cleared.
  value: number | undefined
  onChange: (value: number | undefined) => void
  onBlur: () => void
  inputRef?: Ref<HTMLInputElement>
  step: number
  min: number
  // No upper bound when omitted.
  max?: number
  unit: string
  hint?: string
  error?: string
}

const roundButton =
  'flex size-icon-button shrink-0 items-center justify-center rounded-full bg-surface-muted text-on-cream-button disabled:opacity-40'

// A number with − / + buttons that move it by `step`, kept within min…max.
// The number can also be typed in directly (the form's schema checks it).
export function StepperField({
  label,
  name,
  value,
  onChange,
  onBlur,
  inputRef,
  step,
  min,
  max,
  unit,
  hint,
  error,
}: StepperFieldProps) {
  const id = useId()

  return (
    <Field id={id} label={label} hint={hint} error={error}>
      <div className="flex items-center gap-3">
        <button
          type="button"
          aria-label={`${step} ${unit} less`}
          disabled={value !== undefined && value <= min}
          onClick={() => onChange(Math.max(min, (value ?? min) - step))}
          className={roundButton}
        >
          <Minus className="size-5" aria-hidden="true" />
        </button>
        <div
          className={`flex h-input min-w-0 flex-1 items-center justify-center gap-1.5 rounded-input border-[1.5px] bg-surface px-4 focus-within:shadow-focus motion-safe:transition-[border-color,box-shadow] ${error ? 'border-error' : 'border-border focus-within:border-primary'}`}
        >
          <input
            id={id}
            name={name}
            ref={inputRef}
            type="number"
            inputMode="numeric"
            min={min}
            max={max}
            step={step}
            value={value ?? ''}
            onChange={(e) => onChange(e.target.value === '' ? undefined : e.target.valueAsNumber)}
            onBlur={onBlur}
            aria-invalid={!!error || undefined}
            aria-describedby={describedBy(id, hint, error)}
            // As wide as its digits (tabular-nums: every digit is 1ch), so the
            // number and unit centre together in the box.
            style={{ width: `${Math.max(String(value ?? '').length, 1)}ch` }}
            className="min-w-0 [appearance:textfield] bg-transparent text-center text-base font-bold text-text tabular-nums focus:outline-none [&::-webkit-inner-spin-button]:appearance-none [&::-webkit-outer-spin-button]:appearance-none"
          />
          <span className="text-base text-text-muted">{unit}</span>
        </div>
        <button
          type="button"
          aria-label={`${step} ${unit} more`}
          disabled={max !== undefined && value !== undefined && value >= max}
          onClick={() => onChange(Math.min(max ?? Infinity, (value ?? 0) + step))}
          className={roundButton}
        >
          <Plus className="size-5" aria-hidden="true" />
        </button>
      </div>
    </Field>
  )
}
