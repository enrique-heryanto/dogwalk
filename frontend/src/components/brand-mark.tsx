import { PawPrint } from 'lucide-react'
import { appName } from '@/config/app'

// Logo badge + app name, for dark backgrounds. The paw badge is a placeholder
// until the real logo exists.
export function BrandMark() {
  return (
    <div className="flex items-center gap-2.5 text-text-on-dark">
      <div className="flex size-10 items-center justify-center rounded-full bg-primary ring-3 ring-surface/90">
        <PawPrint size={22} strokeWidth={1.8} aria-hidden="true" />
      </div>
      <span className="font-display text-brand font-extrabold">{appName}</span>
    </div>
  )
}
