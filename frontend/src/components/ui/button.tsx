import { LoaderCircle } from 'lucide-react'
import type { ComponentProps } from 'react'
import { Link, type LinkProps } from 'react-router'

// Disabled for a reason other than loading (e.g. a pristine form): dimmed and
// flat, so it doesn't look pressable. While loading (aria-busy) it keeps its
// full look. Variant classes sort after plain ones, so this beats a variant's
// shadow.
const base =
  'flex items-center justify-center gap-2 rounded-pill font-bold motion-safe:transition-colors disabled:cursor-not-allowed disabled:not-aria-busy:opacity-50 disabled:not-aria-busy:shadow-none'

// md: the handoff's full-size button. sm: compact, for an action inside a
// card; its drop-shadow is halved to match. icon: a round 44px button holding
// only an icon (give it an aria-label).
const sizes = {
  md: 'h-button text-button',
  sm: 'h-button-sm px-4 text-sm',
  icon: 'size-icon-button shrink-0',
}

type ButtonSize = keyof typeof sizes

const variants = {
  primary: 'bg-primary text-text-on-dark active:bg-primary-pressed',
  // Over the dark hero, the drop-shadow is a translucent near-black instead.
  'primary-on-dark': 'bg-primary text-text-on-dark active:bg-primary-pressed',
  'secondary-on-dark': 'bg-cream-button text-on-cream-button',
  // Quiet companion to another button (e.g. Cancel next to a confirm).
  secondary: 'bg-surface-muted text-on-cream-button',
  // Destructive actions: soft to offer it, solid to confirm it.
  'danger-soft': 'bg-error-bg text-error',
  danger: 'bg-error text-text-on-dark',
}

type ButtonVariant = keyof typeof variants

// The raised variants' drop-shadow, per size.
const shadows: Partial<Record<ButtonVariant, Record<ButtonSize, string>>> = {
  primary: { md: 'shadow-button', sm: 'shadow-button-sm', icon: 'shadow-button-sm' },
  'primary-on-dark': { md: 'shadow-button-on-dark', sm: 'shadow-button-on-dark-sm', icon: 'shadow-button-on-dark-sm' },
}

const buttonClass = (variant: ButtonVariant, size: ButtonSize, className?: string) =>
  `${base} ${sizes[size]} ${variants[variant]} ${shadows[variant]?.[size] ?? ''} ${className ?? ''}`

type ButtonProps = ComponentProps<'button'> & {
  variant?: ButtonVariant
  size?: ButtonSize
  // Shows a spinner and disables the button, e.g. while a form submits.
  loading?: boolean
}

export function Button({
  variant = 'primary',
  size = 'md',
  loading = false,
  disabled,
  className,
  children,
  ...props
}: ButtonProps) {
  return (
    <button
      className={buttonClass(variant, size, className)}
      disabled={disabled || loading}
      aria-busy={loading || undefined}
      {...props}
    >
      {loading && (
        <LoaderCircle
          className={`${size === 'sm' ? 'size-4' : 'size-5'} motion-safe:animate-spin`}
          aria-hidden="true"
        />
      )}
      {children}
    </button>
  )
}

type ButtonLinkProps = LinkProps & { variant?: ButtonVariant; size?: ButtonSize }

// A navigation link styled as a button ("Create account" on the landing page).
export function ButtonLink({ variant = 'primary', size = 'md', className, ...props }: ButtonLinkProps) {
  return <Link className={buttonClass(variant, size, className)} {...props} />
}
