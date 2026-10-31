import { zodResolver } from '@hookform/resolvers/zod'
import { useForm } from 'react-hook-form'
import { Link, useNavigate } from 'react-router'
import { Button } from '@/components/ui/button'
import { FormAlert } from '@/components/ui/form-alert'
import { PasswordField } from '@/components/ui/password-field'
import { TextField } from '@/components/ui/text-field'
import { paths } from '@/config/paths'
import { ApiError } from '@/lib/api-client'
import { genericErrorMessage, useFieldErrors } from '@/lib/form-errors'
import { useLogin } from '../api'
import { loginSchema } from '../schemas'

export function LoginForm() {
  const navigate = useNavigate()
  const { trigger } = useLogin()
  const form = useForm({
    resolver: zodResolver(loginSchema),
    defaultValues: { email: '', password: '' },
    mode: 'onTouched',
  })
  const { register, handleSubmit, setError, formState } = form
  const { errorFor, handleServerError } = useFieldErrors(form)

  const onSubmit = handleSubmit(async (values) => {
    try {
      await trigger(values)
      navigate(paths.home, { replace: true })
    } catch (error) {
      if (handleServerError(error)) return
      // Same message for an unknown email and a wrong password, as the API intends.
      const message =
        error instanceof ApiError && error.code === 'invalid_credentials'
          ? 'Incorrect email or password.'
          : genericErrorMessage(error)
      setError('root.server', { message })
    }
  })

  return (
    // On phones, flex-1 + mt-auto pin the button to the bottom of the sheet (as
    // designed); from md up it stays right under the fields.
    <form noValidate onSubmit={onSubmit} className="flex flex-1 flex-col gap-6 md:flex-none">
      <div className="flex flex-col gap-4">
        <TextField
          label="Email"
          type="email"
          autoComplete="email"
          inputMode="email"
          placeholder="you@example.com"
          error={errorFor('email')}
          {...register('email')}
        />
        <PasswordField
          label="Password"
          autoComplete="current-password"
          placeholder="Your password"
          error={errorFor('password')}
          {...register('password')}
        />
      </div>

      <div className="mt-auto flex flex-col gap-4.5 md:mt-2">
        {formState.errors.root?.server?.message && (
          <FormAlert message={formState.errors.root.server.message} />
        )}
        <Button type="submit" loading={formState.isSubmitting}>
          Log in
        </Button>
        <p className="text-center text-footer text-text-label">
          New here?{' '}
          <Link to={paths.register} className="font-bold text-link underline hover:text-link-hover">
            Create an account
          </Link>
        </p>
      </div>
    </form>
  )
}
