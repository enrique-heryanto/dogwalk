import { Star } from 'lucide-react'
import { useId, useState, type Ref } from 'react'

const words = ['Poor', 'Fair', 'Okay', 'Good', 'Great']

type StarRatingFieldProps = {
  label: string
  name: string
  value: number | undefined
  onChange: (value: number) => void
  onBlur: () => void
  inputRef?: Ref<HTMLInputElement>
  error?: string
}

// 1 to 5 stars to pick from: a radio group under the hood, so it can start
// with nothing picked and arrow keys move the choice. Stars fill up to the
// picked one, or to the hovered one as a preview, with its word beside them.
export function StarRatingField({
  label,
  name,
  value,
  onChange,
  onBlur,
  inputRef,
  error,
}: StarRatingFieldProps) {
  const id = useId()
  const errorId = `${id}-error`
  const [hovered, setHovered] = useState<number>()
  const shown = hovered ?? value ?? 0

  return (
    <fieldset aria-describedby={error ? errorId : undefined} className="flex min-w-0 flex-col gap-1.5">
      <legend className="mb-1.5 text-sm leading-tight font-bold text-text-label">{label}</legend>
      <div className="flex items-center gap-3">
        <div className="flex" onMouseLeave={() => setHovered(undefined)}>
          {words.map((word, i) => {
            const n = i + 1
            return (
              <label
                key={n}
                onMouseEnter={() => setHovered(n)}
                className="flex size-11 cursor-pointer items-center justify-center rounded-full has-focus-visible:shadow-focus"
              >
                <input
                  type="radio"
                  name={name}
                  value={n}
                  checked={value === n}
                  onChange={() => onChange(n)}
                  onBlur={onBlur}
                  ref={n === (value ?? 1) ? inputRef : undefined}
                  aria-label={`${n} ${n === 1 ? 'star' : 'stars'}, ${word}`}
                  aria-invalid={error ? true : undefined}
                  className="sr-only"
                />
                <Star
                  aria-hidden="true"
                  strokeWidth={1.8}
                  className={`size-8 motion-safe:transition-colors ${n <= shown ? 'fill-current text-primary' : error ? 'text-error' : 'text-border'}`}
                />
              </label>
            )
          })}
        </div>
        {shown > 0 && (
          <span aria-hidden="true" className="text-sm font-bold text-text-muted">
            {words[shown - 1]}
          </span>
        )}
      </div>
      {error && (
        <p id={errorId} className="text-helper leading-tight text-error">
          {error}
        </p>
      )}
    </fieldset>
  )
}
