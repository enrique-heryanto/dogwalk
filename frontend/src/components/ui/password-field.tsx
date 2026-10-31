import { Eye, EyeOff } from 'lucide-react'
import { useId, useState, type ComponentProps } from 'react'
import { Field } from './field'
import { describedBy, inputClassName } from './field-styles'

type PasswordFieldProps = Omit<ComponentProps<'input'>, 'type'> & {
  label: string
  hint?: string
  error?: string
}

export function PasswordField({ label, hint, error, id, ...props }: PasswordFieldProps) {
  const generatedId = useId()
  const inputId = id ?? generatedId
  const [visible, setVisible] = useState(false)
  const Icon = visible ? EyeOff : Eye

  return (
    <Field id={inputId} label={label} hint={hint} error={error}>
      <div className="relative">
        <input
          id={inputId}
          type={visible ? 'text' : 'password'}
          className={`${inputClassName(!!error)} pr-13`}
          aria-invalid={!!error || undefined}
          aria-describedby={describedBy(inputId, hint, error)}
          {...props}
        />
        <button
          type="button"
          onClick={() => setVisible((v) => !v)}
          aria-label={visible ? 'Hide password' : 'Show password'}
          className="absolute top-1 right-1 flex size-icon-button items-center justify-center rounded-lg text-text-muted"
        >
          <Icon size={20} aria-hidden="true" />
        </button>
      </div>
    </Field>
  )
}
