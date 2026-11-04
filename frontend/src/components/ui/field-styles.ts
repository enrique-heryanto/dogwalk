// Shared by the text-like fields (TextField, PasswordField, PhoneField,
// TextAreaField, StepperField). Kept out of field.tsx so
// that file only exports components (react-refresh).

// 16px text keeps iOS Safari from zooming in on focus.
const controlClassName = (invalid: boolean) =>
  [
    'w-full min-w-0 rounded-input border-[1.5px] bg-surface px-4 text-base text-text',
    'placeholder:text-text-placeholder focus:shadow-focus focus:outline-none',
    'motion-safe:transition-[border-color,box-shadow]',
    invalid ? 'border-error' : 'border-border focus:border-primary',
  ].join(' ')

export const inputClassName = (invalid: boolean) => `h-input ${controlClassName(invalid)}`

export const textareaClassName = (invalid: boolean) =>
  `min-h-24 resize-y py-3 ${controlClassName(invalid)}`

// The error replaces the hint while there is one, so only one is described.
export function describedBy(id: string, hint?: string, error?: string) {
  if (error) return `${id}-error`
  if (hint) return `${id}-hint`
  return undefined
}
