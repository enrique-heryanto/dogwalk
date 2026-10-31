// Shared by TextField, PasswordField and PhoneField. Kept out of field.tsx so
// that file only exports components (react-refresh).

// 16px text keeps iOS Safari from zooming in on focus.
export const inputClassName = (invalid: boolean) =>
  [
    'h-input w-full min-w-0 rounded-input border-[1.5px] bg-surface px-4 text-base text-text',
    'placeholder:text-text-placeholder focus:shadow-focus focus:outline-none',
    'motion-safe:transition-[border-color,box-shadow]',
    invalid ? 'border-error' : 'border-border focus:border-primary',
  ].join(' ')

// The error replaces the hint while there is one, so only one is described.
export function describedBy(id: string, hint?: string, error?: string) {
  if (error) return `${id}-error`
  if (hint) return `${id}-hint`
  return undefined
}
