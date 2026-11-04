import { useState } from 'react'
import { useNavigate } from 'react-router'
import { SwitchField } from '@/components/ui/switch-field'
import { paths } from '@/config/paths'
import { isUnauthenticated } from '@/lib/api-client'
import { genericErrorMessage } from '@/lib/form-errors'
import type { WalkerProfile } from '@/types/api'
import { useSetAcceptingBookings } from '../api'

// The walker's on/off switch, apart from the profile form: it saves as soon
// as it's flipped. Only for an existing profile; a new one starts accepting.
export function AcceptingToggle({ profile }: { profile: WalkerProfile }) {
  const setAccepting = useSetAcceptingBookings()
  const [saving, setSaving] = useState(false)
  const navigate = useNavigate()
  const [error, setError] = useState<string>()
  const accepting = profile.accepting_bookings

  // The switch shows the cached profile, which flips optimistically and
  // flips back if this fails.
  const onChange = async (next: boolean) => {
    setError(undefined)
    setSaving(true)
    try {
      await setAccepting(next)
    } catch (err) {
      if (isUnauthenticated(err)) {
        navigate(paths.login, { replace: true })
        return
      }
      setError(genericErrorMessage(err))
    } finally {
      setSaving(false)
    }
  }

  return (
    <section className="flex flex-col gap-3 rounded-3xl bg-surface p-5 shadow-card">
      <p className="flex items-center gap-2 font-display text-lg font-extrabold">
        <span
          aria-hidden="true"
          className={`size-2.5 rounded-full ${accepting ? 'bg-primary' : 'bg-text-placeholder'}`}
        />
        {accepting ? 'Accepting bookings' : 'Bookings paused'}
      </p>
      <SwitchField
        label="Open to new bookings"
        description="On: owners can book you. Off: you're hidden from new requests; bookings you already have are kept."
        checked={accepting}
        // One request at a time, so a quick double flip can't land out of order.
        disabled={saving}
        onChange={(e) => void onChange(e.target.checked)}
      />
      {error && (
        <p role="alert" className="text-helper leading-tight text-error">
          {error}
        </p>
      )}
    </section>
  )
}
