import { LoaderCircle } from 'lucide-react'
import type { ComponentProps } from 'react'
import { Link, type LinkProps } from 'react-router'

const base =
  'flex h-button items-center justify-center gap-2 rounded-pill text-button font-bold motion-safe:transition-colors disabled:cursor-not-allowed'

const variants = {
  primary: 'bg-primary text-text-on-dark shadow-button active:bg-primary-pressed',
  // Over the dark hero, the drop-shadow is a translucent near-black instead.
  'primary-on-dark': 'bg-primary text-text-on-dark shadow-button-on-dark active:bg-primary-pressed',
  'secondary-on-dark': 'bg-cream-button text-on-cream-button',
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
