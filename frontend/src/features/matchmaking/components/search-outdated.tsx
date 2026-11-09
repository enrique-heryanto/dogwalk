import { CalendarX } from 'lucide-react'
import { ButtonLink } from '@/components/ui/button'

// For a search the API won't run as asked (isSearchOutdated): the time is no
// longer bookable or the dog was removed. Retrying can't help, so it sends
// the owner back to the schedule step to pick again.
export function SearchOutdated({ changeSearchHref }: { changeSearchHref: string }) {
  return (
    <div
      role="alert"
      className="flex flex-col items-center gap-3 rounded-3xl bg-surface p-6 text-center shadow-card"
    >
      <span className="flex size-12 items-center justify-center rounded-full bg-apricot-soft text-primary">
        <CalendarX className="size-6" aria-hidden="true" />
      </span>
      <div>
        <h2 className="font-display text-xl font-extrabold">This search is out of date</h2>
        <p className="text-helper text-text-muted">
          That time can&apos;t be booked any more, or the dog was removed. Pick again to see who&apos;s
          free.
        </p>
      </div>
      <ButtonLink to={changeSearchHref} className="mt-2 w-full">
        Change dog or time
      </ButtonLink>
    </div>
  )
}
