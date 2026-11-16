import { api } from '@/lib/api-client'
import type { VapidPublicKey } from '@/types/api'

// Web Push for this browser (docs/api-contract.md §14). Shared because the
// notifications toggle subscribes, logout unsubscribes, and the signed-in
// shell re-registers on load.

// No PushManager on iOS Safari unless the app is added to the Home Screen.
export const pushSupported = () =>
  'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window

export async function currentPushSubscription(): Promise<PushSubscription | null> {
  if (!pushSupported()) return null
  const registration = await navigator.serviceWorker.getRegistration()
  return (await registration?.pushManager.getSubscription()) ?? null
}

// Must start from a user gesture: browsers block permission prompts otherwise.
// Returns false when the user doesn't grant permission.
export async function subscribeToPush(): Promise<boolean> {
  if ((await Notification.requestPermission()) !== 'granted') return false

  await navigator.serviceWorker.register('/sw.js')
  // subscribe() needs an active worker; register() can resolve before that.
  const registration = await navigator.serviceWorker.ready
  const subscription =
    (await registration.pushManager.getSubscription()) ??
    (await registration.pushManager.subscribe({
      userVisibleOnly: true,
      applicationServerKey: base64UrlToBytes(
        (await api.get<VapidPublicKey>('/push/vapid-public-key')).public_key,
      ),
    }))

  try {
    await api.post<void>('/push-subscriptions', subscription.toJSON())
  } catch (err) {
    // Don't leave a browser subscription the server doesn't know about.
    await subscription.unsubscribe()
    throw err
  }
  return true
}

// Server row first, while the session cookie is still valid. The local
// unsubscribe kills the endpoint even if that request fails: the next send to
// it gets a 410 and the server drops the row.
export async function unsubscribeFromPush(): Promise<void> {
  const subscription = await currentPushSubscription()
  if (!subscription) return
  await api.delete<void>('/push-subscriptions', { endpoint: subscription.endpoint }).catch(() => {})
  await subscription.unsubscribe()
}

// Browsers can rotate a subscription, and a logout whose cleanup failed leaves
// one behind; re-registering (an idempotent upsert) puts this browser back
// under the signed-in user.
export async function syncPushSubscription(): Promise<void> {
  if (!pushSupported() || Notification.permission !== 'granted') return
  const subscription = await currentPushSubscription()
  if (subscription) await api.post<void>('/push-subscriptions', subscription.toJSON())
}

function base64UrlToBytes(value: string): Uint8Array<ArrayBuffer> {
  const base64 = value.replace(/-/g, '+').replace(/_/g, '/')
  return Uint8Array.from(atob(base64), (c) => c.charCodeAt(0))
}
