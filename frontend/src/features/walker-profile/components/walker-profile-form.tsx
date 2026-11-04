import { zodResolver } from '@hookform/resolvers/zod'
import { Controller, useForm } from 'react-hook-form'
import { useNavigate } from 'react-router'
import { useSWRConfig } from 'swr'
import { Button } from '@/components/ui/button'
import { CheckTiles } from '@/components/ui/choice-tiles'
import { FormAlert } from '@/components/ui/form-alert'
import { FormSection } from '@/components/ui/form-section'
import { StepperField } from '@/components/ui/stepper-field'
import { SwitchField } from '@/components/ui/switch-field'
import { paths } from '@/config/paths'
import { leashIcons, temperamentIcons, withIcons } from '@/constants/dog-trait-icons'
import {
  ageGroups,
  dogSizes,
  energyLevels,
  leashBehaviors,
  temperaments,
} from '@/constants/dog-traits'
import { ApiError, isUnauthenticated } from '@/lib/api-client'
import { genericErrorMessage, useFieldErrors } from '@/lib/form-errors'
import type { WalkerProfile } from '@/types/api'
import { type WalkerProfileBody, walkerProfileKey } from '../api'
import {
  MAX_RADIUS_KM,
  MIN_RADIUS_KM,
  type WalkerProfileFormOutput,
  type WalkerProfileFormValues,
  emptyWalkerProfileForm,
  toWalkerProfileFormValues,
  walkerProfileSchema,
} from '../schema'

const leashTiles = withIcons(leashBehaviors, leashIcons)
const temperamentTiles = withIcons(temperaments, temperamentIcons)

// Domain error codes this form shows as a form-level message; anything else
// gets the generic one.
const formErrorMessages: Partial<Record<string, string>> = {
  location_required: 'Set your location on your profile first.',
  walker_profile_exists: 'You already have a walker profile.',
}

type WalkerProfileFormProps = {
  // Editing: the saved profile the form starts from. Omitted: a new one.
  profile?: WalkerProfile
  // Sends the body (create or update; the route picks which).
  submit: (body: WalkerProfileBody) => Promise<WalkerProfile>
  submitLabel: string
  onSaved: (profile: WalkerProfile) => void
}

// Creates or edits the caller's walker profile: which dogs they'll walk and
// how far they'll travel. Matchmaking filters on all of it.
export function WalkerProfileForm({ profile, submit, submitLabel, onSaved }: WalkerProfileFormProps) {
  const navigate = useNavigate()
  const { mutate } = useSWRConfig()
  const form = useForm<WalkerProfileFormValues, unknown, WalkerProfileFormOutput>({
    resolver: zodResolver(walkerProfileSchema),
    defaultValues: profile ? toWalkerProfileFormValues(profile) : emptyWalkerProfileForm,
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
      if (handleServerError(error)) return
      const code = error instanceof ApiError ? error.code : ''
      // Created meanwhile, e.g. in another tab: refetch it, so the page
      // switches to editing that one.
      if (code === 'walker_profile_exists') void mutate(walkerProfileKey)
      setError('root.server', { message: formErrorMessages[code] ?? genericErrorMessage(error) })
    }
  })

  return (
    <form noValidate onSubmit={onSubmit} className="flex flex-col gap-8">
      <FormSection title="Service area">
        <Controller
          control={control}
          name="service_radius_km"
          render={({ field }) => (
            <StepperField
              label="How far you'll go"
              name={field.name}
              value={field.value}
              onChange={field.onChange}
              onBlur={field.onBlur}
              inputRef={field.ref}
              step={1}
              min={MIN_RADIUS_KM}
              max={MAX_RADIUS_KM}
              unit="km"
              hint="Measured from the location on your profile."
              error={errorFor('service_radius_km')}
            />
          )}
        />
      </FormSection>

      <FormSection title="Dogs you'll walk" description="Pick every one you're happy with.">
        <Controller
          control={control}
          name="accepted_sizes"
          render={({ field }) => (
            <CheckTiles
              label="Sizes"
              name={field.name}
              options={dogSizes}
              columns={3}
              value={field.value}
              onChange={field.onChange}
              onBlur={field.onBlur}
              inputRef={field.ref}
              error={errorFor('accepted_sizes')}
            />
          )}
        />
        <Controller
          control={control}
          name="accepted_energy_levels"
          render={({ field }) => (
            <CheckTiles
              label="Energy"
              name={field.name}
              options={energyLevels}
              value={field.value}
              onChange={field.onChange}
              onBlur={field.onBlur}
              inputRef={field.ref}
              error={errorFor('accepted_energy_levels')}
            />
          )}
        />
        <Controller
          control={control}
          name="accepted_age_groups"
          render={({ field }) => (
            <CheckTiles
              label="Ages"
              name={field.name}
              options={ageGroups}
              columns={3}
              value={field.value}
              onChange={field.onChange}
              onBlur={field.onBlur}
              inputRef={field.ref}
              error={errorFor('accepted_age_groups')}
            />
          )}
        />
      </FormSection>

      <FormSection title="Handling">
        <Controller
          control={control}
          name="handled_leash_behaviors"
          render={({ field }) => (
            <CheckTiles
              label="On the leash"
              name={field.name}
              options={leashTiles}
              value={field.value}
              onChange={field.onChange}
              onBlur={field.onBlur}
              inputRef={field.ref}
              error={errorFor('handled_leash_behaviors')}
            />
          )}
        />
        <Controller
          control={control}
          name="handled_temperaments"
          render={({ field }) => (
            <CheckTiles
              label="Temperaments"
              name={field.name}
              options={temperamentTiles}
              value={field.value}
              onChange={field.onChange}
              onBlur={field.onBlur}
              inputRef={field.ref}
              hint="Optional. Only used to rank your matches."
              error={errorFor('handled_temperaments')}
            />
          )}
        />
        <SwitchField
          label="Reactive dogs"
          description="Dogs that react strongly to other dogs or people"
          {...register('handles_reactive_dogs')}
        />
        <SwitchField
          label="Escape artists"
          description="Dogs that slip collars or bolt through gaps"
          {...register('handles_escape_artists')}
        />
      </FormSection>

      <FormSection title="Availability">
        <SwitchField
          label="Accepting bookings"
          description="Turn off to pause new requests. Bookings you already have are kept."
          {...register('accepting_bookings')}
        />
      </FormSection>

      <div className="flex flex-col gap-4">
        {formState.errors.root?.server?.message && (
          <FormAlert message={formState.errors.root.server.message} />
        )}
        {/* Editing with nothing changed: nothing to save. */}
        <Button
          type="submit"
          loading={formState.isSubmitting}
          disabled={profile !== undefined && !formState.isDirty}
        >
          {submitLabel}
        </Button>
      </div>
    </form>
  )
}
