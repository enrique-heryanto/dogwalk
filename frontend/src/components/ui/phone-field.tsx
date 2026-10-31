import { useId, type ComponentProps } from 'react'
import { Field } from './field'
import { describedBy, inputClassName } from './field-styles'

type PhoneFieldProps = Omit<ComponentProps<'input'>, 'type'> & {
  label: string
  // Shown as a fixed box before the input; the input only holds the national
  // number, so the caller joins the two before sending.
  countryCode: string
  hint?: string
  error?: string
}

export function PhoneField({ label, countryCode, hint, error, id, ...props }: PhoneFieldProps) {
  const generatedId = useId()
  const inputId = id ?? generatedId
  const prefixId = `${inputId}-prefix`

  return (
    <Field id={inputId} label={label} hint={hint} error={error}>
      <div className="flex gap-2">
        <span
          id={prefixId}
          className="flex h-input items-center rounded-input border-[1.5px] border-border bg-surface-prefix px-3.5 font-bold text-text-label"
        >
          {countryCode}
        </span>
        <input
          id={inputId}
          type="tel"
          className={inputClassName(!!error)}
          aria-invalid={!!error || undefined}
          aria-describedby={[prefixId, describedBy(inputId, hint, error)].filter(Boolean).join(' ')}
          {...props}
        />
      </div>
    </Field>
  )
}
