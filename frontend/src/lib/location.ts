import { z } from 'zod'

// Typed-in coordinates (until a map picker replaces the inputs). The form
// holds them as strings; the schema turns them into numbers, with an empty
// box as null.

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
