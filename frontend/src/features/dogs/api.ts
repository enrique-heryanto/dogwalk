import useSWR, { useSWRConfig } from 'swr'
import useSWRMutation from 'swr/mutation'
import { ApiError, api } from '@/lib/api-client'
import { avatarFormData } from '@/lib/image'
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

const dogKey = (id: number | null) => (id === null ? null : `/dogs/${id}`)

// For writes that return one changed dog: swaps it into the cached /dogs list
// (then revalidates the list), so the list and the dashboard tile update too.
// The write itself populates the dog's own key.
function useSwapIntoDogList() {
  const { mutate } = useSWRConfig()
  return (dog: Dog) =>
    void mutate<Dog[]>('/dogs', (list) => list?.map((d) => (d.id === dog.id ? dog : d)))
}

export function useUpdateDog(id: number | null) {
  const swapIntoList = useSwapIntoDogList()
  return useSWRMutation<Dog, unknown, string | null, DogBody>(
    dogKey(id),
    (path, { arg }) => api.put<Dog>(path, arg),
    { populateCache: true, revalidate: false, onSuccess: swapIntoList },
  )
}

// Soft delete: the dog leaves /dogs (dropped from the cached list, which then
// revalidates), but past bookings keep referencing it. The dog's own key is
// left alone: the page doing the delete is still showing it, and a later
// fetch of it returns dog_not_found.
export function useDeleteDog(id: number | null) {
  const { mutate } = useSWRConfig()
  return useSWRMutation<void, unknown, string | null>(dogKey(id), (path) => api.delete(path), {
    populateCache: false,
    revalidate: false,
    onSuccess: () => void mutate<Dog[]>('/dogs', (list) => list?.filter((d) => d.id !== id)),
  })
}

// Uploads or replaces the dog's photo.
export function useUploadDogAvatar(id: number | null) {
  const swapIntoList = useSwapIntoDogList()
  return useSWRMutation<Dog, unknown, string | null, File>(
    dogKey(id),
    (path, { arg }) => api.post<Dog>(`${path}/avatar`, avatarFormData(arg)),
    { populateCache: true, revalidate: false, onSuccess: swapIntoList },
  )
}

export function useRemoveDogAvatar(id: number | null) {
  const swapIntoList = useSwapIntoDogList()
  return useSWRMutation<Dog, unknown, string | null>(
    dogKey(id),
    (path) => api.delete<Dog>(`${path}/avatar`),
    { populateCache: true, revalidate: false, onSuccess: swapIntoList },
  )
}
