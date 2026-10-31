import { Link } from 'react-router'
import { paths } from '@/config/paths'

export default function RegisterRoute() {
  return (
    <main className="mx-auto max-w-sm p-4">
      <h1 className="text-xl font-semibold">Register</h1>
      <Link to={paths.login} className="underline">
        Already have an account? Log in
      </Link>
    </main>
  )
}
