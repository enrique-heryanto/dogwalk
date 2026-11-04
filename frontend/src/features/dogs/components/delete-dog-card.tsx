import { useState } from 'react'
import { useNavigate } from 'react-router'
import { Button } from '@/components/ui/button'
import { FormAlert } from '@/components/ui/form-alert'
import { paths } from '@/config/paths'
import { isUnauthenticated } from '@/lib/api-client'
import { genericErrorMessage } from '@/lib/form-errors'
import { isDogNotFound } from '../api'

type DeleteDogCardProps = {
  name: string
  // Sends the delete (the route wires the hook).
  deleteDog: () => Promise<unknown>
  onDeleted: () => void
}

// Removing a dog, behind a confirm step. There's no way to bring a removed
// dog back, so the first button only asks; the second one deletes.
export function DeleteDogCard({ name, deleteDog, onDeleted }: DeleteDogCardProps) {
  const navigate = useNavigate()
  const [confirming, setConfirming] = useState(false)
  const [deleting, setDeleting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function confirm() {
    setError(null)
    setDeleting(true)
    try {
      await deleteDog()
      onDeleted()
    } catch (err) {
      if (isUnauthenticated(err)) {
        navigate(paths.login, { replace: true })
        return
      }
      // Already gone (e.g. removed in another tab): same end result.
      if (isDogNotFound(err)) {
        onDeleted()
        return
      }
      setError(genericErrorMessage(err))
      setDeleting(false)
    }
  }

  return (
    <section
      aria-labelledby="delete-dog-heading"
      className="flex flex-col gap-4 rounded-3xl bg-surface p-5 shadow-card"
    >
      <div className="flex flex-col gap-1">
        <h2 id="delete-dog-heading" className="font-display text-lg font-extrabold">
          Remove dog
        </h2>
        <p className="text-helper text-text-muted">
          {name} disappears from your dogs and can&apos;t be booked anymore. Past walks keep their
          details.
        </p>
      </div>

      {error && <FormAlert message={error} />}

      {confirming ? (
        <div className="flex flex-col gap-3">
          <p role="status" className="text-sm font-bold">
            Remove {name}? This can&apos;t be undone.
          </p>
          <div className="grid grid-cols-2 gap-3">
            <Button
              type="button"
              variant="secondary"
              disabled={deleting}
              onClick={() => setConfirming(false)}
              autoFocus
            >
              Cancel
            </Button>
            <Button type="button" variant="danger" loading={deleting} onClick={() => void confirm()}>
              Remove
            </Button>
          </div>
        </div>
      ) : (
        <Button type="button" variant="danger-soft" onClick={() => setConfirming(true)}>
          Remove {name}
        </Button>
      )}
    </section>
  )
}
