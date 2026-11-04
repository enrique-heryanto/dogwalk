import type { DefaultValues } from 'react-hook-form'
import { z } from 'zod'
import {
  dogSexes,
  dogSizes,
  energyLevels,
  leashBehaviors,
  temperaments,
  type TraitOption,
} from '@/constants/dog-traits'
import type { Dog } from '@/types/api'

// Mirrors the Dog request body of POST /dogs and PUT /dogs/:id
// (dogwalk/backend/docs/api-contract.md §5). The server decides; this only
// saves a round trip.

const valuesOf = <T extends string>(options: readonly TraitOption<T>[]) => options.map((o) => o.value)

// Optional free text for the walker: "" is allowed and sent as "".
const notes = z.string().trim().max(2000, 'Use at most 2000 characters')

const pad = (n: number) => String(n).padStart(2, '0')

// Today as YYYY-MM-DD in the viewer's timezone (the date input's format).
export function todayISO() {
  const now = new Date()
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`
}

export const dogSchema = z.object({
  name: z.string().trim().min(1, "Enter your dog's name").max(100, 'Use at most 100 characters'),
  breed: z
    .string()
    .trim()
    .min(1, 'Enter the breed, or "Mixed"')
    .max(100, 'Use at most 100 characters'),
  sex: z.enum(valuesOf(dogSexes), { error: 'Pick one' }),
  birth_date: z
    .string()
    .min(1, 'Enter the birth date')
    .regex(/^\d{4}-\d{2}-\d{2}$/, 'Enter a valid date')
    // Same-format strings compare in date order.
    .refine((date) => date <= todayISO(), "Birth date can't be in the future"),
  size: z.enum(valuesOf(dogSizes), { error: 'Pick a size' }),
  energy_level: z.enum(valuesOf(energyLevels), { error: 'Pick an energy level' }),
  leash_behavior: z.enum(valuesOf(leashBehaviors), { error: 'Pick how they walk on the leash' }),
  temperament: z.enum(valuesOf(temperaments), { error: 'Pick a temperament' }),
  is_reactive: z.boolean(),
  is_escape_artist: z.boolean(),
  avg_walk_time_minutes: z
    .number({ error: 'Enter the walk length in minutes' })
    .int('Use whole minutes')
    .positive('Must be more than 0'),
  feeding_permissions: notes,
  special_needs: notes,
  vaccination_info: notes,
  other_notes: notes,
})

export type DogFormValues = z.input<typeof dogSchema>
export type DogFormOutput = z.output<typeof dogSchema>

// The traits (sex, size, energy, leash, temperament) are left out, so they
// start with nothing picked: a default would quietly mis-describe a dog whose
// owner skipped it, and these drive matchmaking.
export const emptyDogForm: DefaultValues<DogFormValues> = {
  name: '',
  breed: '',
  birth_date: '',
  is_reactive: false,
  is_escape_artist: false,
  avg_walk_time_minutes: 30,
  feeding_permissions: '',
  special_needs: '',
  vaccination_info: '',
  other_notes: '',
}

// A saved dog as the form's starting values (editing). Its fields already
// have the form's types.
export const toDogFormValues = (dog: Dog): DogFormValues => ({
  name: dog.name,
  breed: dog.breed,
  sex: dog.sex,
  birth_date: dog.birth_date,
  size: dog.size,
  energy_level: dog.energy_level,
  leash_behavior: dog.leash_behavior,
  temperament: dog.temperament,
  is_reactive: dog.is_reactive,
  is_escape_artist: dog.is_escape_artist,
  avg_walk_time_minutes: dog.avg_walk_time_minutes,
  feeding_permissions: dog.feeding_permissions,
  special_needs: dog.special_needs,
  vaccination_info: dog.vaccination_info,
  other_notes: dog.other_notes,
})
