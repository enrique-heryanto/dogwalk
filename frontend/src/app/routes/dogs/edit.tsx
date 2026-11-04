import { Navigate, useLocation, useNavigate, useParams } from 'react-router'
import { ImageUpload } from '@/components/image-upload'
import { QueryState } from '@/components/query-state'
import { BackLink } from '@/components/ui/back-link'
import { Skeleton } from '@/components/ui/skeleton'
import { paths } from '@/config/paths'
import {
  isDogNotFound,
  useDeleteDog,
  useDog,
  useRemoveDogAvatar,
  useUpdateDog,
  useUploadDogAvatar,
} from '@/features/dogs/api'
import { DeleteDogCard } from '@/features/dogs/components/delete-dog-card'
import { DogForm } from '@/features/dogs/components/dog-form'
import { DogNotFound } from '@/features/dogs/components/dog-not-found'
import { isUnauthenticated } from '@/lib/api-client'
import { parseId } from '@/utils/route-params'
import type { EditDogState } from './detail'

export default function EditDogRoute() {
  const id = parseId(useParams().id)
  const dog = useDog(id)
  const { trigger } = useUpdateDog(id)
  const uploadAvatar = useUploadDogAvatar(id)
  const removeAvatar = useRemoveDogAvatar(id)
  const deleteDog = useDeleteDog(id)
  const navigate = useNavigate()
  const fromDetail = (useLocation().state as EditDogState | null)?.fromDetail === true

  if (isUnauthenticated(dog.error)) return <Navigate to={paths.login} replace />

  const notFound = id === null || isDogNotFound(dog.error)

  // Back to the detail page, which already shows the saved values (the update
  // wrote them to its cache). Opened from it: pop back to that history entry.
  // Opened directly: replace this one, so Back doesn't reopen the form.
  const onSaved = () => {
    if (fromDetail) navigate(-1)
    else if (id !== null) navigate(paths.dog(id), { replace: true })
  }

  // Forms never stretch wider than max-w-app, on any screen.
  return (
    <div className="mx-auto flex w-full max-w-app flex-col gap-6">
      <header className="flex items-center gap-4">
        <BackLink to={id === null ? paths.dogs : paths.dog(id)} />
        {!notFound && (
          <h1 className="min-w-0 truncate font-display text-2xl font-extrabold md:text-3xl">
            {dog.data ? `Edit ${dog.data.name}` : 'Edit dog'}
          </h1>
        )}
      </header>

      {notFound ? (
        <DogNotFound />
      ) : (
        <QueryState query={dog} what="this dog" placeholder={<Skeleton className="h-[40rem]" />}>
          {(data) => (
            <>
              {/* Its own request: saved as soon as a photo is picked, apart from
                  the form's Save changes. */}
              <section className="rounded-3xl bg-surface p-5 shadow-card">
                <ImageUpload
                  name={data.name}
                  avatarUrl={data.avatar_url}
                  onUpload={(file) => uploadAvatar.trigger(file)}
                  onRemove={() => removeAvatar.trigger()}
                >
                  <p className="font-bold">Photo</p>
                  <p className="text-helper text-text-muted">Saved as soon as you pick it.</p>
                </ImageUpload>
              </section>
              <div className="rounded-3xl bg-surface p-5 shadow-card">
                {/* key: a different dog starts a fresh form. A photo upload
                    updates `data` too, but the same key keeps the form (and
                    any unsaved edits) as is. */}
                <DogForm
                  key={data.id}
                  dog={data}
                  submit={(body) => trigger(body)}
                  submitLabel="Save changes"
                  onSaved={onSaved}
                />
              </div>
              {/* To the list, replacing this entry: the dog's own pages are
                  gone now, so Back shouldn't lead to them. */}
              <DeleteDogCard
                name={data.name}
                deleteDog={() => deleteDog.trigger()}
                onDeleted={() => navigate(paths.dogs, { replace: true })}
              />
            </>
          )}
        </QueryState>
      )}
    </div>
  )
}
