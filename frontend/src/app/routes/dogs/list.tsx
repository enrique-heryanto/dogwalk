import { Plus } from 'lucide-react'
import { Link, Navigate } from 'react-router'
import { QueryState } from '@/components/query-state'
import { BackLink } from '@/components/ui/back-link'
import { ButtonLink } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { paths } from '@/config/paths'
import { useDogs } from '@/features/dogs/api'
import { DogCard } from '@/features/dogs/components/dog-card'
import { isUnauthenticated } from '@/lib/api-client'

// The caller's dogs. Adding and editing a dog are their own pages
// (paths.dogNew, paths.dog), not built yet.
export default function DogListRoute() {
  const dogs = useDogs()

  if (isUnauthenticated(dogs.error)) return <Navigate to={paths.login} replace />

  return (
    <div className="flex flex-col gap-6">
      <header className="flex items-center gap-4">
        <BackLink to={paths.home} />
        <h1 className="font-display text-2xl font-extrabold md:text-3xl">Your dogs</h1>
        <Link
          to={paths.dogNew}
          aria-label="Add dog"
          className="ml-auto flex size-icon-button shrink-0 items-center justify-center rounded-full bg-primary text-text-on-dark shadow-card active:bg-primary-pressed"
        >
          <Plus size={22} strokeWidth={2.2} aria-hidden="true" />
        </Link>
      </header>

      <QueryState
        query={dogs}
        what="your dogs"
        placeholder={
          <div className="flex flex-col gap-3">
            <Skeleton className="h-[88px]" />
            <Skeleton className="h-[88px]" />
            <Skeleton className="h-[88px]" />
          </div>
        }
      >
        {(list) =>
          list.length === 0 ? (
            <div className="rounded-3xl border-2 border-dashed border-line p-6 text-center">
              <p className="font-bold">No dogs yet</p>
              <p className="text-helper text-text-muted">
                Add your dog so walkers know who they&apos;re walking.
              </p>
              <ButtonLink to={paths.dogNew} className="mt-5 w-full">
                Add your first dog
              </ButtonLink>
            </div>
          ) : (
            <ul className="grid gap-3 md:grid-cols-2 md:gap-4">
              {list.map((dog) => (
                <li key={dog.id}>
                  <DogCard dog={dog} />
                </li>
              ))}
            </ul>
          )
        }
      </QueryState>
    </div>
  )
}
