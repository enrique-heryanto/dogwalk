import { Check } from 'lucide-react'
import { useId, type Ref } from 'react'
import { UserAvatar } from '@/components/user-avatar'
import type { Dog } from '@/types/api'

type DogPickerProps = {
  label: string
  name: string
  dogs: Dog[]
  // undefined: no dog picked yet.
  value: number | undefined
  onChange: (id: number) => void
  onBlur: () => void
  inputRef?: Ref<HTMLInputElement>
  error?: string
  hint?: string
}

// Pick one of the caller's dogs, shown as cards with the dog's photo. A radio
// group, so exactly one dog per walk (a booking has a single dog_id).
export function DogPicker({
  label,
  name,
  dogs,
  value,
  onChange,
  onBlur,
  inputRef,
  error,
  hint,
}: DogPickerProps) {
  const id = useId()
  const errorId = `${id}-error`
  const hintId = `${id}-hint`
  const selected = dogs.findIndex((d) => d.id === value)

  return (
    <fieldset
      aria-describedby={error ? errorId : hint ? hintId : undefined}
      className="flex min-w-0 flex-col gap-1.5"
    >
      <legend className="mb-1.5 text-sm leading-tight font-bold text-text-label">{label}</legend>
      <div className="grid gap-2">
        {dogs.map((dog, i) => (
          <label
            key={dog.id}
            className={`group relative flex cursor-pointer items-center gap-3 rounded-2xl border-[1.5px] bg-surface p-3 motion-safe:transition-colors has-checked:border-primary has-checked:bg-apricot-soft has-focus-visible:shadow-focus ${error ? 'border-error' : 'border-border'}`}
          >
            <input
              type="radio"
              name={name}
              value={dog.id}
              checked={i === selected}
              onChange={() => onChange(dog.id)}
              onBlur={onBlur}
              ref={i === Math.max(selected, 0) ? inputRef : undefined}
              aria-invalid={error ? true : undefined}
              className="sr-only"
            />
            <UserAvatar name={dog.name} avatarUrl={dog.avatar_url} />
            <span className="min-w-0 flex-1">
              <span className="block truncate font-bold">{dog.name}</span>
              <span className="block truncate text-helper text-text-muted">
                {dog.breed} · {dog.avg_walk_time_minutes} min walk
              </span>
            </span>
            <span
              aria-hidden="true"
              className="flex size-6 shrink-0 items-center justify-center rounded-full border-2 border-border text-text-on-dark motion-safe:transition-colors group-has-checked:border-primary group-has-checked:bg-primary"
            >
              <Check className="size-3.5 opacity-0 group-has-checked:opacity-100" strokeWidth={3} />
            </span>
          </label>
        ))}
      </div>
      {error ? (
        <p id={errorId} className="text-helper leading-tight text-error">
          {error}
        </p>
      ) : (
        hint && (
          <p id={hintId} className="text-helper leading-tight text-text-muted">
            {hint}
          </p>
        )
      )}
    </fieldset>
  )
}
