import { zodResolver } from '@hookform/resolvers/zod'
import { Camera } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { useForm } from 'react-hook-form'
import { useSWRConfig } from 'swr'
import { Button } from '@/components/ui/button'
import { FormAlert } from '@/components/ui/form-alert'
import { TextAreaField } from '@/components/ui/textarea-field'
import { useNow } from '@/hooks/use-now'
import { ApiError } from '@/lib/api-client'
import { genericErrorMessage, useFieldErrors } from '@/lib/form-errors'
import { shrinkImage } from '@/lib/image'
import type { BookingListItem } from '@/types/api'
import { useEndBooking } from '../api'
import { type EndWalkValues, endPhotoErrorMessage, endWalkSchema, isEndingEarly } from '../end-walk'

// A walk in progress, for its walker: End walk, which asks for a photo (ST07).
// How far along it is shows separately (WalkProgress). Ending early is allowed; the walker is only
// asked, optionally, why. Once ended, the booking's status moves on and the
// page shows the walk summary instead.
export function EndWalk({ booking }: { booking: BookingListItem }) {
  const [open, setOpen] = useState(false)
  const now = useNow(30_000)

  return (
    <div className="flex flex-col gap-3 rounded-2xl bg-apricot-soft p-4">
      <div className="flex min-w-0 flex-col gap-0.5">
        <p className="text-sm font-bold text-text-label">Walk in progress</p>
        <p className="text-helper text-text-muted">
          Take a photo of {booking.dog.name} when you hand them back to end the walk.
        </p>
      </div>

      {open ? (
        <EndWalkForm
          booking={booking}
          early={isEndingEarly(booking, now)}
          onCancel={() => setOpen(false)}
        />
      ) : (
        <Button type="button" size="sm" className="self-start" onClick={() => setOpen(true)}>
          End walk
        </Button>
      )}
    </div>
  )
}

function EndWalkForm({
  booking,
  early,
  onCancel,
}: {
  booking: BookingListItem
  early: boolean
  onCancel: () => void
}) {
  const end = useEndBooking(booking.id)
  const { mutate } = useSWRConfig()
  const inputRef = useRef<HTMLInputElement>(null)
  const [photo, setPhoto] = useState<File | null>(null)
  const [preview, setPreview] = useState<string | null>(null)
  const [photoError, setPhotoError] = useState<string>()
  const [preparing, setPreparing] = useState(false)
  // The server decides what counts as early (by its clock and started_at);
  // if it says early when this device didn't, the reason field appears.
  const [serverSaysEarly, setServerSaysEarly] = useState(false)
  const askReason = early || serverSaysEarly
  const reasonRequired = `Tell ${booking.owner.name} why the walk is ending early.`

  const form = useForm({
    resolver: zodResolver(endWalkSchema),
    defaultValues: { early_end_reason: '' },
    mode: 'onTouched',
  })
  const { register, handleSubmit, setError, setFocus, formState } = form
  const { errorFor, handleServerError } = useFieldErrors(form)

  // The preview's object URL lives as long as it's shown.
  useEffect(() => {
    if (!preview) return
    return () => URL.revokeObjectURL(preview)
  }, [preview])

  async function pick(file: File) {
    setPhotoError(undefined)
    setPreparing(true)
    try {
      const shrunk = await shrinkImage(file)
      setPhoto(shrunk)
      setPreview(URL.createObjectURL(shrunk))
    } catch (err) {
      setPhotoError(endPhotoErrorMessage(err) ?? genericErrorMessage(err))
    } finally {
      setPreparing(false)
    }
  }

  const onSubmit = handleSubmit(async ({ early_end_reason }: EndWalkValues) => {
    // A walk ending early needs a reason (the schema can't say so: whether
    // it's early changes while the form is open).
    const missingReason = askReason && !early_end_reason
    if (missingReason) {
      setError('early_end_reason', { message: reasonRequired })
      setFocus('early_end_reason')
    }
    if (!photo) setPhotoError(`Take a photo of ${booking.dog.name} to end the walk.`)
    if (missingReason || !photo) return

    try {
      await end.trigger({
        photo,
        earlyEndReason: askReason ? early_end_reason : null,
      })
    } catch (error) {
      if (error instanceof ApiError && error.code === 'early_end_reason_required') {
        setServerSaysEarly(true)
        setError('early_end_reason', { message: reasonRequired })
        return
      }
      // Ended or otherwise moved on since the page loaded: refetch to show
      // where it is now.
      if (error instanceof ApiError && error.code === 'booking_not_endable') {
        void mutate(`/bookings/${booking.id}`)
        void mutate('/bookings')
        return
      }
      const photoMessage = endPhotoErrorMessage(error)
      if (photoMessage) {
        setPhotoError(photoMessage)
        return
      }
      if (handleServerError(error)) return
      setError('root.server', { message: genericErrorMessage(error) })
    }
  })

  return (
    <form noValidate onSubmit={onSubmit} className="flex flex-col gap-3">
      <div className="flex flex-col gap-2">
        <p className="text-sm font-bold text-text-label">Photo</p>
        {preview ? (
          <img
            src={preview}
            alt={`Your photo of ${booking.dog.name}`}
            className="aspect-[4/3] w-full rounded-2xl object-cover"
          />
        ) : null}
        <Button
          type="button"
          size="sm"
          variant="secondary"
          className="self-start"
          loading={preparing}
          disabled={formState.isSubmitting}
          onClick={() => inputRef.current?.click()}
        >
          <Camera className="size-4" aria-hidden="true" />
          {photo ? 'Retake photo' : 'Take photo'}
        </Button>
        {photoError && (
          <p role="alert" className="text-helper leading-tight text-error">
            {photoError}
          </p>
        )}
        {/* capture opens the camera on phones; desktops get a file picker.
            image/*, not just the accepted types: shrinkImage turns HEIC and
            the like into JPEG. */}
        <input
          ref={inputRef}
          type="file"
          accept="image/*"
          capture="environment"
          tabIndex={-1}
          className="hidden"
          onChange={(e) => {
            const file = e.target.files?.[0]
            // Cleared so picking the same file again still fires onChange.
            e.target.value = ''
            if (file) void pick(file)
          }}
        />
      </div>

      {askReason && (
        <TextAreaField
          label="Why are you ending early?"
          hint={`The walk is shorter than planned. ${booking.owner.name} will see this.`}
          rows={3}
          maxLength={500}
          error={errorFor('early_end_reason')}
          {...register('early_end_reason')}
        />
      )}

      {formState.errors.root?.server?.message && (
        <FormAlert message={formState.errors.root.server.message} />
      )}

      <div className="flex gap-2">
        <Button type="submit" size="sm" loading={formState.isSubmitting} disabled={preparing}>
          End walk
        </Button>
        <Button
          type="button"
          size="sm"
          variant="secondary"
          disabled={formState.isSubmitting}
          onClick={onCancel}
        >
          Cancel
        </Button>
      </div>
    </form>
  )
}
