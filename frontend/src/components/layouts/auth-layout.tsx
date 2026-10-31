import type { ReactNode } from 'react'
import { BrandMark } from '@/components/brand-mark'

// Phones and tablets get the page as designed, full width. From lg up, a photo
// panel takes the left half and the page sits in the right half, so the form
// keeps its phone-width column instead of floating in empty space.
export function AuthLayout({ children }: { children: ReactNode }) {
  return (
    <div className="min-h-dvh lg:grid lg:grid-cols-2">
      <aside className="sticky top-0 hidden h-dvh overflow-hidden bg-mahogany text-text-on-dark lg:block">
        {/* Photo goes here once the asset exists: <img className="absolute inset-0 size-full object-cover" alt="" />. */}
        <div
          aria-hidden="true"
          className="absolute inset-x-0 top-0 h-[150px] bg-linear-to-b from-scrim/55 to-scrim/0"
        />
        <div
          aria-hidden="true"
          className="absolute inset-x-0 bottom-0 h-[440px] bg-linear-to-b from-scrim-mid/0 via-scrim-mid/70 via-40% to-scrim/94"
        />
        <div className="relative flex h-full flex-col justify-between p-12">
          <BrandMark />
          <p className="max-w-md font-display text-hero font-extrabold">Walks they’ll wag about.</p>
        </div>
      </aside>
      <div className="flex min-h-dvh flex-col">{children}</div>
    </div>
  )
}
