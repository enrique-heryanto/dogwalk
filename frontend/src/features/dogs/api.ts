import useSWR from 'swr'
import type { Dog } from '@/types/api'

// The caller's active dogs.
export function useDogs() {
  return useSWR<Dog[]>('/dogs')
}
