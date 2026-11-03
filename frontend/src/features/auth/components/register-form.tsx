import { zodResolver } from '@hookform/resolvers/zod'
import { useForm } from 'react-hook-form'
import { Link, useNavigate } from 'react-router'
import { Button } from '@/components/ui/button'
import { FormAlert } from '@/components/ui/form-alert'
import { PasswordField } from '@/components/ui/password-field'
import { PhoneField } from '@/components/ui/phone-field'
import { TextField } from '@/components/ui/text-field'
import { phoneCountryCode } from '@/config/app'
import { paths } from '@/config/paths'
import { genericErrorMessage, useFieldErrors } from '@/lib/form-errors'
import { toFullPhone } from '@/lib/phone'
import { useRegister } from '../api'
import { registerSchema } from '../schemas'

export function RegisterForm() {
  const navigate = useNavigate()
  const { trigger } = useRegister()
  const form = useForm({
    resolver: zodResolver(registerSchema),
    defaultValues: { name: '', email: '', phone: '', password: '', password_confirmation: '' },
    mode: 'onTouched',
  })
  const { register, handleSubmit, setError, formState } = form
  const { errorFor, handleServerError } = useFieldErrors(form)

  const onSubmit = handleSubmit(async (values) => {
    try {
      await trigger({ ...values, phone: toFullPhone(values.phone) })
      // Registering also logs in (the server sets the cookie).
      navigate(paths.home, { replace: true })
    } catch (error) {
      const handled = handleServerError(error, {
        email_taken: { field: 'email', message: 'An account with this email already exists.' },
      })
      if (handled) return
      setError('root.server', { message: genericErrorMessage(error) })
    }
  })

  return (
    <form noValidate onSubmit={onSubmit} className="flex flex-col gap-6">
      <div className="flex flex-col gap-4">
        <TextField
          label="Full name"
          autoComplete="name"
          placeholder="e.g. Budi Santoso"
          error={errorFor('name')}
          {...register('name')}
        />
        <TextField
          label="Email"
          type="email"
          autoComplete="email"
          inputMode="email"
          placeholder="you@example.com"
          error={errorFor('email')}
          {...register('email')}
        />
        <PhoneField
          label="Phone number"
          countryCode={phoneCountryCode}
          autoComplete="tel-national"
          inputMode="tel"
          placeholder="812 3456 7890"
          error={errorFor('phone')}
          {...register('phone')}
        />
        <PasswordField
          label="Password"
          autoComplete="new-password"
          placeholder="At least 8 characters"
          hint="8–72 characters"
          error={errorFor('password')}
          // Re-check the confirmation when the password changes; it only shows
          // once the confirmation field has been touched.
          {...register('password', { deps: 'password_confirmation' })}
        />
        <PasswordField
          label="Confirm password"
          autoComplete="new-password"
          placeholder="Type it again"
          error={errorFor('password_confirmation')}
          {...register('password_confirmation')}
        />
      </div>

      <div className="mt-1 flex flex-col gap-4.5">
        {formState.errors.root?.server?.message && (
          <FormAlert message={formState.errors.root.server.message} />
        )}
        <Button type="submit" loading={formState.isSubmitting}>
          Create account
        </Button>
        <p className="text-center text-footer text-text-label">
          Already have an account?{' '}
          <Link to={paths.login} className="font-bold text-link underline hover:text-link-hover">
            Log in
          </Link>
        </p>
      </div>
    </form>
  )
}
