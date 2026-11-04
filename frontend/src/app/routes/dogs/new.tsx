import { useNavigate } from 'react-router'
import { BackLink } from '@/components/ui/back-link'
import { paths } from '@/config/paths'
import { DogForm } from '@/features/dogs/components/dog-form'

export default function NewDogRoute() {
  const navigate = useNavigate()

  // Forms never stretch wider than max-w-app, on any screen. Until the dog
  // profile page exists, a new dog lands back on the list. replace: so Back
  // from the list doesn't reopen a blank form.
  return (
    <div className="mx-auto flex w-full max-w-app flex-col gap-6">
      <header className="flex items-center gap-4">
        <BackLink to={paths.dogs} />
        <h1 className="font-display text-2xl font-extrabold md:text-3xl">Add a dog</h1>
      </header>

      <div className="rounded-3xl bg-surface p-5 shadow-card">
        <DogForm onCreated={() => navigate(paths.dogs, { replace: true })} />
      </div>
    </div>
  )
}
