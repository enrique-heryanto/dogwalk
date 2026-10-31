import { CircleAlert } from 'lucide-react'

// Form-level error (wrong credentials, network failure), shown above the
// submit button. Field errors go on the field instead.
export function FormAlert({ message }: { message: string }) {
  return (
    <div role="alert" className="flex gap-2.5 rounded-input bg-error-bg px-4 py-3 text-sm text-error">
      <CircleAlert size={18} className="mt-px shrink-0" aria-hidden="true" />
      <p>{message}</p>
    </div>
  )
}
