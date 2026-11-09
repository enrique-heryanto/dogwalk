import type { AgeGroup, DogSex, DogSize, EnergyLevel, LeashBehavior, Temperament } from '@/types/api'

// The dog trait values the API accepts, in display order, with their labels.
// The dog form and the walker-profile form (accepted sizes) both read from
// here. Icons are picked by the components that show them.

export type TraitOption<T extends string> = {
  value: T
  label: string
  description?: string
}

// Just the values, e.g. for a z.enum.
export const traitValues = <T extends string>(options: readonly TraitOption<T>[]) =>
  options.map((o) => o.value)

export const dogSexes: readonly TraitOption<DogSex>[] = [
  { value: 'male', label: 'Male' },
  { value: 'female', label: 'Female' },
]

// Smallest first: the form shows sizes as a scale.
export const dogSizes: readonly TraitOption<DogSize>[] = [
  { value: 'toy', label: 'Toy', description: 'Under 5 kg' },
  { value: 'small', label: 'Small', description: '5–10 kg' },
  { value: 'medium', label: 'Medium', description: '10–25 kg' },
  { value: 'large', label: 'Large', description: '25–45 kg' },
  { value: 'giant', label: 'Giant', description: 'Over 45 kg' },
]

export const energyLevels: readonly TraitOption<EnergyLevel>[] = [
  { value: 'low', label: 'Low', description: 'Short, slow walks are plenty' },
  { value: 'moderate', label: 'Moderate', description: 'Happy with a steady stroll' },
  { value: 'high', label: 'High', description: 'Wants a long, brisk walk' },
  { value: 'very_high', label: 'Very high', description: 'Could keep going all day' },
]

export const leashBehaviors: readonly TraitOption<LeashBehavior>[] = [
  { value: 'calm', label: 'Calm', description: 'Walks nicely beside you' },
  { value: 'pulls', label: 'Pulls', description: 'Leans into the leash' },
  { value: 'lunges', label: 'Lunges', description: 'Jumps at things that catch their eye' },
  { value: 'reactive', label: 'Reactive', description: 'Barks or lunges at dogs or people' },
]

export const temperaments: readonly TraitOption<Temperament>[] = [
  { value: 'independent', label: 'Independent', description: 'Does their own thing' },
  { value: 'stubborn', label: 'Stubborn', description: 'Needs some convincing' },
  { value: 'aloof', label: 'Aloof', description: 'Keeps to themselves' },
]

// Never stored on a dog: the API derives it from birth_date (buckets in
// backend/internal/matchmaking/model.go). Walkers pick the ones they accept.
export const ageGroups: readonly TraitOption<AgeGroup>[] = [
  { value: 'young', label: 'Young', description: 'Under 3 years' },
  { value: 'adult', label: 'Adult', description: '3–7 years' },
  { value: 'senior', label: 'Senior', description: '8 years and over' },
]

export const dogSizeLabels = Object.fromEntries(dogSizes.map((o) => [o.value, o.label])) as Record<
  DogSize,
  string
>

// The option for a value, e.g. traitOption(dogSizes, 'small').label → "Small".
export function traitOption<T extends string>(options: readonly TraitOption<T>[], value: T) {
  return options.find((o) => o.value === value)!
}
