import { Link } from 'react-router'
import { paths } from '@/config/paths'

export default function LoginRoute() {
  return (
    <main className="mx-auto max-w-sm p-4">
      <h1 className="text-xl font-semibold">Log in</h1>
      <Link to={paths.register} className="underline">
        Create an account
      </Link>
    </main>
  )
}
