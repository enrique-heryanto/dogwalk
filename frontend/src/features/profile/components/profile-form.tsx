import { zodResolver } from '@hookform/resolvers/zod'
import { CircleCheck } from 'lucide-react'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { Button } from '@/components/ui/button'
import { FormAlert } from '@/components/ui/form-alert'
import { PhoneField } from '@/components/ui/phone-field'
import { TextField } from '@/components/ui/text-field'
import { phoneCountryCode } from '@/config/app'
import { ApiError } from '@/lib/api-client'
import { genericErrorMessage, useFieldErrors } from '@/lib/form-errors'
import { toFullPhone } from '@/lib/phone'
import type { Profile } from '@/types/api'
import { useUpdateMe } from '../api'
import { profileSchema, toFormValues } from '../schema'

type ProfileFormProps = {
  profile: Profile
  // id for the location section, so the missing-location alert can link to it.
  locationId: string
}

// Edits the fields PUT /me replaces. Starts from the profile it's mounted
// with; a background refetch of /me doesn't overwrite what's being typed.
export function ProfileForm({ profile, locationId }: ProfileFormProps) {
  const { trigger } = useUpdateMe()
  const form = useForm({
    resolver: zodResolver(profileSchema),
    defaultValues: toFormValues(profile),
    mode: 'onTouched',
  })
  const { register, handleSubmit, setError, reset, formState } = form
  const { errorFor, handleServerError } = useFieldErrors(form)
  const [saved, setSaved] = useState(false)

  const onSubmit = handleSubmit(async (values) => {
    setSaved(false)
    try {
      const updated = await trigger({ ...values, phone: toFullPhone(values.phone) })
      // The saved values become the new baseline, so "Saved" shows until the
      // next edit.
      reset(toFormValues(updated))
      setSaved(true)
    } catch (error) {
      const handled = handleServerError(error, {
        location_required: {
          field: 'address',
          message: "Walkers can't remove their location: your service area is centred on it.",
        },
      })
      if (handled) return
      setError('root.server', {
        message:
          error instanceof ApiError && error.code === 'location_incomplete'
            ? 'Fill in the address, latitude and longitude, or leave all three empty.'
            : genericErrorMessage(error),
      })
    }
  })

  return (
    <form noValidate onSubmit={onSubmit} className="flex flex-col gap-6">
      <section aria-labelledby="details-heading" className="flex flex-col gap-4">
        <h2 id="details-heading" className="font-display text-lg font-extrabold">
          Your details
        </h2>
        <TextField
          label="Full name"
          autoComplete="name"
          placeholder="e.g. Budi Santoso"
          error={errorFor('name')}
          {...register('name')}
        />
        <PhoneField
          label="Phone number"
          countryCode={phoneCountryCode}
          autoComplete="tel-national"
          inputMode="tel"
          placeholder="812 3456 7890"
          error={errorFor('phone')}
          {...register('phone')}
        />
      </section>

      <section
        id={locationId}
        aria-labelledby="location-heading"
        className="flex scroll-mt-6 flex-col gap-4"
      >
        <div className="flex flex-col gap-1">
          <h2 id="location-heading" className="font-display text-lg font-extrabold">
            Location
          </h2>
          <p className="text-helper text-text-muted">
            If you walk dogs, your service area is centred here. Pickup points for your own dogs'
            walks are chosen per booking.
          </p>
        </div>
        <TextField
          label="Address"
          autoComplete="street-address"
          placeholder="e.g. Jl. Sudirman 1, Jakarta"
          error={errorFor('address')}
          {...register('address')}
        />
        {/* Plain inputs for now; a map picker will fill these in. */}
        <div className="grid grid-cols-2 gap-3">
          <TextField
            label="Latitude"
            inputMode="decimal"
            placeholder="-6.2088"
            error={errorFor('latitude')}
            {...register('latitude')}
          />
          <TextField
            label="Longitude"
            inputMode="decimal"
            placeholder="106.8456"
            error={errorFor('longitude')}
            {...register('longitude')}
          />
        </div>
      </section>

      <div className="mt-1 flex flex-col gap-4">
        {formState.errors.root?.server?.message && (
          <FormAlert message={formState.errors.root.server.message} />
        )}
        {/* Pristine (matches the saved profile): nothing to save. Editing a field
            back to its saved value makes it pristine again. */}
        <Button type="submit" loading={formState.isSubmitting} disabled={!formState.isDirty}>
          Save changes
        </Button>
        <p
          role="status"
          className="flex min-h-5 items-center justify-center gap-1.5 text-helper text-text-muted"
        >
          {saved && !formState.isDirty && (
            <>
              <CircleCheck className="size-4 text-primary" aria-hidden="true" />
              Profile saved
            </>
          )}
        </p>
      </div>
    </form>
  )
}
