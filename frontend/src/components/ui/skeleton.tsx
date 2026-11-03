// Loading placeholder: a pulsing block sized by the caller.
export function Skeleton({ className }: { className?: string }) {
  return (
    <div
      aria-hidden="true"
      className={`rounded-3xl bg-canvas-muted motion-safe:animate-pulse ${className ?? ''}`}
    />
  )
}
