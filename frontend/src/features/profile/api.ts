import useSWR from 'swr'
import useSWRMutation from 'swr/mutation'
import { api } from '@/lib/api-client'
import { avatarFormData } from '@/lib/image'
import type { Profile } from '@/types/api'

// The signed-in user's profile. A 401 here means there's no session.
export function useMe() {
  return useSWR<Profile>('/me')
}

// PUT /me is a full replace: a location left null clears the stored one.
// address/latitude/longitude must be all set or all null.
export type UpdateProfileBody = {
  name: string
  phone: string
  address: string | null
  latitude: number | null
  longitude: number | null
}

// Writes the returned profile straight into the /me cache, so everything
// reading useMe() updates without a refetch.
export function useUpdateMe() {
  return useSWRMutation(
    '/me',
    (path: string, { arg }: { arg: UpdateProfileBody }) => api.put<Profile>(path, arg),
    { populateCache: true, revalidate: false },
  )
}

// Uploads or replaces the profile photo; the returned profile goes straight
// into the /me cache, like useUpdateMe.
export function useUploadMyAvatar() {
  return useSWRMutation(
    '/me',
    (_path: string, { arg }: { arg: File }) => api.post<Profile>('/me/avatar', avatarFormData(arg)),
    { populateCache: true, revalidate: false },
  )
}

export function useRemoveMyAvatar() {
  return useSWRMutation('/me', () => api.delete<Profile>('/me/avatar'), {
    populateCache: true,
    revalidate: false,
  })
}
