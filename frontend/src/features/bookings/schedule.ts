import { z } from 'zod'
import { requiredCoordinate, toPoint } from '@/lib/location'

// When a walk can be booked. Mirrors the backend's pkg/schedule, which
// answers 422 invalid_schedule otherwise: walks start on the hour or half
// hour, at least an hour and at most 7 days from now.
export const SLOT_MINUTES = 30
export const MIN_LEAD_MINUTES = 60
export const MAX_DAYS_AHEAD = 7

const MINUTE = 60_000
const SLOT_MS = SLOT_MINUTES * MINUTE
const MIN_LEAD_MS = MIN_LEAD_MINUTES * MINUTE
const MAX_AHEAD_MS = MAX_DAYS_AHEAD * 24 * 60 * MINUTE

// Slots are counted on the absolute clock (like Go's Time.Truncate), which
// is :00/:30 local time in every timezone a whole or half hour off UTC.
const isOnGrid = (ms: number) => ms % SLOT_MS === 0

// Every bookable walk start as seen at `now`, earliest first (epoch ms).
export function bookableSlots(now: number): number[] {
  const slots: number[] = []
  const last = now + MAX_AHEAD_MS
  for (let t = Math.ceil((now + MIN_LEAD_MS) / SLOT_MS) * SLOT_MS; t <= last; t += SLOT_MS) {
    slots.push(t)
  }
  return slots
}

export function isBookable(iso: string, now: number) {
  const t = Date.parse(iso)
  return !Number.isNaN(t) && isOnGrid(t) && t >= now + MIN_LEAD_MS && t <= now + MAX_AHEAD_MS
}

export type BookableDay = {
  // Local calendar date, YYYY-MM-DD.
  key: string
  // Local midnight of that day.
  date: Date
  slots: number[]
}

const dayKey = (d: Date) =>
  `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`

// The bookable slots grouped by local calendar day. A day with no slot left
// (today, late in the evening) isn't listed.
export function bookableDays(now: number): BookableDay[] {
  const days: BookableDay[] = []
  for (const slot of bookableSlots(now)) {
    const date = new Date(slot)
    const key = dayKey(date)
    if (days.at(-1)?.key !== key) {
      date.setHours(0, 0, 0, 0)
      days.push({ key, date, slots: [] })
    }
    days.at(-1)!.slots.push(slot)
  }
  return days
}

// Minutes since local midnight, to compare slots across days.
export const minuteOfDay = (ms: number) => {
  const d = new Date(ms)
  return d.getHours() * 60 + d.getMinutes()
}

// The slot in `slots` closest to `minute` of the day (earlier on a tie).
export function closestSlot(slots: number[], minute: number) {
  let best = slots[0]!
  for (const slot of slots) {
    if (Math.abs(minuteOfDay(slot) - minute) < Math.abs(minuteOfDay(best) - minute)) best = slot
  }
  return best
}

// `at` if it's bookable, else the first bookable slot at or after it (the
// last one if it's past the window, the first one if there's no `at`).
export function clampToSlots(slots: number[], at: number | undefined) {
  if (at === undefined || Number.isNaN(at)) return slots[0]!
  return slots.find((slot) => slot >= at) ?? slots.at(-1)!
}

// The wizard's first step: which dog, when, and where to pick it up.
// Mirrors POST /bookings' rules for these fields (api-contract.md); the walker
// is picked on the next step.
export const scheduleSchema = z.object({
  dog_id: z.number({ error: 'Pick a dog' }).int().positive(),
  scheduled_at: z
    .string({ error: 'Pick a time' })
    .refine(
      (value) => isBookable(value, Date.now()),
      'Pick a time at least an hour from now, within the next 7 days',
    ),
  address: z
    .string()
    .trim()
    .min(1, 'Enter the pickup address')
    .max(500, 'Use at most 500 characters'),
  latitude: requiredCoordinate(90, 'Drop a pin on the map'),
  longitude: requiredCoordinate(180, 'Drop a pin on the map'),
})

export type ScheduleFormValues = z.input<typeof scheduleSchema>
export type ScheduleValues = z.output<typeof scheduleSchema>

// The wizard carries its progress in the URL (frontend-architecture.md, rule
// 4): /book/walkers?dog=1&at=…&address=…&lat=…&lng=…
export const toWizardSearch = (values: ScheduleValues): Record<string, string> => ({
  dog: String(values.dog_id),
  at: values.scheduled_at,
  address: values.address,
  lat: String(values.latitude),
  lng: String(values.longitude),
})

// The form values the URL carries, if any: coming back from the walkers step,
// or ?dog= after adding a dog. Values are only checked for shape here; the
// form's schema judges them. The pickup point is all from the URL or none
// of it, so it's never half the URL's and half the profile's.
export function fromWizardSearch(params: URLSearchParams): {
  dog_id?: number
  scheduled_at?: string
  pickup?: Pick<ScheduleFormValues, 'address' | 'latitude' | 'longitude'>
} {
  const dog = Number(params.get('dog'))
  const at = Date.parse(params.get('at') ?? '')
  const [address, lat, lng] = ['address', 'lat', 'lng'].map((key) => params.get(key))
  return {
    dog_id: Number.isInteger(dog) && dog > 0 ? dog : undefined,
    scheduled_at: Number.isNaN(at) ? undefined : new Date(at).toISOString(),
    pickup:
      address === null && lat === null && lng === null
        ? undefined
        : { address: address ?? '', latitude: lat ?? '', longitude: lng ?? '' },
  }
}

// The whole search the walkers step needs from the URL, or null when any of
// it is missing or malformed (the schedule step then asks for it again).
// Bookability isn't re-checked here: the search endpoint judges that.
export function toWalkerSearch(params: URLSearchParams): {
  dog_id: number
  scheduled_at: string
  address: string
  latitude: number
  longitude: number
} | null {
  const { dog_id, scheduled_at, pickup } = fromWizardSearch(params)
  const point = pickup && toPoint(pickup.latitude, pickup.longitude)
  const address = pickup?.address.trim()
  if (dog_id === undefined || scheduled_at === undefined || !point || !address) return null
  return { dog_id, scheduled_at, address, ...point }
}
