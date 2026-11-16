// Web Push service worker (backend internal/notification). Plain JS outside
// the Vite build; nginx serves it with no-cache, so an edited worker is
// picked up on the next visit.
//
// Payload (docs/api-contract.md §14): { title, body, url, tag }.

self.addEventListener('push', (event) => {
  const msg = event.data ? event.data.json() : {}
  event.waitUntil(
    (async () => {
      const tabs = await self.clients.matchAll({ type: 'window', includeUncontrolled: true })
      // A focused tab already shows the change live (SSE), so stay quiet there.
      // Only Chromium and Firefox allow a push that shows nothing; Safari (and
      // every iOS browser, all WebKit) revokes the subscription for it.
      if (tabs.some((t) => t.focused) && /Chrome|Firefox/.test(navigator.userAgent)) return
      await self.registration.showNotification(msg.title ?? 'Dogwalk', {
        body: msg.body,
        tag: msg.tag,
        data: { url: msg.url },
        icon: '/favicon.svg',
      })
    })(),
  )
})

self.addEventListener('notificationclick', (event) => {
  event.notification.close()
  // Same-origin paths only, so a payload can never send the user elsewhere.
  const target = new URL(event.notification.data?.url ?? '/', self.location.origin)
  const url = target.origin === self.location.origin ? target.href : self.location.origin + '/'
  event.waitUntil(
    (async () => {
      const tabs = await self.clients.matchAll({ type: 'window', includeUncontrolled: true })
      const open = tabs.find((t) => t.url === url)
      if (open) return open.focus()
      return self.clients.openWindow(url)
    })(),
  )
})
