import { LoaderCircle } from 'lucide-react'
import type { ComponentProps } from 'react'
import { Link, type LinkProps } from 'react-router'

// Disabled for a reason other than loading (e.g. a pristine form): dimmed and
// flat, so it doesn't look pressable. While loading (aria-busy) it keeps its
// full look. Variant classes sort after plain ones, so this beats a variant's
// shadow.
const base =
  'flex h-button items-center justify-center gap-2 rounded-pill text-button font-bold motion-safe:transition-colors disabled:cursor-not-allowed disabled:not-aria-busy:opacity-50 disabled:not-aria-busy:shadow-none'

const variants = {
  primary: 'bg-primary text-text-on-dark shadow-button active:bg-primary-pressed',
  // Over the dark hero, the drop-shadow is a translucent near-black instead.
  'primary-on-dark': 'bg-primary text-text-on-dark shadow-button-on-dark active:bg-primary-pressed',
  'secondary-on-dark': 'bg-cream-button text-on-cream-button',
  // Quiet companion to another button (e.g. Cancel next to a confirm).
  secondary: 'bg-surface-muted text-on-cream-button',
  // Destructive actions: soft to offer it, solid to confirm it.
  'danger-soft': 'bg-error-bg text-error',
  danger: 'bg-error text-text-on-dark',
}

type ButtonVariant = keyof typeof variants

type ButtonProps = ComponentProps<'button'> & {
  variant?: ButtonVariant
  // Shows a spinner and disables the button, e.g. while a form submits.
  loading?: boolean
}

export function Button({
  variant = 'primary',
  loading = false,
  disabled,
  className,
  children,
  ...props
}: ButtonProps) {
  return (
    <button
      className={`${base} ${variants[variant]} ${className ?? ''}`}
      disabled={disabled || loading}
      aria-busy={loading || undefined}
      {...props}
    >
      {loading && <LoaderCircle className="size-5 motion-safe:animate-spin" aria-hidden="true" />}
      {children}
    </button>
  )
}

type ButtonLinkProps = LinkProps & { variant?: ButtonVariant }

// A navigation link styled as a button ("Create account" on the landing page).
export function ButtonLink({ variant = 'primary', className, ...props }: ButtonLinkProps) {
  return <Link className={`${base} ${variants[variant]} ${className ?? ''}`} {...props} />
}
