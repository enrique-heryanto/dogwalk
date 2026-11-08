import { CalendarClock, MapPin } from 'lucide-react'
import { Skeleton } from '@/components/ui/skeleton'
import { UserAvatar } from '@/components/user-avatar'
import { formatSlot } from '@/utils/format'

type SearchSummaryProps = {
  scheduledAt: string
  address: string
  // undefined while the dog loads; null when it couldn't be loaded (the
  // chip is left out).
  dog: { name: string; avatar_url: string | null } | null | undefined
}

// What the results are for: the walk's time, pickup point and dog, above the
// list. Read-only; they're changed on the schedule step (the page's Back).
export function SearchSummary({ scheduledAt, address, dog }: SearchSummaryProps) {
  return (
    <section
      aria-label="Your walk"
      className="flex items-center gap-3 rounded-3xl bg-surface p-4 shadow-card"
    >
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <p className="flex items-center gap-1.5 font-bold">
          <CalendarClock className="size-4 shrink-0 text-primary" aria-hidden="true" />
          {formatSlot(scheduledAt)}
        </p>
        <p className="flex min-w-0 items-center gap-1.5 text-helper text-text-muted">
          <MapPin className="size-4 shrink-0" aria-hidden="true" />
          <span className="truncate">{address}</span>
        </p>
      </div>
      {dog ? (
        <span className="flex max-w-[40%] shrink-0 items-center gap-2 rounded-pill bg-canvas py-1 pr-3 pl-1">
          <UserAvatar name={dog.name} avatarUrl={dog.avatar_url} size="sm" />
          <span className="truncate text-sm font-bold">{dog.name}</span>
        </span>
      ) : (
        dog === undefined && <Skeleton className="h-12 w-28 shrink-0" />
      )}
    </section>
  )
}
