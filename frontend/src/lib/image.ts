import { ApiError } from '@/lib/api-client'

// Thrown when the browser can't decode the picked file as an image (not an
// image at all, or a format this browser can't read, like HEIC outside
// Safari).
export class ImageReadError extends Error {
  constructor() {
    super("couldn't read the image")
    this.name = 'ImageReadError'
  }
}

// Scales a picked photo down to at most maxSide px on its long side and
// re-encodes it as JPEG, so a 12 MB phone photo uploads as a few hundred KB,
// well under the API's 5 MB limit. Re-encoding also drops EXIF metadata
// (GPS location included); createImageBitmap applies the EXIF rotation first,
// so the photo still comes out the right way up. The server still validates
// the result.
export async function shrinkImage(file: File, maxSide = 1024, quality = 0.85): Promise<File> {
  let bitmap: ImageBitmap
  try {
    bitmap = await createImageBitmap(file)
  } catch {
    throw new ImageReadError()
  }

  const scale = Math.min(1, maxSide / Math.max(bitmap.width, bitmap.height))
  const width = Math.round(bitmap.width * scale)
  const height = Math.round(bitmap.height * scale)

  const canvas = document.createElement('canvas')
  canvas.width = width
  canvas.height = height
  const ctx = canvas.getContext('2d')
  if (!ctx) throw new ImageReadError()
  // JPEG has no transparency: a transparent PNG would otherwise turn black.
  ctx.fillStyle = '#ffffff'
  ctx.fillRect(0, 0, width, height)
  ctx.drawImage(bitmap, 0, 0, width, height)
  bitmap.close()

  const blob = await new Promise<Blob | null>((resolve) =>
    canvas.toBlob(resolve, 'image/jpeg', quality),
  )
  if (!blob) throw new ImageReadError()
  return new File([blob], 'avatar.jpg', { type: 'image/jpeg' })
}

// The multipart body POST /me/avatar and POST /dogs/:id/avatar expect.
export function avatarFormData(file: File) {
  const form = new FormData()
  form.append('avatar', file)
  return form
}

// Copy for a photo the user can fix by picking another one, or undefined
// when the error isn't about the photo. Branches on the code, never the
// server's message.
export function photoErrorMessage(error: unknown) {
  if (error instanceof ImageReadError) return 'Choose a JPEG, PNG or WebP photo.'
  const code = error instanceof ApiError ? error.code : undefined
  switch (code) {
    case 'photo_unsupported_type':
      return 'Choose a JPEG, PNG or WebP photo.'
    case 'photo_too_large':
      return 'That photo is over 5 MB.'
    case 'photo_empty':
    case 'photo_required':
      return 'That photo is empty. Take another one.'
    default:
      return undefined
  }
}
