import { ChevronRight } from 'lucide-react'
import { Link } from 'react-router'
import { UserAvatar } from '@/components/user-avatar'
import { paths } from '@/config/paths'
import { dogSizeLabels } from '@/constants/dog-traits'
import type { Dog } from '@/types/api'
import { formatAge } from '../format'

// One dog in the "Your dogs" list, linking to its profile.
export function DogCard({ dog }: { dog: Dog }) {
  return (
    <Link
      to={paths.dog(dog.id)}
      className="flex items-center gap-3 rounded-3xl bg-surface p-4 shadow-card motion-safe:transition-shadow hover:shadow-card-hover"
    >
      <UserAvatar name={dog.name} avatarUrl={dog.avatar_url} />
      <div className="min-w-0 flex-1">
        <p className="truncate font-bold">{dog.name}</p>
        <p className="truncate text-helper text-text-muted">
          {dog.breed} · {formatAge(dog.birth_date)}
        </p>
      </div>
      <span className="shrink-0 rounded-pill bg-apricot-soft px-2.5 py-0.5 text-helper font-bold text-primary">
        {dogSizeLabels[dog.size]}
      </span>
      <ChevronRight className="size-5 shrink-0 text-text-muted" aria-hidden="true" />
    </Link>
  )
}
