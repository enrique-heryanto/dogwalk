import { PawPrint } from 'lucide-react'
import { Link } from 'react-router'
import { UserAvatar } from '@/components/user-avatar'
import { paths } from '@/config/paths'
import type { Dog } from '@/types/api'

// Dashboard tile: the caller's dogs at a glance, linking to the full list.
export function MyDogsCard({ dogs }: { dogs: Dog[] }) {
  return (
    <Link
      to={paths.dogs}
      className="flex h-full flex-col justify-between gap-4 rounded-3xl border border-border bg-surface p-4 motion-safe:transition-colors hover:bg-surface-prefix"
    >
      {dogs.length > 0 ? (
        <div className="flex -space-x-3">
          {dogs.slice(0, 3).map((dog) => (
            <UserAvatar
              key={dog.id}
              name={dog.name}
              avatarUrl={dog.avatar_url}
              size="sm"
              className="ring-2 ring-surface"
            />
          ))}
        </div>
      ) : (
        <span className="flex size-10 items-center justify-center rounded-full bg-apricot-soft text-primary">
          <PawPrint className="size-5" aria-hidden="true" />
        </span>
      )}
      <div>
        <p className="font-bold">My dogs</p>
        <p className="text-helper text-text-muted">
          {dogs.length === 0
            ? 'Add your first dog'
            : `${dogs.length} ${dogs.length === 1 ? 'dog' : 'dogs'}`}
        </p>
      </div>
    </Link>
  )
}
