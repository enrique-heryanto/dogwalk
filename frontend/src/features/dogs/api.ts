import useSWR, { useSWRConfig } from 'swr'
import useSWRMutation from 'swr/mutation'
import { ApiError, api } from '@/lib/api-client'
import type { Dog } from '@/types/api'

// The caller's active dogs.
export function useDogs() {
  return useSWR<Dog[]>('/dogs')
}

// One of the caller's dogs. null id: nothing is fetched (the route's id
// wasn't a valid one).
export function useDog(id: number | null) {
  return useSWR<Dog>(id === null ? null : `/dogs/${id}`)
}

// A missing, deleted or someone else's dog all look the same: the API only
// ever shows the caller their own dogs.
export const isDogNotFound = (error: unknown) =>
  error instanceof ApiError && error.code === 'dog_not_found'

// POST /dogs and PUT /dogs/:id take every field (update is a full replace).
export type DogBody = Omit<Dog, 'id' | 'avatar_url' | 'created_at' | 'updated_at'>

// Appends the created dog to the cached /dogs list (it's ordered by id, so
// the new one goes last), then revalidates the list. Also seeds the dog's own
// key, so its detail page renders without a fetch.
export function useCreateDog() {
  const { mutate } = useSWRConfig()
  return useSWRMutation<Dog, unknown, '/dogs', DogBody, Dog[]>(
    '/dogs',
    (path, { arg }) => api.post<Dog>(path, arg),
    {
      populateCache: (dog, list) => [...(list ?? []), dog],
      onSuccess: (dog) => void mutate(`/dogs/${dog.id}`, dog, { revalidate: false }),
    },
  )
}

// Writes the saved dog into its own cache key, and swaps it into the cached
// /dogs list (then revalidates the list) so the list and dashboard update too.
export function useUpdateDog(id: number | null) {
  const { mutate } = useSWRConfig()
  return useSWRMutation<Dog, unknown, string | null, DogBody>(
    id === null ? null : `/dogs/${id}`,
    (path, { arg }) => api.put<Dog>(path, arg),
    {
      populateCache: true,
      revalidate: false,
      onSuccess: (dog) =>
        void mutate<Dog[]>('/dogs', (list) => list?.map((d) => (d.id === dog.id ? dog : d))),
    },
  )
}
