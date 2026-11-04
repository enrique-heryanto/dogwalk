// Stand-in for an illustration that doesn't exist yet: a dashed square that
// says what will go there. Size it with className.
export function ImagePlaceholder({ label, className }: { label: string; className?: string }) {
  return (
    <div
      aria-hidden="true"
      className={`flex shrink-0 items-center justify-center rounded-2xl border-2 border-dashed border-border p-1.5 text-center text-xs leading-tight text-text-placeholder motion-safe:transition-[width,height] ${className ?? ''}`}
    >
      {label}
    </div>
  )
}
