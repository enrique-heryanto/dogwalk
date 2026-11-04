import { useId, type ComponentProps } from 'react'
import { Field } from './field'
import { describedBy, textareaClassName } from './field-styles'

type TextAreaFieldProps = ComponentProps<'textarea'> & {
  label: string
  hint?: string
  error?: string
}

export function TextAreaField({ label, hint, error, id, rows = 3, ...props }: TextAreaFieldProps) {
  const generatedId = useId()
  const inputId = id ?? generatedId

  return (
    <Field id={inputId} label={label} hint={hint} error={error}>
      <textarea
        id={inputId}
        rows={rows}
        className={textareaClassName(!!error)}
        aria-invalid={!!error || undefined}
        aria-describedby={describedBy(inputId, hint, error)}
        {...props}
      />
    </Field>
  )
}
