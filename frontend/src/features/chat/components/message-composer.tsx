import { ImagePlus, SendHorizontal, X } from 'lucide-react'
import { type FormEvent, useRef, useState } from 'react'
import { Button } from '@/components/ui/button'
import { FormAlert } from '@/components/ui/form-alert'
import { genericErrorMessage } from '@/lib/form-errors'
import { photoErrorMessage, shrinkImage } from '@/lib/image'
import type { Message } from '@/types/api'
import { sendErrorMessage, useSendMessage } from '../api'

// The thread's send box: text, one photo, or both. Plain state rather than a
// form library: there's one free-text field and nothing to validate per
// field (the server's 2000-character cap is mirrored by maxLength). The page
// pins it to the bottom of the screen.
export function MessageComposer({
  bookingId,
  onSent,
}: {
  bookingId: number
  onSent: (message: Message) => void
}) {
  const send = useSendMessage(bookingId)
  const [body, setBody] = useState('')
  const [photo, setPhoto] = useState<{ file: File; preview: string } | null>(null)
  const [preparing, setPreparing] = useState(false)
  const [error, setError] = useState<string>()
  const inputRef = useRef<HTMLInputElement>(null)

  const canSend = body.trim() !== '' || photo !== null

  function clearPhoto() {
    if (photo) URL.revokeObjectURL(photo.preview)
    setPhoto(null)
  }

  async function pick(file: File) {
    setError(undefined)
    setPreparing(true)
    try {
      const shrunk = await shrinkImage(file)
      clearPhoto()
      setPhoto({ file: shrunk, preview: URL.createObjectURL(shrunk) })
    } catch (err) {
      setError(photoErrorMessage(err) ?? genericErrorMessage(err))
    } finally {
      setPreparing(false)
    }
  }

  async function submit(e?: FormEvent) {
    e?.preventDefault()
    if (!canSend || send.isMutating) return
    setError(undefined)
    try {
      const message = await send.trigger({ body, photo: photo?.file ?? null })
      setBody('')
      clearPhoto()
      onSent(message)
    } catch (err) {
      // Kept as typed, so nothing is lost; the user can retry.
      setError(sendErrorMessage(err))
    }
  }

  return (
    <form
      onSubmit={(e) => void submit(e)}
      className="flex flex-col gap-2 rounded-3xl bg-surface p-2 shadow-card"
    >
      {error && <FormAlert message={error} />}
      {photo && (
        <div className="relative self-start">
          <img src={photo.preview} alt="Photo to send" className="size-20 rounded-2xl object-cover" />
          <button
            type="button"
            aria-label="Remove photo"
            disabled={send.isMutating}
            onClick={clearPhoto}
            className="absolute -top-2 -right-2 flex size-7 items-center justify-center rounded-full bg-surface-muted text-on-cream-button shadow-card"
          >
            <X className="size-4" aria-hidden="true" />
          </button>
        </div>
      )}
      <div className="flex items-end gap-2">
        <Button
          type="button"
          variant="secondary"
          size="icon"
          aria-label="Add photo"
          loading={preparing}
          disabled={send.isMutating}
          onClick={() => inputRef.current?.click()}
        >
          {!preparing && <ImagePlus className="size-6" aria-hidden="true" />}
        </Button>
        <textarea
          aria-label="Message"
          placeholder="Message"
          rows={1}
          maxLength={2000}
          // Locked while sending: success clears the box, which would also
          // wipe anything typed in the meantime.
          readOnly={send.isMutating}
          value={body}
          onChange={(e) => setBody(e.target.value)}
          onKeyDown={(e) => {
            // Enter sends; Shift+Enter (or Enter mid-IME composition) doesn't.
            if (e.key === 'Enter' && !e.shiftKey && !e.nativeEvent.isComposing) {
              e.preventDefault()
              void submit()
            }
          }}
          className="field-sizing-content max-h-32 min-h-icon-button min-w-0 flex-1 resize-none rounded-input bg-canvas px-4 py-2 text-base text-text placeholder:text-text-placeholder focus:shadow-focus focus:outline-none"
        />
        <Button
          type="submit"
          size="icon"
          aria-label="Send"
          loading={send.isMutating}
          disabled={!canSend}
        >
          {!send.isMutating && <SendHorizontal className="size-6" aria-hidden="true" />}
        </Button>
      </div>
      {/* image/*, not just the accepted types: shrinkImage turns HEIC and the
          like into JPEG. */}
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
          if (file) void pick(file)
        }}
      />
    </form>
  )
}
