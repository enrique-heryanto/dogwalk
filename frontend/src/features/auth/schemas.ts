import { z } from 'zod'

// Mirrors the server's rules (dogwalk/backend/docs/api-contract.md §2) so most
// mistakes are caught before a request.

// The server validates the email before trimming it, so trim here.
const email = z.string().trim().min(1, 'Enter your email').pipe(z.email('Enter a valid email'))

export const loginSchema = z.object({
  email,
  password: z.string().min(1, 'Enter your password'),
})

export const registerSchema = z
  .object({
    name: z.string().trim().min(1, 'Enter your name'),
    email,
    // National number only; the form adds the country code. Spaces, dashes
    // and a leading 0 ("0812…") are dropped.
    phone: z
      .string()
      .transform((value) => value.replace(/[\s-]/g, '').replace(/^0+/, ''))
      .pipe(z.string().min(1, 'Enter your phone number').regex(/^\d+$/, 'Use digits only')),
    password: z
      .string()
      .min(8, 'Use at least 8 characters')
      .max(72, 'Use at most 72 characters'),
    password_confirmation: z.string().min(1, 'Type your password again'),
  })
  .refine((values) => values.password === values.password_confirmation, {
    path: ['password_confirmation'],
    message: "Passwords don't match",
  })
