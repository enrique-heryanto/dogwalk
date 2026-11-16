import { RotateCw, Unplug } from 'lucide-react'
import { useEffect } from 'react'
import { isRouteErrorResponse, useRouteError } from 'react-router'
import { Button, ButtonLink } from '@/components/ui/button'
import { Highlight } from '@/components/ui/highlight'
import { paths } from '@/config/paths'

// The root ErrorBoundary: anything a page throws while rendering or loading
// lands here, in place of React Router's developer page. Imported statically,
// not lazy(), so it still renders when it was a chunk that failed to load.
// Laid out like not-found.tsx, outside the AppShell on its canvas bg.
export function RouteError() {
  const error = useRouteError()
  useEffect(() => console.error(error), [error])

  // Shown so a report can say what broke; client-side messages carry nothing
  // secret.
  const detail = isRouteErrorResponse(error)
    ? `${error.status} ${error.statusText}`
    : error instanceof Error
      ? error.message
      : String(error)

  return (
    <main
      data-canvas
      className="mx-auto flex min-h-dvh max-w-app flex-col items-center justify-center px-page-x pt-[calc(--spacing(10)+env(safe-area-inset-top))] pb-[calc(--spacing(10)+env(safe-area-inset-bottom))] text-center"
    >
      <span
        aria-hidden="true"
        className="flex size-28 -rotate-12 items-center justify-center rounded-full bg-apricot-soft text-primary md:size-36"
      >
        <Unplug className="size-14 md:size-18" strokeWidth={2.2} />
      </span>

      <h1 className="mt-10 font-display text-title font-extrabold">
        Our leash got <Highlight>tangled</Highlight>.
      </h1>
      <p className="mt-5 text-text-muted">
        Something broke on our end, not yours. Try again, and if it keeps happening, head back home.
      </p>
      {detail && (
        <code className="mt-3 max-w-full rounded-lg bg-surface-muted px-2.5 py-1 font-mono text-helper break-all text-text-label">
          {detail}
        </code>
      )}

      <div className="mt-9 flex w-full flex-col gap-3">
        <Button onClick={() => window.location.reload()}>
          <RotateCw className="size-5" aria-hidden="true" />
          Try again
        </Button>
        {/* reloadDocument: a full load also clears whatever state broke the
            page. */}
        <ButtonLink to={paths.home} variant="secondary" reloadDocument>
          Back to home
        </ButtonLink>
      </div>
    </main>
  )
}
