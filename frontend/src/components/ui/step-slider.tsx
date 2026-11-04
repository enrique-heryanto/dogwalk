import { useId, type ReactNode, type Ref } from 'react'

export type StepOption<T extends string> = { value: T; label: string }

type StepSliderProps<T extends string> = {
  label: string
  name: string
  // In order along the track, smallest first.
  options: readonly StepOption<T>[]
  // undefined: nothing picked yet (no stop is filled).
  value: T | undefined
  onChange: (value: T) => void
  onBlur: () => void
  inputRef?: Ref<HTMLInputElement>
  error?: string
  // Shown above the track, e.g. a picture of the chosen value.
  preview?: ReactNode
}

// A scale with a few fixed stops (size, energy). It looks like a slider but is
// a radio group: it can start with nothing picked, each stop is a 44px tap
// target, and arrow keys / screen readers work as they do for any radios.
export function StepSlider<T extends string>({
  label,
  name,
  options,
  value,
  onChange,
  onBlur,
  inputRef,
  error,
  preview,
}: StepSliderProps<T>) {
  const id = useId()
  const errorId = `${id}-error`
  const count = options.length
  const selected = options.findIndex((o) => o.value === value)
  // The track runs from the centre of the first stop to the centre of the last.
  const inset = 50 / count
  const filled = selected <= 0 ? 0 : (selected / (count - 1)) * (100 - 2 * inset)

  return (
    <fieldset aria-describedby={error ? errorId : undefined} className="flex min-w-0 flex-col gap-2">
      <legend className="mb-1.5 text-sm leading-tight font-bold text-text-label">{label}</legend>
      {preview}
      <div className="relative">
        <div
          aria-hidden="true"
          className="absolute top-[22px] h-1 -translate-y-1/2 rounded-pill bg-canvas-muted"
          style={{ left: `${inset}%`, right: `${inset}%` }}
        />
        <div
          aria-hidden="true"
          className="absolute top-[22px] h-1 -translate-y-1/2 rounded-pill bg-primary motion-safe:transition-[width]"
          style={{ left: `${inset}%`, width: `${filled}%` }}
        />
        <div
          className="relative grid"
          style={{ gridTemplateColumns: `repeat(${count}, minmax(0, 1fr))` }}
        >
          {options.map((option, i) => {
            const isSelected = i === selected
            const reached = selected >= 0 && i <= selected
            return (
              <label key={option.value} className="flex cursor-pointer flex-col items-center gap-1">
                <input
                  type="radio"
                  name={name}
                  value={option.value}
                  checked={isSelected}
                  onChange={() => onChange(option.value)}
                  onBlur={onBlur}
                  ref={i === Math.max(selected, 0) ? inputRef : undefined}
                  aria-invalid={!!error || undefined}
                  className="peer sr-only"
                />
                <span className="flex size-11 items-center justify-center rounded-full peer-focus-visible:shadow-focus">
                  <span
                    className={`rounded-full motion-safe:transition-all ${
                      isSelected
                        ? 'size-6 bg-primary ring-4 ring-apricot-soft'
                        : reached
                          ? 'size-3.5 bg-primary'
                          : `size-3.5 border-2 bg-surface ${error ? 'border-error' : 'border-border'}`
                    }`}
                  />
                </span>
                <span
                  className={`text-center text-xs leading-tight ${isSelected ? 'font-bold text-text' : 'text-text-muted'}`}
                >
                  {option.label}
                </span>
              </label>
            )
          })}
        </div>
      </div>
      {error && (
        <p id={errorId} className="text-helper leading-tight text-error">
          {error}
        </p>
      )}
    </fieldset>
  )
}
