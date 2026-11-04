import { Check } from 'lucide-react'
import { useId, type ComponentType, type ReactNode, type Ref } from 'react'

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

type TilesProps<T extends string> = {
  label: string
  name: string
  options: readonly TileOption<T>[]
  onBlur: () => void
  inputRef?: Ref<HTMLInputElement>
  error?: string
  // Shown under the tiles while there's no error.
  hint?: string
  columns?: keyof typeof columnClasses
}

type ChoiceTilesProps<T extends string> = TilesProps<T> & {
  value: T | undefined
  onChange: (value: T) => void
}

// Pick one of a few options, shown as tappable cards. A radio group under the
// hood, so it can start with nothing picked and arrow keys move the choice.
export function ChoiceTiles<T extends string>({
  value,
  onChange,
  ...props
}: ChoiceTilesProps<T>) {
  const selected = props.options.findIndex((o) => o.value === value)
  return (
    <TileGroup
      {...props}
      renderInput={(option, i, inputProps) => (
        <input
          type="radio"
          checked={i === selected}
          onChange={() => onChange(option.value)}
          ref={i === Math.max(selected, 0) ? props.inputRef : undefined}
          {...inputProps}
        />
      )}
    />
  )
}

type CheckTilesProps<T extends string> = TilesProps<T> & {
  value: readonly T[]
  onChange: (value: T[]) => void
}

// Pick any number of options, shown as the same cards as ChoiceTiles plus a
// check mark on each picked one. Checkboxes under the hood. The value always
// lists the picked options in `options` order, whatever order they were
// ticked in.
export function CheckTiles<T extends string>({ value, onChange, ...props }: CheckTilesProps<T>) {
  const toggle = (toggled: T) =>
    onChange(
      props.options
        .map((o) => o.value)
        .filter((v) => (v === toggled ? !value.includes(v) : value.includes(v))),
    )
  return (
    <TileGroup
      {...props}
      checkMark
      renderInput={(option, i, inputProps) => (
        <input
          type="checkbox"
          checked={value.includes(option.value)}
          onChange={() => toggle(option.value)}
          ref={i === 0 ? props.inputRef : undefined}
          {...inputProps}
        />
      )}
    />
  )
}

type InputProps = {
  name: string
  value: string
  onBlur: () => void
  'aria-invalid': true | undefined
  className: string
}

function TileGroup<T extends string>({
  label,
  name,
  options,
  onBlur,
  error,
  hint,
  columns = 2,
  checkMark = false,
  renderInput,
}: TilesProps<T> & {
  checkMark?: boolean
  renderInput: (option: TileOption<T>, index: number, inputProps: InputProps) => ReactNode
}) {
  const id = useId()
  const errorId = `${id}-error`
  const hintId = `${id}-hint`

  return (
    <fieldset
      aria-describedby={error ? errorId : hint ? hintId : undefined}
      className="flex min-w-0 flex-col gap-1.5"
    >
      <legend className="mb-1.5 text-sm leading-tight font-bold text-text-label">{label}</legend>
      <div className={`grid gap-2 ${columnClasses[columns]}`}>
        {options.map((option, i) => {
          const { value: optionValue, label: optionLabel, description, icon: Icon } = option
          return (
            <label
              key={optionValue}
              className={`group relative flex cursor-pointer flex-col gap-1 rounded-2xl border-[1.5px] bg-surface p-3 motion-safe:transition-colors has-checked:border-primary has-checked:bg-apricot-soft has-focus-visible:shadow-focus ${error ? 'border-error' : 'border-border'}`}
            >
              {renderInput(option, i, {
                name,
                value: optionValue,
                onBlur,
                'aria-invalid': error ? true : undefined,
                className: 'sr-only',
              })}
              {/* On the corner, over the border, so it takes no room from the
                  label in narrow 3-column tiles. */}
              {checkMark && (
                <span
                  aria-hidden="true"
                  className="absolute -top-2 -right-2 flex size-5 items-center justify-center rounded-full bg-primary text-text-on-dark opacity-0 ring-2 ring-surface motion-safe:transition-opacity group-has-checked:opacity-100"
                >
                  <Check className="size-3.5" strokeWidth={3} />
                </span>
              )}
              {Icon && <Icon className="size-5 text-primary" aria-hidden="true" />}
              <span className="text-sm leading-tight font-bold">{optionLabel}</span>
              {description && (
                <span className="text-xs leading-tight text-text-muted">{description}</span>
              )}
            </label>
          )
        })}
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
