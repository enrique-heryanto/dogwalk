import { useNavigate } from 'react-router'
import { BackLink } from '@/components/ui/back-link'
import { paths } from '@/config/paths'
import { useCreateDog } from '@/features/dogs/api'
import { DogForm } from '@/features/dogs/components/dog-form'

export default function NewDogRoute() {
  const { trigger } = useCreateDog()
  const navigate = useNavigate()

  // Forms never stretch wider than max-w-app, on any screen. A new dog lands
  // on its detail page; replace: so Back from there doesn't reopen a blank
  // form.
  return (
    <div className="mx-auto flex w-full max-w-app flex-col gap-6">
      <header className="flex items-center gap-4">
        <BackLink to={paths.dogs} />
        <h1 className="font-display text-2xl font-extrabold md:text-3xl">Add a dog</h1>
      </header>

      <div className="rounded-3xl bg-surface p-5 shadow-card">
        <DogForm
          submit={(body) => trigger(body)}
          submitLabel="Add dog"
          onSaved={(dog) => navigate(paths.dog(dog.id), { replace: true })}
        />
      </div>
    </div>
  )
}
