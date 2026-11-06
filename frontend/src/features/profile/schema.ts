import { z } from 'zod'
import { optionalCoordinate } from '@/lib/location'
import { nationalPhoneSchema, toNationalPhone } from '@/lib/phone'
import type { Profile } from '@/types/api'

// Mirrors PUT /me (dogwalk/backend/docs/api-contract.md §3). Every field is a
// string in the form; empty location fields become null.

const optionalText = (max: number, tooLong: string) =>
  z
    .string()
    .trim()
    .max(max, tooLong)
    .transform((value) => value || null)

const locationFields = ['address', 'latitude', 'longitude'] as const

const missingMessages = {
  address: 'Add the address too',
  latitude: 'Drop a pin on the map too',
  longitude: 'Drop a pin on the map too',
}

export const profileSchema = z
  .object({
    name: z.string().trim().min(1, 'Enter your name').max(100, 'Use at most 100 characters'),
    phone: nationalPhoneSchema,
    address: optionalText(500, 'Use at most 500 characters'),
    latitude: optionalCoordinate(90),
    longitude: optionalCoordinate(180),
  })
  // The location is all-or-nothing: set all three, or clear all three.
  .superRefine((values, ctx) => {
    const missing = locationFields.filter((field) => values[field] === null)
    if (missing.length === 0 || missing.length === locationFields.length) return
    for (const field of missing) {
      ctx.addIssue({ code: 'custom', path: [field], message: missingMessages[field] })
    }
  })

export type ProfileFormValues = z.input<typeof profileSchema>

export const toFormValues = (profile: Profile): ProfileFormValues => ({
  name: profile.name,
  phone: toNationalPhone(profile.phone),
  address: profile.address ?? '',
  latitude: profile.latitude?.toString() ?? '',
  longitude: profile.longitude?.toString() ?? '',
})

// address/latitude/longitude are all set or all null on the server.
export const hasLocation = (profile: Profile) => profile.address !== null
