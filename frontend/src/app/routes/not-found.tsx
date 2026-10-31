import { Link } from 'react-router'
import { paths } from '@/config/paths'

export default function NotFoundRoute() {
  return (
    <main className="mx-auto max-w-sm p-4">
      <h1 className="text-xl font-semibold">Page not found</h1>
      <Link to={paths.home} className="underline">
        Back to home
      </Link>
    </main>
  )
}
