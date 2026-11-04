import { useId, type ComponentType, type Ref } from 'react'

export type TileOption<T extends string> = {
  value: T
  label: string
  description?: string
  icon?: ComponentType<{ className?: string; 'aria-hidden'?: boolean | 'true' }>
}

const columnClasses = {
  2: 'grid-cols-2',
  3: 'grid-cols-3',
}

type ChoiceTilesProps<T extends string> = {
  label: string
  name: string
  options: readonly TileOption<T>[]
  value: T | undefined
  onChange: (value: T) => void
  onBlur: () => void
  inputRef?: Ref<HTMLInputElement>
  error?: string
  columns?: keyof typeof columnClasses
}

// Pick one of a few options, shown as tappable cards. A radio group under the
// hood, so it can start with nothing picked and arrow keys move the choice.
export function ChoiceTiles<T extends string>({
  label,
  name,
  options,
  value,
  onChange,
  onBlur,
  inputRef,
  error,
  columns = 2,
}: ChoiceTilesProps<T>) {
  const id = useId()
  const errorId = `${id}-error`
  const selected = options.findIndex((o) => o.value === value)

  return (
    <fieldset aria-describedby={error ? errorId : undefined} className="flex min-w-0 flex-col gap-1.5">
      <legend className="mb-1.5 text-sm leading-tight font-bold text-text-label">{label}</legend>
      <div className={`grid gap-2 ${columnClasses[columns]}`}>
        {options.map(({ value: optionValue, label: optionLabel, description, icon: Icon }, i) => (
          <label
            key={optionValue}
            className={`flex cursor-pointer flex-col gap-1 rounded-2xl border-[1.5px] bg-surface p-3 motion-safe:transition-colors has-checked:border-primary has-checked:bg-apricot-soft has-focus-visible:shadow-focus ${error ? 'border-error' : 'border-border'}`}
          >
            <input
              type="radio"
              name={name}
              value={optionValue}
              checked={i === selected}
              onChange={() => onChange(optionValue)}
              onBlur={onBlur}
              ref={i === Math.max(selected, 0) ? inputRef : undefined}
              aria-invalid={!!error || undefined}
              className="sr-only"
            />
            {Icon && <Icon className="size-5 text-primary" aria-hidden="true" />}
            <span className="text-sm leading-tight font-bold">{optionLabel}</span>
            {description && (
              <span className="text-xs leading-tight text-text-muted">{description}</span>
            )}
          </label>
        ))}
      </div>
      {error && (
        <p id={errorId} className="text-helper leading-tight text-error">
          {error}
        </p>
      )}
    </fieldset>
  )
}
