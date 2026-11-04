import { Navigate, useNavigate } from 'react-router'
import { QueryState } from '@/components/query-state'
import { BackLink } from '@/components/ui/back-link'
import { Skeleton } from '@/components/ui/skeleton'
import { paths } from '@/config/paths'
import { useMe } from '@/features/profile/api'
import {
  useCreateWalkerProfile,
  useUpdateWalkerProfile,
  useWalkerProfile,
} from '@/features/walker-profile/api'
import { AcceptingToggle } from '@/features/walker-profile/components/accepting-toggle'
import { LocationRequiredCard } from '@/features/walker-profile/components/location-required-card'
import { WalkerProfileForm } from '@/features/walker-profile/components/walker-profile-form'
import { isUnauthenticated } from '@/lib/api-client'

const formPlaceholder = <Skeleton className="h-[40rem]" />

// Creates the caller's walker profile when they have none ("Become a
// walker"), otherwise edits it. Either way, saving goes back home, where the
// walker tile shows the result.
export default function WalkerSetupRoute() {
  const walkerProfile = useWalkerProfile()
  const me = useMe()
  const create = useCreateWalkerProfile()
  const update = useUpdateWalkerProfile()
  const navigate = useNavigate()

  if ([walkerProfile, me].some((q) => isUnauthenticated(q.error))) {
    return <Navigate to={paths.login} replace />
  }

  // replace: Back from home shouldn't reopen the form.
  const onSaved = () => navigate(paths.home, { replace: true })

  // Forms never stretch wider than max-w-app, on any screen.
  return (
    <div className="mx-auto flex w-full max-w-app flex-col gap-6">
      <header className="flex items-center gap-4">
        <BackLink to={paths.home} />
        <h1 className="font-display text-2xl font-extrabold md:text-3xl">
          {walkerProfile.data === null ? 'Become a walker' : 'Walker profile'}
        </h1>
      </header>

      {/* data is null (not undefined) for "no walker profile yet": create mode. */}
      <QueryState query={walkerProfile} what="your walker profile" placeholder={formPlaceholder}>
        {(profile) =>
          profile ? (
            <>
              {/* Saves on its own as soon as it's flipped, apart from the
                  form's Save changes. */}
              <AcceptingToggle profile={profile} />
              <div className="rounded-3xl bg-surface p-5 shadow-card">
                <WalkerProfileForm
                  profile={profile}
                  submit={(body) => update.trigger(body)}
                  submitLabel="Save changes"
                  onSaved={onSaved}
                />
              </div>
            </>
          ) : (
            <>
              <p className="text-text-muted">
                Earn by walking dogs near you. Owners only find you for dogs that match what you
                pick here, and you can change it any time.
              </p>
              {/* The service area is centred on the profile's location, so
                  creating needs one (the API refuses otherwise). */}
              <QueryState query={me} what="your profile" placeholder={formPlaceholder}>
                {(user) =>
                  user.address === null ? (
                    <LocationRequiredCard />
                  ) : (
                    <div className="rounded-3xl bg-surface p-5 shadow-card">
                      <WalkerProfileForm
                        submit={(body) => create.trigger(body)}
                        submitLabel="Become a walker"
                        onSaved={onSaved}
                      />
                    </div>
                  )
                }
              </QueryState>
            </>
          )
        }
      </QueryState>
    </div>
  )
}
