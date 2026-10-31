import { env } from '@/config/env'

const rupiah = new Intl.NumberFormat('id-ID', {
  style: 'currency',
  currency: 'IDR',
  maximumFractionDigits: 0,
})

// Amounts are whole rupiah integers (50000 → "Rp 50.000").
export const formatRupiah = (amount: number) => rupiah.format(amount)

// avatar_url is relative to the API host ("/uploads/avatars/<hex>.jpg").
export const assetUrl = (path: string | null) => (path ? `${env.apiUrl}${path}` : null)
