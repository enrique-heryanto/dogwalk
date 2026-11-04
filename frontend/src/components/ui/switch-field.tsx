import { useId, type ComponentProps } from 'react'

type SwitchFieldProps = Omit<ComponentProps<'input'>, 'type'> & {
  label: string
  description?: string
}

// A yes/no setting: a checkbox drawn as an on/off switch. Works with
// react-hook-form's register() like any checkbox.
export function SwitchField({ label, description, id, ...props }: SwitchFieldProps) {
  const generatedId = useId()
  const inputId = id ?? generatedId
  const descriptionId = `${inputId}-description`

  return (
    <label htmlFor={inputId} className="flex cursor-pointer items-center justify-between gap-4">
      <span className="flex flex-col gap-0.5">
        <span className="text-sm leading-tight font-bold text-text-label">{label}</span>
        {description && (
          <span id={descriptionId} className="text-helper leading-tight text-text-muted">
            {description}
          </span>
        )}
      </span>
      <input
        type="checkbox"
        role="switch"
        id={inputId}
        aria-describedby={description ? descriptionId : undefined}
        className="peer sr-only"
        {...props}
      />
      <span
        aria-hidden="true"
        className="relative h-7 w-12 shrink-0 rounded-pill bg-canvas-muted peer-checked:bg-primary peer-focus-visible:shadow-focus after:absolute after:top-1 after:left-1 after:size-5 after:rounded-full after:bg-surface after:shadow-card peer-checked:after:translate-x-5 motion-safe:transition-colors motion-safe:after:transition-transform"
      />
    </label>
  )
}
