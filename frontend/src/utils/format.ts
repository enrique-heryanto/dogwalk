import { env } from '@/config/env'

const rupiah = new Intl.NumberFormat('id-ID', {
  style: 'currency',
  currency: 'IDR',
  maximumFractionDigits: 0,
})

// Amounts are whole rupiah integers (50000 → "Rp 50.000").
export const formatRupiah = (amount: number) => rupiah.format(amount)

const slot = new Intl.DateTimeFormat('en-GB', {
  weekday: 'short',
  day: 'numeric',
  month: 'short',
  hour: '2-digit',
  minute: '2-digit',
  hour12: false,
})
const time = new Intl.DateTimeFormat('en-GB', { hour: '2-digit', minute: '2-digit', hour12: false })

// A walk's scheduled time in the viewer's timezone: "Thu, 14 Nov · 18:00".
export function formatSlot(iso: string) {
  const parts = Object.fromEntries(slot.formatToParts(new Date(iso)).map((p) => [p.type, p.value]))
  return `${parts.weekday}, ${parts.day} ${parts.month} · ${parts.hour}:${parts.minute}`
}

// Time of day only: "12:30".
export const formatTime = (iso: string) => time.format(new Date(iso))

const date = new Intl.DateTimeFormat('en-GB', { day: 'numeric', month: 'short', year: 'numeric' })

// A calendar date in the viewer's timezone: "5 Aug 2026".
export const formatDate = (iso: string) => date.format(new Date(iso))

// avatar_url is relative to the API host ("/uploads/avatars/<hex>.jpg").
export const assetUrl = (path: string | null) => (path ? `${env.apiUrl}${path}` : null)
