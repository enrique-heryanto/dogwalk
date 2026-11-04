import useSWR from 'swr'
import useSWRMutation from 'swr/mutation'
import { api } from '@/lib/api-client'
import type { Dog } from '@/types/api'

// The caller's active dogs.
export function useDogs() {
  return useSWR<Dog[]>('/dogs')
}

// POST /dogs and PUT /dogs/:id take every field (update is a full replace).
export type DogBody = Omit<Dog, 'id' | 'avatar_url' | 'created_at' | 'updated_at'>

// Appends the created dog to the cached /dogs list (it's ordered by id, so
// the new one goes last), then revalidates the list.
export function useCreateDog() {
  return useSWRMutation<Dog, unknown, '/dogs', DogBody, Dog[]>(
    '/dogs',
    (path, { arg }) => api.post<Dog>(path, arg),
    { populateCache: (dog, list) => [...(list ?? []), dog] },
  )
}
