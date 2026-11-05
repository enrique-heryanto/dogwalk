import { useEffect, useId, useMemo, useRef, type RefCallback } from 'react'
import { WheelPicker } from '@/components/ui/wheel-picker'
import { formatSlot, formatTime } from '@/utils/format'
import { bookableDays, clampToSlots, closestSlot, minuteOfDay, type BookableDay } from '../schedule'

type SlotPickerProps = {
  name: string
  // The walk's start, RFC 3339. Anything not bookable (none yet, or one that
  // went stale while the page was open) is moved to the nearest bookable slot.
  value: string | undefined
  onChange: (value: string) => void
  onBlur: () => void
  inputRef?: RefCallback<HTMLDivElement>
  // The clock the slots are counted from (useNow), so they move with time.
  now: number
  // The dog's usual walk length, to show when the walk ends.
  durationMinutes?: number
  error?: string
}

const weekday = new Intl.DateTimeFormat('en-GB', { weekday: 'short' })
const month = new Intl.DateTimeFormat('en-GB', { month: 'short' })
const pad = (n: number) => String(n).padStart(2, '0')

function dayLabel(day: BookableDay, now: number) {
  const today = new Date(now)
  today.setHours(0, 0, 0, 0)
  const daysAway = Math.round((day.date.getTime() - today.getTime()) / 86_400_000)
  if (daysAway === 0) return 'Today'
  if (daysAway === 1) return 'Tmrw'
  return weekday.format(day.date)
}

// Date and time of a walk: a strip of the bookable days, then an hour and a
// minute wheel offering only that day's bookable times. Every choice lands on
// a bookable slot: switching day keeps the time of day if it can (else the
// closest one), switching hour keeps the minutes if it can.
export function SlotPicker({
  name,
  value,
  onChange,
  onBlur,
  inputRef,
  now,
  durationMinutes,
  error,
}: SlotPickerProps) {
  const id = useId()
  const days = useMemo(() => bookableDays(now), [now])
  const slots = useMemo(() => days.flatMap((d) => d.slots), [days])
  const current = value === undefined ? undefined : Date.parse(value)
  const selected = clampToSlots(slots, current)

  // Puts a missing or no-longer-bookable value onto the slot shown, so the
  // form submits what the picker displays.
  useEffect(() => {
    if (selected !== current) onChange(new Date(selected).toISOString())
  }, [selected, current, onChange])

  const day = days.find((d) => d.slots.includes(selected))!
  const hour = new Date(selected).getHours()
  const minute = new Date(selected).getMinutes()
  const hours = [...new Set(day.slots.map((s) => new Date(s).getHours()))]
  const inHour = day.slots.filter((s) => new Date(s).getHours() === hour)

  const pick = (slot: number) => onChange(new Date(slot).toISOString())

  // Bring the selected day into view when the strip first renders (e.g. a day
  // near the end of the week, restored from the URL).
  const selectedDayRef = useRef<HTMLLabelElement>(null)
  useEffect(() => {
    selectedDayRef.current?.scrollIntoView({ block: 'nearest', inline: 'nearest' })
  }, [])

  const end = durationMinutes === undefined ? null : selected + durationMinutes * 60_000

  return (
    <div className="flex flex-col gap-5">
      <fieldset className="flex min-w-0 flex-col gap-1.5">
        <legend className="mb-1.5 text-sm leading-tight font-bold text-text-label">Date</legend>
        {/* Phones: a swipeable strip bleeding to the card's edges (it has
            p-5) so days scroll under them. From md, where a mouse can't
            swipe, all the days show as a grid instead. */}
        <div className="-mx-5 flex snap-x scroll-px-5 gap-2 overflow-x-auto px-5 pt-0.5 pb-1 [scrollbar-width:none] md:mx-0 md:grid md:grid-cols-4 md:overflow-visible md:px-0 [&::-webkit-scrollbar]:hidden">
          {days.map((d) => (
            <label
              key={d.key}
              ref={d === day ? selectedDayRef : undefined}
              className="relative flex w-16 shrink-0 md:w-auto cursor-pointer snap-start flex-col items-center gap-0.5 rounded-2xl border-[1.5px] border-border bg-surface py-2.5 text-text-muted motion-safe:transition-colors has-checked:border-primary has-checked:bg-primary has-checked:text-text-on-dark has-focus-visible:shadow-focus"
            >
              <input
                type="radio"
                name={`${name}-day`}
                value={d.key}
                checked={d === day}
                onChange={() => pick(closestSlot(d.slots, minuteOfDay(selected)))}
                onBlur={onBlur}
                className="sr-only"
              />
              <span className="text-xs leading-tight font-bold">{dayLabel(d, now)}</span>
              <span className="font-display text-2xl leading-none font-extrabold tabular-nums">
                {d.date.getDate()}
              </span>
              <span className="text-xs leading-tight">{month.format(d.date)}</span>
            </label>
          ))}
        </div>
      </fieldset>

      <div role="group" aria-labelledby={`${id}-time`} className="flex flex-col gap-1.5">
        <span id={`${id}-time`} className="text-sm leading-tight font-bold text-text-label">
          Time
        </span>
        <div className="flex items-center justify-center gap-2 rounded-2xl border-[1.5px] border-border bg-surface py-2">
          <WheelPicker
            label="Hour"
            options={hours.map((h) => ({ value: h, label: pad(h) }))}
            value={hour}
            onChange={(h) => {
              const sameHour = day.slots.filter((s) => new Date(s).getHours() === h)
              pick(sameHour.find((s) => new Date(s).getMinutes() === minute) ?? sameHour[0]!)
            }}
            onBlur={onBlur}
            inputRef={inputRef}
            invalid={!!error}
          />
          <span aria-hidden="true" className="font-display text-2xl font-extrabold text-primary">
            :
          </span>
          <WheelPicker
            label="Minute"
            options={inHour.map((s) => {
              const m = new Date(s).getMinutes()
              return { value: m, label: pad(m) }
            })}
            value={minute}
            onChange={(m) => pick(inHour.find((s) => new Date(s).getMinutes() === m)!)}
            onBlur={onBlur}
            invalid={!!error}
          />
        </div>
      </div>

      {error ? (
        <p role="alert" className="text-helper leading-tight text-error">
          {error}
        </p>
      ) : (
        <p aria-live="polite" className="text-center text-helper font-bold text-text-label">
          {formatSlot(new Date(selected).toISOString())}
          {end !== null && ` – ${formatTime(new Date(end).toISOString())}`}
        </p>
      )}
    </div>
  )
}
