import { useEffect, useRef, type KeyboardEvent, type RefCallback } from 'react'

export type WheelOption = { value: number; label: string }

type WheelPickerProps = {
  // Read out by screen readers, e.g. "Hour".
  label: string
  options: readonly WheelOption[]
  value: number
  onChange: (value: number) => void
  onBlur?: () => void
  // The form library's ref (react-hook-form's field.ref), for setFocus.
  inputRef?: RefCallback<HTMLDivElement>
  invalid?: boolean
}

// Matches h-11 on the rows: 44px, a full tap target.
const ROW_PX = 44
// How long scrolling has to stop before the centred row counts as picked.
const SETTLE_MS = 120

const prefersReducedMotion = () => window.matchMedia('(prefers-reduced-motion: reduce)').matches

// One column of a scroll wheel (like iOS's time picker): three rows show,
// the middle one is the value. Pick by scrolling or swiping (it snaps to a
// row), tapping a row, or the arrow keys. For screen readers it's a
// spinbutton: one focusable control whose value steps up and down.
export function WheelPicker({
  label,
  options,
  value,
  onChange,
  onBlur,
  inputRef,
  invalid = false,
}: WheelPickerProps) {
  const listRef = useRef<HTMLDivElement>(null)
  const settleTimer = useRef<ReturnType<typeof setTimeout>>(undefined)
  const hasScrolled = useRef(false)
  const selected = Math.max(
    options.findIndex((o) => o.value === value),
    0,
  )

  // What the options are, not which array holds them: callers build a new
  // array every render, and the effect below must not re-run on a parent
  // re-render that changed nothing (one mid-drag would yank the wheel back).
  const optionsKey = options.map((o) => o.value).join()

  // Keep the selected row centred when the value or the options change from
  // outside (a tap, a key, another column clamping this one). The first time
  // it jumps there; after that it glides.
  useEffect(() => {
    const list = listRef.current
    if (!list) return
    const top = selected * ROW_PX
    if (Math.abs(list.scrollTop - top) < 1) return
    list.scrollTo({
      top,
      behavior: hasScrolled.current && !prefersReducedMotion() ? 'smooth' : 'instant',
    })
    hasScrolled.current = true
  }, [selected, optionsKey])

  useEffect(() => () => clearTimeout(settleTimer.current), [])

  // Fires throughout a scroll, including the ones the effect above starts;
  // only once it has stopped does the centred row become the value. (Not
  // scrollend: Safari doesn't fire it on every version we support.)
  const onScroll = () => {
    hasScrolled.current = true
    clearTimeout(settleTimer.current)
    settleTimer.current = setTimeout(() => {
      const list = listRef.current
      if (!list) return
      const index = Math.min(Math.max(Math.round(list.scrollTop / ROW_PX), 0), options.length - 1)
      const centred = options[index]
      if (centred && centred.value !== value) onChange(centred.value)
    }, SETTLE_MS)
  }

  const step = (index: number) => {
    const option = options[Math.min(Math.max(index, 0), options.length - 1)]
    if (option && option.value !== value) onChange(option.value)
  }

  const onKeyDown = (event: KeyboardEvent) => {
    const moves: Record<string, number> = {
      ArrowUp: selected - 1,
      ArrowDown: selected + 1,
      PageUp: selected - 3,
      PageDown: selected + 3,
      Home: 0,
      End: options.length - 1,
    }
    const target = moves[event.key]
    if (target === undefined) return
    event.preventDefault()
    step(target)
  }

  const setRefs = (el: HTMLDivElement | null) => {
    listRef.current = el
    inputRef?.(el)
  }

  return (
    <div className="relative h-33 w-20">
      {/* The centre band the selected row sits in. */}
      <div
        aria-hidden="true"
        className={`pointer-events-none absolute inset-x-0 top-11 h-11 rounded-xl bg-apricot-soft ${invalid ? 'ring-[1.5px] ring-error' : ''}`}
      />
      <div
        ref={setRefs}
        role="spinbutton"
        tabIndex={0}
        aria-label={label}
        aria-valuenow={options[selected]?.value}
        aria-valuetext={options[selected]?.label}
        aria-valuemin={options[0]?.value}
        aria-valuemax={options.at(-1)?.value}
        aria-invalid={invalid || undefined}
        onScroll={onScroll}
        onKeyDown={onKeyDown}
        onBlur={onBlur}
        className="relative h-full snap-y snap-mandatory overflow-y-auto overscroll-contain rounded-xl py-11 [scrollbar-width:none] focus:outline-none focus-visible:shadow-focus [&::-webkit-scrollbar]:hidden"
      >
        {options.map((option, i) => (
          <div
            key={option.value}
            aria-hidden="true"
            onClick={() => step(i)}
            className={`flex h-11 cursor-pointer snap-center items-center justify-center font-display text-2xl tabular-nums motion-safe:transition-colors ${i === selected ? 'font-extrabold text-primary' : 'font-semibold text-text-placeholder'}`}
          >
            {option.label}
          </div>
        ))}
      </div>
      {/* Fades the rows above and below the centre band into the card. */}
      <div
        aria-hidden="true"
        className="pointer-events-none absolute inset-x-0 top-0 h-11 bg-linear-to-b from-surface to-surface/0"
      />
      <div
        aria-hidden="true"
        className="pointer-events-none absolute inset-x-0 bottom-0 h-11 bg-linear-to-t from-surface to-surface/0"
      />
    </div>
  )
}
