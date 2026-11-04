import { zodResolver } from '@hookform/resolvers/zod'
import { useId, type ReactNode } from 'react'
import { Controller, useForm } from 'react-hook-form'
import { useNavigate } from 'react-router'
import { Button } from '@/components/ui/button'
import { ChoiceTiles, type TileOption } from '@/components/ui/choice-tiles'
import { FormAlert } from '@/components/ui/form-alert'
import { ImagePlaceholder } from '@/components/ui/image-placeholder'
import { StepSlider } from '@/components/ui/step-slider'
import { StepperField } from '@/components/ui/stepper-field'
import { SwitchField } from '@/components/ui/switch-field'
import { TextAreaField } from '@/components/ui/textarea-field'
import { TextField } from '@/components/ui/text-field'
import { paths } from '@/config/paths'
import {
  dogSexes,
  dogSizes,
  energyLevels,
  leashBehaviors,
  temperaments,
  type TraitOption,
} from '@/constants/dog-traits'
import { ApiError, isUnauthenticated } from '@/lib/api-client'
import { genericErrorMessage, useFieldErrors } from '@/lib/form-errors'
import type { Dog, DogSize, EnergyLevel } from '@/types/api'
import type { DogBody } from '../api'
import {
  type DogFormOutput,
  type DogFormValues,
  dogSchema,
  emptyDogForm,
  toDogFormValues,
  todayISO,
} from '../schema'
import { leashIcons, sexIcons, temperamentIcons } from '../trait-icons'

const withIcons = <T extends string>(
  options: readonly TraitOption<T>[],
  icons: Record<T, TileOption<T>['icon']>,
): TileOption<T>[] => options.map((o) => ({ ...o, icon: icons[o.value] }))

const sexTiles = withIcons(dogSexes, sexIcons)
const leashTiles = withIcons(leashBehaviors, leashIcons)
const temperamentTiles = withIcons(temperaments, temperamentIcons)

type DogFormProps = {
  // Editing: the saved dog the form starts from. Omitted: a new dog.
  dog?: Dog
  // Sends the body (create or update; the route picks which).
  submit: (body: DogBody) => Promise<Dog>
  submitLabel: string
  onSaved: (dog: Dog) => void
}

// Creates or edits a dog. The photo isn't part of this form.
export function DogForm({ dog, submit, submitLabel, onSaved }: DogFormProps) {
  const navigate = useNavigate()
  const form = useForm<DogFormValues, unknown, DogFormOutput>({
    resolver: zodResolver(dogSchema),
    defaultValues: dog ? toDogFormValues(dog) : emptyDogForm,
    mode: 'onTouched',
  })
  const { register, control, handleSubmit, setError, formState } = form
  const { errorFor, handleServerError } = useFieldErrors(form)

  const onSubmit = handleSubmit(async (values) => {
    try {
      onSaved(await submit(values))
    } catch (error) {
      if (isUnauthenticated(error)) {
        navigate(paths.login, { replace: true })
        return
      }
      const handled = handleServerError(error, {
        invalid_birth_date: { field: 'birth_date', message: "Birth date can't be in the future" },
      })
      if (handled) return
      setError('root.server', {
        message:
          // Editing a dog that was deleted meanwhile (e.g. in another tab).
          error instanceof ApiError && error.code === 'dog_not_found'
            ? 'This dog no longer exists.'
            : genericErrorMessage(error),
      })
    }
  })

  return (
    <form noValidate onSubmit={onSubmit} className="flex flex-col gap-8">
      <Section title="Basics">
        <TextField
          label="Name"
          placeholder="e.g. Mochi"
          autoComplete="off"
          error={errorFor('name')}
          {...register('name')}
        />
        <TextField
          label="Breed"
          placeholder="e.g. Shiba Inu, or Mixed"
          autoComplete="off"
          error={errorFor('breed')}
          {...register('breed')}
        />
        <Controller
          control={control}
          name="sex"
          render={({ field }) => (
            <ChoiceTiles
              label="Sex"
              name={field.name}
              options={sexTiles}
              value={field.value}
              onChange={field.onChange}
              onBlur={field.onBlur}
              inputRef={field.ref}
              error={errorFor('sex')}
            />
          )}
        />
        <TextField
          label="Birth date"
          type="date"
          max={todayISO()}
          hint="An estimate is fine for rescues."
          error={errorFor('birth_date')}
          {...register('birth_date')}
        />
      </Section>

      <Section title="Size & energy">
        <Controller
          control={control}
          name="size"
          render={({ field }) => (
            <StepSlider
              label="Size"
              name={field.name}
              options={dogSizes}
              value={field.value}
              onChange={field.onChange}
              onBlur={field.onBlur}
              inputRef={field.ref}
              error={errorFor('size')}
              preview={<SizePreview value={field.value} />}
            />
          )}
        />
        <Controller
          control={control}
          name="energy_level"
          render={({ field }) => (
            <StepSlider
              label="Energy"
              name={field.name}
              options={energyLevels}
              value={field.value}
              onChange={field.onChange}
              onBlur={field.onBlur}
              inputRef={field.ref}
              error={errorFor('energy_level')}
              preview={<EnergyPreview value={field.value} />}
            />
          )}
        />
      </Section>

      <Section title="Behaviour">
        <Controller
          control={control}
          name="leash_behavior"
          render={({ field }) => (
            <ChoiceTiles
              label="On the leash"
              name={field.name}
              options={leashTiles}
              value={field.value}
              onChange={field.onChange}
              onBlur={field.onBlur}
              inputRef={field.ref}
              error={errorFor('leash_behavior')}
            />
          )}
        />
        <Controller
          control={control}
          name="temperament"
          render={({ field }) => (
            <ChoiceTiles
              label="Temperament"
              name={field.name}
              options={temperamentTiles}
              columns={3}
              value={field.value}
              onChange={field.onChange}
              onBlur={field.onBlur}
              inputRef={field.ref}
              error={errorFor('temperament')}
            />
          )}
        />
        <SwitchField
          label="Reactive"
          description="Reacts strongly to other dogs or people"
          {...register('is_reactive')}
        />
        <SwitchField
          label="Escape artist"
          description="Slips collars or bolts through gaps"
          {...register('is_escape_artist')}
        />
      </Section>

      <Section title="Walks">
        <Controller
          control={control}
          name="avg_walk_time_minutes"
          render={({ field }) => (
            <StepperField
              label="Usual walk length"
              name={field.name}
              value={field.value}
              onChange={field.onChange}
              onBlur={field.onBlur}
              inputRef={field.ref}
              step={15}
              min={15}
              unit="min"
              hint="Each booked walk lasts this long."
              error={errorFor('avg_walk_time_minutes')}
            />
          )}
        />
      </Section>

      <Section title="Care notes" description="Optional. Walkers see these before accepting a walk.">
        <TextAreaField
          label="Treats & feeding"
          placeholder="e.g. No treats, allergic to chicken"
          error={errorFor('feeding_permissions')}
          {...register('feeding_permissions')}
        />
        <TextAreaField
          label="Special needs"
          placeholder="e.g. Takes it slow on stairs"
          error={errorFor('special_needs')}
          {...register('special_needs')}
        />
        <TextAreaField
          label="Vaccinations"
          placeholder="e.g. Rabies, Jan 2026"
          error={errorFor('vaccination_info')}
          {...register('vaccination_info')}
        />
        <TextAreaField
          label="Anything else"
          placeholder="e.g. Collapsing trachea, use the harness"
          error={errorFor('other_notes')}
          {...register('other_notes')}
        />
      </Section>

      <div className="flex flex-col gap-4">
        {formState.errors.root?.server?.message && (
          <FormAlert message={formState.errors.root.server.message} />
        )}
        {/* Editing with nothing changed: nothing to save. */}
        <Button
          type="submit"
          loading={formState.isSubmitting}
          disabled={dog !== undefined && !formState.isDirty}
        >
          {submitLabel}
        </Button>
      </div>
    </form>
  )
}

function Section({
  title,
  description,
  children,
}: {
  title: string
  description?: string
  children: ReactNode
}) {
  const id = useId()
  return (
    <section aria-labelledby={id} className="flex flex-col gap-5">
      <div className="flex flex-col gap-1">
        <h2 id={id} className="font-display text-lg font-extrabold">
          {title}
        </h2>
        {description && <p className="text-helper text-text-muted">{description}</p>}
      </div>
      {children}
    </section>
  )
}

// Placeholder squares until the illustrations exist. The size one grows with
// the size, so the scale still reads at a glance.
const sizeBoxes: Record<DogSize, string> = {
  toy: 'size-16',
  small: 'size-20',
  medium: 'size-24',
  large: 'size-28',
  giant: 'size-32',
}

function SizePreview({ value }: { value: DogSize | undefined }) {
  const option = dogSizes.find((o) => o.value === value)
  return (
    <TraitPreview caption={option ? `${option.label} · ${option.description}` : 'Pick a size below'}>
      <div className="flex h-32 items-end justify-center">
        <ImagePlaceholder
          label={option ? `${option.label} dog image` : 'Dog image'}
          className={option ? sizeBoxes[option.value] : 'size-24'}
        />
      </div>
    </TraitPreview>
  )
}

function EnergyPreview({ value }: { value: EnergyLevel | undefined }) {
  const option = energyLevels.find((o) => o.value === value)
  return (
    <TraitPreview caption={option ? option.description! : 'Pick an energy level below'}>
      <ImagePlaceholder
        label={option ? `${option.label} energy image` : 'Energy image'}
        className="size-24"
      />
    </TraitPreview>
  )
}

function TraitPreview({ caption, children }: { caption: string; children: ReactNode }) {
  return (
    <div className="flex flex-col items-center gap-2 rounded-2xl bg-canvas py-4">
      {children}
      <p aria-live="polite" className="text-helper text-text-muted">
        {caption}
      </p>
    </div>
  )
}
