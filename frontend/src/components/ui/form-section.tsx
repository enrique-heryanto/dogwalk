import { useId, type ReactNode } from 'react'

// A titled group of fields inside a long form (the dog and walker-profile
// forms), labelled by its heading for screen readers.
export function FormSection({
  title,
  description,
  children,
}: {
  title: string
  description?: string
  children: ReactNode
}) {
  const id = useId()
  return (
    <section aria-labelledby={id} className="flex flex-col gap-5">
      <div className="flex flex-col gap-1">
        <h2 id={id} className="font-display text-lg font-extrabold">
          {title}
        </h2>
        {description && <p className="text-helper text-text-muted">{description}</p>}
      </div>
      {children}
    </section>
  )
}
