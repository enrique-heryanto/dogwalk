import type { DogSize } from '@/types/api'

// Display labels for the dog trait values the API accepts. The dog form and
// the walker-profile form (accepted sizes) both read from here.
export const dogSizeLabels: Record<DogSize, string> = {
  toy: 'Toy',
  small: 'Small',
  medium: 'Medium',
  large: 'Large',
  giant: 'Giant',
}
