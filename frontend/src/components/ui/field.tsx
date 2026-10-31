import type { ReactNode } from 'react'

type FieldProps = {
  id: string
  label: string
  hint?: string
  error?: string
  children: ReactNode
}

// Label, control, then the hint or the error under it. The control must point
// aria-describedby at describedBy(id, hint, error) from field-styles.
export function Field({ id, label, hint, error, children }: FieldProps) {
  return (
    <div className="flex flex-col gap-1.5">
      <label htmlFor={id} className="text-sm leading-tight font-bold text-text-label">
        {label}
      </label>
      {children}
      {error ? (
        <p id={`${id}-error`} className="text-helper leading-tight text-error">
          {error}
        </p>
      ) : (
        hint && (
          <p id={`${id}-hint`} className="text-helper leading-tight text-text-muted">
            {hint}
          </p>
        )
      )}
    </div>
  )
}
