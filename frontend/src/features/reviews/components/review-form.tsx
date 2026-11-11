import { zodResolver } from '@hookform/resolvers/zod'
import type { ReactNode } from 'react'
import { Controller, useForm } from 'react-hook-form'
import { Button } from '@/components/ui/button'
import { FormAlert } from '@/components/ui/form-alert'
import { TextAreaField } from '@/components/ui/textarea-field'
import { UserAvatar } from '@/components/user-avatar'
import { useFieldErrors } from '@/lib/form-errors'
import type { BookingSide } from '@/types/api'
import { isAlreadyReviewed, reviewErrorMessage, useSubmitReview } from '../api'
import { reviewSchema, type ReviewValues } from '../schema'
import { StarRatingField } from './star-rating-field'

type Reviewee = { name: string; avatar_url: string | null }

type ReviewFormProps = {
  bookingId: number
  // The caller's side of the booking.
  side: BookingSide
  // The other person on the booking: the walker for the owner, the owner for
  // the walker.
  person: Reviewee
  // The booking's dog, rated too when the caller is the walker.
  dog: Reviewee
  // After the review is in, or turned out to be in already.
  onDone: () => void
}

// The caller's post-walk review: stars and an optional comment for the other
// person, and for the walker the same again for the dog, all sent together.
export function ReviewForm({ bookingId, side, person, dog, onDone }: ReviewFormProps) {
  const submit = useSubmitReview(bookingId)
  const isWalker = side === 'walker'

  const form = useForm({
    resolver: zodResolver(reviewSchema),
    defaultValues: {
      comment: '',
      dog: isWalker ? { comment: '' } : undefined,
    },
    mode: 'onTouched',
  })
  const { control, register, handleSubmit, setError, formState } = form
  const { errorFor, handleServerError } = useFieldErrors(form)

  const onSubmit = handleSubmit(async ({ rating, comment, dog: dogValues }: ReviewValues) => {
    try {
      await submit.trigger({
        rating,
        comment: comment || null,
        ...(dogValues && { dog: { rating: dogValues.rating, comment: dogValues.comment || null } }),
      })
      onDone()
    } catch (error) {
      if (isAlreadyReviewed(error)) return onDone()
      if (handleServerError(error)) return
      setError('root.server', { message: reviewErrorMessage(error) })
    }
  })

  const ratingField = (name: 'rating' | 'dog.rating', label: string) => (
    <Controller
      control={control}
      name={name}
      render={({ field }) => (
        <StarRatingField
          label={label}
          name={field.name}
          value={field.value}
          onChange={field.onChange}
          onBlur={field.onBlur}
          inputRef={field.ref}
          error={errorFor(name)}
        />
      )}
    />
  )

  const commentField = (name: 'comment' | 'dog.comment', hint: string) => (
    <TextAreaField
      label="Comment"
      hint={hint}
      rows={3}
      maxLength={1000}
      error={errorFor(name)}
      {...register(name)}
    />
  )

  return (
    <form noValidate onSubmit={onSubmit} className="flex flex-col gap-4">
      <RevieweeCard reviewee={person} note={isWalker ? 'Owner' : 'Your walker'}>
        {ratingField('rating', `How was ${person.name}?`)}
        {commentField(
          'comment',
          isWalker
            ? 'Optional: was the handover smooth, were they on time?'
            : 'Optional: other owners see this on their profile.',
        )}
      </RevieweeCard>

      {isWalker && (
        <RevieweeCard reviewee={dog} note="Dog">
          {ratingField('dog.rating', `How was ${dog.name} on the walk?`)}
          {commentField('dog.comment', 'Optional: behaviour, energy, anything the next walker should know.')}
        </RevieweeCard>
      )}

      {formState.errors.root?.server?.message && (
        <FormAlert message={formState.errors.root.server.message} />
      )}

      <Button type="submit" loading={formState.isSubmitting}>
        Send review
      </Button>
    </form>
  )
}

// Who's being rated, above their fields.
function RevieweeCard({
  reviewee,
  note,
  children,
}: {
  reviewee: Reviewee
  note: string
  children: ReactNode
}) {
  return (
    <section
      aria-label={`Review of ${reviewee.name}`}
      className="flex flex-col gap-5 rounded-3xl bg-surface p-5 shadow-card"
    >
      <div className="flex items-center gap-3">
        <UserAvatar name={reviewee.name} avatarUrl={reviewee.avatar_url} />
        <div className="flex min-w-0 flex-col">
          <p className="truncate font-display text-lg font-extrabold">{reviewee.name}</p>
          <p className="text-helper text-text-muted">{note}</p>
        </div>
      </div>
      {children}
    </section>
  )
}
