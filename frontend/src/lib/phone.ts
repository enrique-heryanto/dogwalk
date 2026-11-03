import { z } from 'zod'
import { phoneCountryCode } from '@/config/app'

// The server caps the full number ("+62…") at 32 characters.
const MAX_PHONE_LENGTH = 32

// A PhoneField's value: the national number only, joined with
// phoneCountryCode before sending. Spaces, dashes and a leading 0 ("0812…")
// are dropped.
export const nationalPhoneSchema = z
  .string()
  .transform((value) => value.replace(/[\s-]/g, '').replace(/^0+/, ''))
  .pipe(
    z
      .string()
      .min(1, 'Enter your phone number')
      .max(MAX_PHONE_LENGTH - phoneCountryCode.length, 'This number is too long')
      .regex(/^\d+$/, 'Use digits only'),
  )

export const toFullPhone = (national: string) => phoneCountryCode + national

// A stored number back into a PhoneField value.
export const toNationalPhone = (phone: string) =>
  phone.startsWith(phoneCountryCode) ? phone.slice(phoneCountryCode.length) : phone
