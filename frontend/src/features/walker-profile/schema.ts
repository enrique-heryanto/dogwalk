import { z } from 'zod'
import {
  ageGroups,
  dogSizes,
  energyLevels,
  leashBehaviors,
  temperaments,
  traitValues,
} from '@/constants/dog-traits'
import type { WalkerProfile } from '@/types/api'

// Mirrors the request body of POST and PUT /me/walker-profile
// (dogwalk/backend/docs/api-contract.md §4). The server decides; this only
// saves a round trip.

export const MIN_RADIUS_KM = 1
export const MAX_RADIUS_KM = 50

// At least one item unless `required` is ''. Duplicates can't happen: the
// tiles only ever produce each value once.
const list = <T extends string>(values: T[], required: string) => {
  const items = z.array(z.enum(values))
  return required ? items.min(1, required) : items
}

export const walkerProfileSchema = z.object({
  service_radius_km: z
    .number({ error: 'Enter how far you will travel' })
    .int('Use whole kilometres')
    .min(MIN_RADIUS_KM, `Must be at least ${MIN_RADIUS_KM} km`)
    .max(MAX_RADIUS_KM, `Must be at most ${MAX_RADIUS_KM} km`),
  accepted_sizes: list(traitValues(dogSizes), 'Pick at least one size'),
  accepted_energy_levels: list(traitValues(energyLevels), 'Pick at least one energy level'),
  accepted_age_groups: list(traitValues(ageGroups), 'Pick at least one age'),
  handled_leash_behaviors: list(traitValues(leashBehaviors), 'Pick at least one'),
  // Only ranks matches, never filters a walker out, so none is fine.
  handled_temperaments: list(traitValues(temperaments), ''),
  handles_reactive_dogs: z.boolean(),
  handles_escape_artists: z.boolean(),
  accepting_bookings: z.boolean(),
})

export type WalkerProfileFormValues = z.input<typeof walkerProfileSchema>
export type WalkerProfileFormOutput = z.output<typeof walkerProfileSchema>

// Nothing picked in the lists: like the dog form's traits, these drive
// matchmaking, so each one should be a deliberate choice.
export const emptyWalkerProfileForm: WalkerProfileFormValues = {
  service_radius_km: 5,
  accepted_sizes: [],
  accepted_energy_levels: [],
  accepted_age_groups: [],
  handled_leash_behaviors: [],
  handled_temperaments: [],
  handles_reactive_dogs: false,
  handles_escape_artists: false,
  accepting_bookings: true,
}

// A saved profile as the form's starting values (editing).
export const toWalkerProfileFormValues = (profile: WalkerProfile): WalkerProfileFormValues => ({
  service_radius_km: profile.service_radius_km,
  accepted_sizes: profile.accepted_sizes,
  accepted_energy_levels: profile.accepted_energy_levels,
  accepted_age_groups: profile.accepted_age_groups,
  handled_leash_behaviors: profile.handled_leash_behaviors,
  handled_temperaments: profile.handled_temperaments,
  handles_reactive_dogs: profile.handles_reactive_dogs,
  handles_escape_artists: profile.handles_escape_artists,
  accepting_bookings: profile.accepting_bookings,
})
