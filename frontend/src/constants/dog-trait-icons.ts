import {
  BatteryMedium,
  DoorOpen,
  EyeOff,
  Feather,
  Footprints,
  Mars,
  Mountain,
  Ruler,
  ShieldAlert,
  Venus,
  Wind,
  Zap,
  type LucideIcon,
} from 'lucide-react'
import type { DogSex, LeashBehavior, Temperament } from '@/types/api'
import type { TraitOption } from './dog-traits'

// One icon per trait value, shared by the dog form, the dog detail page and
// the walker-profile form, so a trait looks the same everywhere.

export const sexIcons: Record<DogSex, LucideIcon> = { male: Mars, female: Venus }

export const leashIcons: Record<LeashBehavior, LucideIcon> = {
  calm: Feather,
  pulls: Wind,
  lunges: Zap,
  reactive: ShieldAlert,
}

export const temperamentIcons: Record<Temperament, LucideIcon> = {
  independent: Footprints,
  stubborn: Mountain,
  aloof: EyeOff,
}

// Traits shown as one tile whatever the value.
export const SizeIcon = Ruler
export const EnergyIcon = BatteryMedium
export const ReactiveIcon = ShieldAlert
export const EscapeArtistIcon = DoorOpen

// Trait options with their icons, ready for ChoiceTiles / CheckTiles.
export const withIcons = <T extends string>(
  options: readonly TraitOption<T>[],
  icons: Record<T, LucideIcon>,
) => options.map((o) => ({ ...o, icon: icons[o.value] }))
