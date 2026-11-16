import { Navigate } from 'react-router'
import { ImageUpload } from '@/components/image-upload'
import { QueryState } from '@/components/query-state'
import { BackLink } from '@/components/ui/back-link'
import { Skeleton } from '@/components/ui/skeleton'
import { paths } from '@/config/paths'
import { LogoutButton } from '@/features/auth/components/logout-button'
import { NotificationsToggle } from '@/features/notifications/components/notifications-toggle'
import { useMe, useRemoveMyAvatar, useUploadMyAvatar } from '@/features/profile/api'
import { LocationMissingAlert } from '@/features/profile/components/location-missing-alert'
import { ProfileForm } from '@/features/profile/components/profile-form'
import { hasLocation } from '@/features/profile/schema'
import { isUnauthenticated } from '@/lib/api-client'

const LOCATION_SECTION_ID = 'location'

export default function ProfileRoute() {
  const me = useMe()
  const upload = useUploadMyAvatar()
  const removeAvatar = useRemoveMyAvatar()

  if (isUnauthenticated(me.error)) return <Navigate to={paths.login} replace />

  // Forms never stretch wider than max-w-app, on any screen.
  return (
    <div className="mx-auto flex w-full max-w-app flex-col gap-6">
      <header className="flex items-center gap-4">
        <BackLink to={paths.home} />
        <h1 className="font-display text-2xl font-extrabold md:text-3xl">Your profile</h1>
      </header>

      <QueryState
        query={me}
        what="your profile"
        placeholder={
          <>
            <Skeleton className="h-28" />
            <Skeleton className="h-96" />
          </>
        }
      >
        {(profile) => (
          <>
            {/* The photo saves as soon as it's picked, apart from the form below. */}
            <section className="rounded-3xl bg-surface p-4 shadow-card">
              <ImageUpload
                name={profile.name}
                avatarUrl={profile.avatar_url}
                onUpload={(file) => upload.trigger(file)}
                onRemove={() => removeAvatar.trigger()}
              >
                <p className="truncate font-display text-xl font-extrabold">{profile.name}</p>
                <p className="truncate text-helper text-text-muted">{profile.email}</p>
              </ImageUpload>
            </section>

            {/* From the saved profile, not the form: it goes away once a
                location is actually stored. */}
            {!hasLocation(profile) && <LocationMissingAlert targetId={LOCATION_SECTION_ID} />}

            <div className="rounded-3xl bg-surface p-5 shadow-card">
              <ProfileForm profile={profile} locationId={LOCATION_SECTION_ID} />
            </div>
          </>
        )}
      </QueryState>

      {/* Outside QueryState: neither needs the profile to load. */}
      <NotificationsToggle />
      <LogoutButton />
    </div>
  )
}
