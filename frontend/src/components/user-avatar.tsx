import { assetUrl } from '@/utils/format'

const sizes = {
  sm: 'size-10 text-sm',
  md: 'size-12 text-base',
  lg: 'size-20 text-2xl',
}

type UserAvatarProps = {
  name: string
  // As the API sends it (relative to the API host), or null.
  avatarUrl: string | null
  // A local image (blob: URL) shown instead, e.g. while it uploads.
  previewSrc?: string
  size?: keyof typeof sizes
  className?: string
}

// Round avatar for a person or a dog: the uploaded photo, else their
// initials. Decorative, since the name is always shown next to it.
export function UserAvatar({
  name,
  avatarUrl,
  previewSrc,
  size = 'md',
  className,
}: UserAvatarProps) {
  const src = previewSrc ?? assetUrl(avatarUrl)
  const initials = name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((w) => w[0]!.toUpperCase())
    .join('')

  return (
    <span
      aria-hidden="true"
      className={`flex shrink-0 items-center justify-center overflow-hidden rounded-full bg-apricot-soft font-bold text-primary ${sizes[size]} ${className ?? ''}`}
    >
      {src ? <img src={src} alt="" className="size-full object-cover" /> : initials}
    </span>
  )
}
