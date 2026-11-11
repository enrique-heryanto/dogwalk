import { CircleAlert } from 'lucide-react'
import type { ReactNode } from 'react'

// Form-level error (wrong credentials, network failure), shown above the
// submit button. Field errors go on the field instead. action: a way out
// under the message, e.g. a link to where the problem can be fixed.
export function FormAlert({ message, action }: { message: string; action?: ReactNode }) {
  return (
    <div role="alert" className="flex gap-2.5 rounded-input bg-error-bg px-4 py-3 text-sm text-error">
      <CircleAlert size={18} className="mt-px shrink-0" aria-hidden="true" />
      <div className="flex flex-col gap-1">
        <p>{message}</p>
        {action}
      </div>
    </div>
  )
}
