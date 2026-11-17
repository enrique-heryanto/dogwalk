import { zodResolver } from '@hookform/resolvers/zod'
import { Controller, useForm, useWatch, type DefaultValues } from 'react-hook-form'
import { Navigate, useNavigate, useSearchParams } from 'react-router'
import { LocationPicker } from '@/components/location-picker'
import { QueryState } from '@/components/query-state'
import { BackLink } from '@/components/ui/back-link'
import { Button } from '@/components/ui/button'
import { FormSection } from '@/components/ui/form-section'
import { Highlight } from '@/components/ui/highlight'
import { Skeleton } from '@/components/ui/skeleton'
import { TextField } from '@/components/ui/text-field'
import { UserAvatar } from '@/components/user-avatar'
import { paths } from '@/config/paths'
import { SlotPicker } from '@/features/bookings/components/slot-picker'
import {
  fromWizardSearch,
  scheduleSchema,
  toWizardSearch,
  type ScheduleFormValues,
  type ScheduleValues,
} from '@/features/bookings/schedule'
import { useDogs } from '@/features/dogs/api'
import { DogPicker } from '@/features/dogs/components/dog-picker'
import { isUserNotFound, useWalker } from '@/features/matchmaking/api'
import { NoDogsCard } from '@/features/dogs/components/no-dogs-card'
import { useMe } from '@/features/profile/api'
import { useNow } from '@/hooks/use-now'
import { isUnauthenticated } from '@/lib/api-client'
import { useFieldErrors } from '@/lib/form-errors'
import { toCoordinateString, toPoint } from '@/lib/location'
import type { Dog, Profile } from '@/types/api'
import { parseId } from '@/utils/route-params'

const formPlaceholder = <Skeleton className="h-[40rem]" />

// The map picker sets fields that have no input of their own, so it marks
// them touched and validates itself (like typing then leaving a field would).
const pickedValue = { shouldDirty: true, shouldTouch: true, shouldValidate: true } as const

// The booking wizard's first step: which dog, when, and where to pick it up.
// Submitting doesn't call the API; it moves on to the walker results with the
// choices in the URL (frontend-architecture.md, rule 4). Without a dog there's
// nothing to book, so the page asks for one first.
export default function BookScheduleRoute() {
  const dogs = useDogs()
  const me = useMe()

  if ([dogs, me].some((q) => isUnauthenticated(q.error))) {
    return <Navigate to={paths.login} replace />
  }

  // Forms never stretch wider than max-w-app, on any screen.
  return (
    <div className="mx-auto flex w-full max-w-app flex-col gap-6">
      <header className="flex items-center gap-4">
        <BackLink to={paths.home} />
        <h1 className="font-display text-2xl font-extrabold md:text-3xl">
          Book a <Highlight>walk</Highlight>
        </h1>
      </header>

      <QueryState query={dogs} what="your dogs" placeholder={formPlaceholder}>
        {(dogList) =>
          dogList.length === 0 ? (
            <NoDogsCard />
          ) : (
            <QueryState query={me} what="your profile" placeholder={formPlaceholder}>
              {(profile) => <ScheduleForm dogs={dogList} profile={profile} />}
            </QueryState>
          )
        }
      </QueryState>
    </div>
  )
}

// Starts from what the URL carries (coming back from the walkers step, or
// ?dog= after adding a dog), then sensible defaults: the only dog if there's
// just one, the earliest slot (SlotPicker fills it in), and the profile's
// location as the pickup point.
function defaultValues(
  search: URLSearchParams,
  dogs: Dog[],
  profile: Profile,
): DefaultValues<ScheduleFormValues> {
  const fromUrl = fromWizardSearch(search)
  const urlDog = dogs.find((d) => d.id === fromUrl.dog_id)
  return {
    dog_id: urlDog?.id ?? (dogs.length === 1 ? dogs[0]!.id : undefined),
    scheduled_at: fromUrl.scheduled_at,
    ...(fromUrl.pickup ?? {
      address: profile.address ?? '',
      latitude: profile.latitude?.toString() ?? '',
      longitude: profile.longitude?.toString() ?? '',
    }),
  }
}

function ScheduleForm({ dogs, profile }: { dogs: Dog[]; profile: Profile }) {
  const [search] = useSearchParams()
  const navigate = useNavigate()
  const now = useNow()
  const form = useForm<ScheduleFormValues, unknown, ScheduleValues>({
    resolver: zodResolver(scheduleSchema),
    defaultValues: defaultValues(search, dogs, profile),
    mode: 'onTouched',
  })
  const { control, register, handleSubmit, setValue, formState } = form
  const { errorFor } = useFieldErrors(form)
  const dogId = useWatch({ control, name: 'dog_id' })
  const [latitude, longitude] = useWatch({ control, name: ['latitude', 'longitude'] })
  const dog = dogs.find((d) => d.id === dogId)

  // Booking again (paths.bookAgain) already has its walker: skip the results.
  // Checked up front, so one who's gone or stopped taking bookings falls back
  // to the results instead of failing at Pay. Busy/out of range still only
  // shows at checkout.
  const walkerId = parseId(search.get('walker') ?? undefined)
  const walker = useWalker(walkerId)
  const walkerGone = isUserNotFound(walker.error) || walker.data?.walker === null
  const rebookWith = walkerId !== null && !walkerGone ? String(walkerId) : null

  const onSubmit = handleSubmit(async (values) => {
    const wizard = toWizardSearch(values)
    const own = rebookWith ? { ...wizard, walker: rebookWith } : wizard
    // Record the choices on this page's own history entry first, so the
    // browser's Back from the next step comes back to them.
    await navigate({ search: `?${new URLSearchParams(own)}` }, { replace: true })
    await navigate(rebookWith ? paths.bookCheckout(own) : paths.bookWalkers(wizard))
  })

  return (
    <form
      noValidate
      onSubmit={onSubmit}
      className="flex flex-col gap-8 rounded-3xl bg-surface p-5 shadow-card"
    >
      {walkerGone && (
        <p className="rounded-2xl bg-surface-muted px-3 py-2.5 text-helper text-text-muted">
          {walker.data?.name ?? 'That walker'} isn't taking bookings right now. Pick a time and
          we'll find you another walker.
        </p>
      )}
      {walker.data?.walker && (
        <div className="flex items-center gap-3 rounded-2xl bg-surface-muted p-3">
          <UserAvatar name={walker.data.name} avatarUrl={walker.data.avatar_url} size="sm" />
          <p className="text-helper">
            Booking again with <span className="font-bold">{walker.data.name}</span>
          </p>
        </div>
      )}
      <FormSection title="Who's walking?">
        <Controller
          control={control}
          name="dog_id"
          render={({ field }) => (
            <DogPicker
              label="Dog"
              name={field.name}
              dogs={dogs}
              value={field.value}
              onChange={field.onChange}
              onBlur={field.onBlur}
              inputRef={field.ref}
              error={errorFor('dog_id')}
              hint={dogs.length > 1 ? 'One dog per walk.' : undefined}
            />
          )}
        />
      </FormSection>

      <FormSection
        title="When?"
        description="Walks start on the hour or half hour, from an hour from now up to a week ahead."
      >
        <Controller
          control={control}
          name="scheduled_at"
          render={({ field }) => (
            <SlotPicker
              name={field.name}
              value={field.value}
              onChange={field.onChange}
              onBlur={field.onBlur}
              inputRef={field.ref}
              now={now}
              durationMinutes={dog?.avg_walk_time_minutes}
              error={errorFor('scheduled_at')}
            />
          )}
        />
      </FormSection>

      <FormSection
        title="Pickup point"
        description="Where the walker collects your dog. Starts as your profile's location."
      >
        <LocationPicker
          label="Pin on the map"
          value={toPoint(latitude, longitude)}
          onChange={(point) => {
            setValue('latitude', toCoordinateString(point.latitude), pickedValue)
            setValue('longitude', toCoordinateString(point.longitude), pickedValue)
          }}
          onAddress={(address) => setValue('address', address, pickedValue)}
          error={errorFor('latitude') ?? errorFor('longitude')}
        />
        <TextField
          label="Address"
          autoComplete="street-address"
          placeholder="e.g. Jl. Sudirman 1, Jakarta"
          hint="Filled in from the pin; add a house number or landmark for the walker."
          error={errorFor('address')}
          {...register('address')}
        />
      </FormSection>

      <Button type="submit" loading={formState.isSubmitting}>
        {rebookWith ? 'Continue to checkout' : 'Find walkers'}
      </Button>
    </form>
  )
}
