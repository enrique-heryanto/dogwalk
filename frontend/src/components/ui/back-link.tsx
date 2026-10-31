import { ChevronLeft } from 'lucide-react'
import { Link } from 'react-router'

const variants = {
  muted: 'bg-surface-muted',
  // Floating over a photo header.
  floating: 'bg-cream-button/92',
}

type BackLinkProps = {
  to: string
  variant?: keyof typeof variants
}

export function BackLink({ to, variant = 'muted' }: BackLinkProps) {
  return (
    <Link
      to={to}
      aria-label="Back"
      className={`flex size-icon-button items-center justify-center rounded-full text-on-cream-button ${variants[variant]}`}
    >
      <ChevronLeft size={22} strokeWidth={2.2} aria-hidden="true" />
    </Link>
  )
}
