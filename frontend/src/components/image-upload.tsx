import { Camera, LoaderCircle } from 'lucide-react'
import { useRef, useState, type ReactNode } from 'react'
import { ApiError } from '@/lib/api-client'
import { genericErrorMessage } from '@/lib/form-errors'
import { ImageReadError, shrinkImage } from '@/lib/image'
import { UserAvatar } from './user-avatar'

type ImageUploadProps = {
  // For the initials when there's no photo.
  name: string
  avatarUrl: string | null
  // Uploads the (already shrunk) photo. Resolves once the new avatar_url is in
  // the caller's cache; rejects with the request's ApiError.
  onUpload: (file: File) => Promise<unknown>
  onRemove: () => Promise<unknown>
  // Shown beside the avatar, above the buttons.
  children?: ReactNode
}

type Busy = 'upload' | 'remove' | null

// An avatar the user can change: pick a photo and it's shrunk, previewed and
// uploaded right away (it's its own request, not part of any form's save).
// Used for the profile photo and for dog photos.
export function ImageUpload({ name, avatarUrl, onUpload, onRemove, children }: ImageUploadProps) {
  const inputRef = useRef<HTMLInputElement>(null)
  const [busy, setBusy] = useState<Busy>(null)
  const [preview, setPreview] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)

  const pick = () => inputRef.current?.click()

  async function upload(file: File) {
    setError(null)
    setBusy('upload')
    let objectUrl: string | null = null
    try {
      const shrunk = await shrinkImage(file)
      objectUrl = URL.createObjectURL(shrunk)
      setPreview(objectUrl)
      await onUpload(shrunk)
    } catch (err) {
      setError(photoErrorMessage(err))
    } finally {
      // Success: avatarUrl now points at the uploaded photo. Failure: back to
      // the previous one.
      setPreview(null)
      if (objectUrl) URL.revokeObjectURL(objectUrl)
      setBusy(null)
    }
  }

  async function remove() {
    setError(null)
    setBusy('remove')
    try {
      await onRemove()
    } catch (err) {
      setError(photoErrorMessage(err))
    } finally {
      setBusy(null)
    }
  }

  return (
    <div className="flex items-center gap-4">
      <div className="relative shrink-0">
        <UserAvatar name={name} avatarUrl={avatarUrl} previewSrc={preview ?? undefined} size="lg" />
        {busy && (
          <span
            aria-hidden="true"
            className="absolute inset-0 flex items-center justify-center rounded-full bg-scrim/45"
          >
            <LoaderCircle className="size-7 text-text-on-dark motion-safe:animate-spin" />
          </span>
        )}
        {/* A bigger pointer target on the photo itself. Hidden from assistive
            tech and the tab order: the text button below does the same. */}
        <button
          type="button"
          onClick={pick}
          disabled={busy !== null}
          aria-hidden="true"
          tabIndex={-1}
          className="absolute -right-1 -bottom-1 flex size-10 items-center justify-center rounded-full bg-primary text-text-on-dark shadow-card ring-3 ring-surface disabled:opacity-60"
        >
          <Camera className="size-5" />
        </button>
      </div>

      <div className="flex min-w-0 flex-1 flex-col">
        {children}
        <div className="-mx-2 flex flex-wrap items-center">
          <button
            type="button"
            onClick={pick}
            disabled={busy !== null}
            className="min-h-11 rounded-pill px-2 text-helper font-bold text-link hover:text-link-hover disabled:opacity-60"
          >
            {busy === 'upload' ? 'Uploading…' : avatarUrl ? 'Change photo' : 'Add photo'}
          </button>
          {avatarUrl && (
            <button
              type="button"
              onClick={() => void remove()}
              disabled={busy !== null}
              className="min-h-11 rounded-pill px-2 text-helper font-bold text-text-muted hover:text-text disabled:opacity-60"
            >
              {busy === 'remove' ? 'Removing…' : 'Remove photo'}
            </button>
          )}
        </div>
        {error && (
          <p role="alert" className="text-helper leading-tight text-error">
            {error}
          </p>
        )}
      </div>

      {/* image/*, not just the three accepted types: iOS hands over HEIC
          photos, which Safari can decode and shrinkImage turns into JPEG. */}
      <input
        ref={inputRef}
        type="file"
        accept="image/*"
        tabIndex={-1}
        className="hidden"
        onChange={(e) => {
          const file = e.target.files?.[0]
          // Cleared so picking the same file again still fires onChange.
          e.target.value = ''
          if (file) void upload(file)
        }}
      />
    </div>
  )
}

// Never the server's message; the code decides. The avatar 422s carry no
// details, so these never map to a form field.
function photoErrorMessage(error: unknown) {
  if (error instanceof ImageReadError) return 'Choose a JPEG, PNG or WebP image.'
  if (!(error instanceof ApiError)) return "Couldn't update the photo. Please try again."
  switch (error.code) {
    case 'avatar_unsupported_type':
      return 'Choose a JPEG, PNG or WebP image.'
    case 'avatar_too_large':
      return 'That photo is over 5 MB.'
    case 'avatar_empty':
    case 'avatar_required':
      return 'That file is empty. Choose another photo.'
    case 'network_error':
      return genericErrorMessage(error)
  }
  if (error.status === 401) return 'Your session has expired. Log in again.'
  return "Couldn't update the photo. Please try again."
}
