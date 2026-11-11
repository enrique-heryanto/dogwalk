import { LogOut } from 'lucide-react'
import { useNavigate } from 'react-router'
import { Button } from '@/components/ui/button'
import { FormAlert } from '@/components/ui/form-alert'
import { paths } from '@/config/paths'
import { genericErrorMessage } from '@/lib/form-errors'
import { useLogout } from '../api'

// Signs out and goes to login. On failure the cookie is still set, so it
// stays put and says so rather than pretending the session ended.
export function LogoutButton() {
  const navigate = useNavigate()
  const logout = useLogout()

  async function signOut() {
    try {
      await logout.trigger()
      navigate(paths.login, { replace: true })
    } catch {
      // Shown from logout.error below.
    }
  }

  return (
    <div className="flex flex-col gap-3">
      {logout.error && <FormAlert message={genericErrorMessage(logout.error)} />}
      <Button
        type="button"
        variant="secondary"
        loading={logout.isMutating}
        onClick={() => void signOut()}
      >
        {!logout.isMutating && <LogOut size={18} aria-hidden="true" />}
        Log out
      </Button>
    </div>
  )
}
