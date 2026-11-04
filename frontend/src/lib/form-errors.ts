import { useMemo, useRef, useState } from 'react'
import {
  get,
  useWatch,
  type FieldError,
  type FieldPath,
  type FieldValues,
  type UseFormReturn,
} from 'react-hook-form'
import { ApiError } from './api-client'

// Copy for a 422 validation_failed response's per-field codes. Forms validate
// client-side first, so these only show when the server's rules are stricter
// than the form's.
const fieldMessages: Record<string, (param?: string) => string> = {
  required: () => 'This field is required',
  email: () => 'Enter a valid email',
  min: (param) => `Must be at least ${param}`,
  max: (param) => `Must be at most ${param}`,
  eqfield: () => "Doesn't match",
  oneof: () => 'Choose one of the options',
  unique: () => 'Pick each option only once',
}

type ServerFieldError = {
  message: string
  // The field's value when the server rejected it.
  value: unknown
}

// Domain error codes a form shows on a specific field instead of as a
// form-level error, e.g. { email_taken: { field: 'email', message: '…' } }.
export type CodeFieldErrors<T extends FieldValues> = Partial<
  Record<string, { field: FieldPath<T>; message: string }>
>

// Decides which error, if any, each field shows. Errors come from two places:
//
// - The client schema only mirrors the server's rules, to save a round trip.
//   Its errors show once the field is touched (focused, then left) or after a
//   submit attempt, so nobody is told "required" before they've had a chance
//   to type.
// - The server is the authority. Its field errors are tied to the value it
//   rejected: they show whenever the field holds that value, whatever the
//   client schema thinks of it, and win over client errors. Editing the field
//   hides it (the server hasn't judged the new value); changing it back brings
//   it back. Client re-validation can't clear them, which is why they're kept
//   here rather than in react-hook-form's own errors.
//
// A server error only lands on a field the form actually shows an error for,
// i.e. one it calls errorFor() with (an error on accepted_sizes.1 lands on
// accepted_sizes if that's what the form shows). One the form has nowhere to
// show (a field it sends but doesn't render, or renders without an error
// slot) makes handleServerError return false, so the caller adds the
// form-level error instead of the error silently disappearing.
//
// Use with useForm({ mode: 'onTouched' }) so client errors exist from the
// first blur.
export function useFieldErrors<T extends FieldValues, C, O>(form: UseFormReturn<T, C, O>) {
  const [serverErrors, setServerErrors] = useState<Partial<Record<string, ServerFieldError>>>({})
  // Re-render on edits only to fields holding a server error, since only
  // their errors depend on the current value. With none (the usual case) this
  // watches nothing, so typing doesn't re-render the form. Memoized: a new
  // array every render would make useWatch resubscribe every render.
  const watched = useMemo(() => Object.keys(serverErrors) as FieldPath<T>[], [serverErrors])
  useWatch({ control: form.control, name: watched })
  const { errors, touchedFields, isSubmitted } = form.formState
  // Every field name errorFor has been asked about: the fields this form has
  // a place to show an error on.
  const shown = useRef(new Set<string>())

  function errorFor(name: FieldPath<T>): string | undefined {
    shown.current.add(name)
    const server = serverErrors[name]
    if (server && Object.is(form.getValues(name), server.value)) return server.message
    if (!get(touchedFields, name) && !isSubmitted) return undefined
    return (get(errors, name) as FieldError | undefined)?.message
  }

  // The field that shows an error reported for `path`: the path itself, or
  // its closest ancestor the form shows errors on (accepted_sizes.1 →
  // accepted_sizes). undefined when the form shows none of them.
  function shownFieldFor(path: string): string | undefined {
    const parts = path.split('.')
    for (let i = parts.length; i > 0; i--) {
      const candidate = parts.slice(0, i).join('.')
      if (shown.current.has(candidate)) return candidate
    }
    return undefined
  }

  // Records the field errors from a failed submit's response: a 422's
  // per-field details, plus any domain codes the form maps to a field. Each
  // server response replaces the previous one's field errors; a network
  // failure (no response) keeps them.
  //
  // Returns true only when every error in the response is shown on a field.
  // false means the caller must show a form-level error: the response had no
  // field errors, or some named a field the form doesn't show (those still
  // shown on fields stay up alongside it).
  function handleServerError(error: unknown, codeFields: CodeFieldErrors<T> = {}): boolean {
    if (!(error instanceof ApiError) || error.code === 'network_error') return false

    const next: Record<string, ServerFieldError> = {}
    const unshown: string[] = []
    const record = (path: string, message: string) => {
      const field = shownFieldFor(path)
      if (field === undefined) {
        unshown.push(path)
        return
      }
      // Several errors under one shown field (two bad list items): the first
      // one wins.
      next[field] ??= { message, value: form.getValues(field as FieldPath<T>) }
    }
    for (const detail of error.details ?? []) {
      // API field names are the forms' field names; only list indexes differ
      // (accepted_sizes[1] → accepted_sizes.1).
      const path = detail.field.replace(/\[(\d+)\]/g, '.$1')
      record(path, fieldMessages[detail.code]?.(detail.param) ?? 'Invalid value')
    }
    const mapped = codeFields[error.code]
    if (mapped) record(mapped.field, mapped.message)

    if (unshown.length > 0) {
      // A form/server mismatch the user can't fix: say so to the developer.
      console.warn(
        `${error.code}: the form shows no error for ${unshown.join(', ')}; showing a form-level error instead`,
      )
    }

    setServerErrors(next)
    const first = Object.keys(next)[0]
    if (first) form.setFocus(first as FieldPath<T>)
    return first !== undefined && unshown.length === 0
  }

  return { errorFor, handleServerError }
}

// Fallback form-level message for errors a form has no specific copy for.
export function genericErrorMessage(error: unknown) {
  if (error instanceof ApiError && error.code === 'network_error') {
    return "Couldn't reach the server. Check your connection and try again."
  }
  return 'Something went wrong. Please try again.'
}
