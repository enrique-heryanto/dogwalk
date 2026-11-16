import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router'
import { SwitchField } from '@/components/ui/switch-field'
import { paths } from '@/config/paths'
import { isUnauthenticated } from '@/lib/api-client'
import { genericErrorMessage } from '@/lib/form-errors'
import {
  currentPushSubscription,
  pushSupported,
  subscribeToPush,
  unsubscribeFromPush,
} from '@/lib/push'

type Status = 'loading' | 'unsupported' | 'blocked' | 'off' | 'on'

const descriptions: Record<Status, string> = {
  loading: 'Booking updates and chat messages, even with the app closed.',
  off: 'Booking updates and chat messages, even with the app closed.',
  on: 'This browser gets booking updates and chat messages, even with the app closed.',
  blocked: 'Notifications are blocked for this site. Allow them in your browser settings, then reload.',
  unsupported:
    "This browser can't get notifications. On iPhone or iPad, add the app to your Home Screen and open it from there.",
}

// Per browser, not per account: each device opts in on its own, and logging
// out turns it off on that device.
export function NotificationsToggle() {
  const [status, setStatus] = useState<Status>(() => {
    if (!pushSupported()) return 'unsupported'
    return Notification.permission === 'denied' ? 'blocked' : 'loading'
  })
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState<string>()
  const navigate = useNavigate()

  useEffect(() => {
    if (status !== 'loading') return
    void currentPushSubscription().then((s) => setStatus(s ? 'on' : 'off'))
  }, [status])

  const onChange = async (next: boolean) => {
    setError(undefined)
    setSaving(true)
    try {
      if (!next) {
        await unsubscribeFromPush()
        setStatus('off')
      } else if (await subscribeToPush()) {
        setStatus('on')
      } else {
        // Dismissing the prompt leaves it 'default': they can try again.
        setStatus(Notification.permission === 'denied' ? 'blocked' : 'off')
      }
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
      <SwitchField
        label="Notifications"
        description={descriptions[status]}
        checked={status === 'on'}
        // One request at a time, so a quick double flip can't land out of order.
        disabled={saving || status === 'loading' || status === 'unsupported' || status === 'blocked'}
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
