import { Pencil } from 'lucide-react'
import { Link, Navigate, useParams } from 'react-router'
import { QueryState } from '@/components/query-state'
import { BackLink } from '@/components/ui/back-link'
import { Skeleton } from '@/components/ui/skeleton'
import { paths } from '@/config/paths'
import { isDogNotFound, useDog } from '@/features/dogs/api'
import { DogDetails } from '@/features/dogs/components/dog-details'
import { DogNotFound } from '@/features/dogs/components/dog-not-found'
import { isUnauthenticated } from '@/lib/api-client'
import { parseId } from '@/utils/route-params'

// Tells the edit page it was opened from here, so saving can go back to this
// history entry instead of stacking a second copy of it.
export type EditDogState = { fromDetail: true }

// One of the caller's dogs. The API only returns the caller's own dogs, so
// whoever sees this page owns the dog and can edit it.
export default function DogDetailRoute() {
  const id = parseId(useParams().id)
  const dog = useDog(id)

  if (isUnauthenticated(dog.error)) return <Navigate to={paths.login} replace />

  const notFound = id === null || isDogNotFound(dog.error)

  return (
    <div className="flex flex-col gap-6">
      <header className="flex items-center gap-4">
        <BackLink to={paths.dogs} />
        {!notFound && (
          <Link
            to={paths.dogEdit(id)}
            state={{ fromDetail: true } satisfies EditDogState}
            aria-label={dog.data ? `Edit ${dog.data.name}` : 'Edit dog'}
            className="ml-auto flex size-icon-button shrink-0 items-center justify-center rounded-full bg-primary text-text-on-dark shadow-card active:bg-primary-pressed"
          >
            <Pencil size={20} strokeWidth={2.2} aria-hidden="true" />
          </Link>
        )}
      </header>

      {notFound ? (
        <DogNotFound />
      ) : (
        <QueryState
          query={dog}
          what="this dog"
          placeholder={
            <div className="flex flex-col gap-4 lg:grid lg:grid-cols-2 lg:gap-6">
              <Skeleton className="h-60" />
              <Skeleton className="h-60" />
            </div>
          }
        >
          {(data) => <DogDetails dog={data} />}
        </QueryState>
      )}
    </div>
  )
}
