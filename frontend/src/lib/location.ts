import { z } from 'zod'

// Coordinates picked on the map (LocationPicker). The form holds them as
// strings, like every other field; the schema turns them into numbers, with
// an empty one (no pin) as null.

const typedNumber = z
  .string()
  .trim()
  .transform((value) => (value === '' ? null : Number(value)))

const notANumber = 'Enter a number, e.g. -6.2088'
const outOfRange = (bound: number) => `Must be between -${bound} and ${bound}`

const inRange = (number: z.ZodNumber, bound: number) =>
  number.min(-bound, outOfRange(bound)).max(bound, outOfRange(bound))

// A coordinate that may be left empty (→ null), e.g. the profile's location.
// bound: 90 for latitude, 180 for longitude.
export const optionalCoordinate = (bound: number) =>
  typedNumber.pipe(inRange(z.number({ error: notANumber }), bound).nullable())

// A coordinate that must be filled in, e.g. a booking's pickup point.
export const requiredCoordinate = (bound: number, missing: string) =>
  typedNumber.pipe(
    inRange(
      z.number({ error: (issue) => (issue.input === null ? missing : notANumber) }),
      bound,
    ),
  )

export type Point = { latitude: number; longitude: number }

// The pin the form's latitude/longitude strings describe, or null when
// either is empty or not a number (no pin).
export function toPoint(latitude: string | undefined, longitude: string | undefined): Point | null {
  if (!latitude?.trim() || !longitude?.trim()) return null
  const point = { latitude: Number(latitude), longitude: Number(longitude) }
  return Number.isFinite(point.latitude) && Number.isFinite(point.longitude) ? point : null
}

// A coordinate as the form stores it: 6 decimals is about 10 cm.
export const toCoordinateString = (value: number) => value.toFixed(6)

// Opens the point in Google Maps (the app on phones that have it, else the
// website), for directions there.
export const googleMapsUrl = ({ latitude, longitude }: Point) =>
  `https://www.google.com/maps/search/?api=1&query=${latitude},${longitude}`
