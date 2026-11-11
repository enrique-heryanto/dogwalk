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

const score = new Intl.NumberFormat('en-GB', { minimumFractionDigits: 1, maximumFractionDigits: 1 })

// An average review score: 4.8.
export const formatScore = (average: number) => score.format(average)

export const formatReviewCount = (count: number) => `${count} ${count === 1 ? 'review' : 'reviews'}`

// A moment relative to now: just the time if it's today ("16:12"), else with
// the day ("Tue, 10 Nov · 16:12"), so a time days away doesn't read as today.
export function formatTimeOrSlot(iso: string, now: number) {
  return new Date(iso).toDateString() === new Date(now).toDateString()
    ? formatTime(iso)
    : formatSlot(iso)
}

const date = new Intl.DateTimeFormat('en-GB', { day: 'numeric', month: 'short', year: 'numeric' })

// A calendar date in the viewer's timezone: "5 Aug 2026".
export const formatDate = (iso: string) => date.format(new Date(iso))

// avatar_url is relative to the API host ("/uploads/avatars/<hex>.jpg").
export const assetUrl = (path: string | null) => (path ? `${env.apiUrl}${path}` : null)

// Time left on a countdown, rounded up to the second: "24:05", or "1:02:09"
// from an hour up. Never negative.
export function formatCountdown(ms: number) {
  const total = Math.max(0, Math.ceil(ms / 1000))
  const hours = Math.floor(total / 3600)
  const minutes = Math.floor((total % 3600) / 60)
  const seconds = String(total % 60).padStart(2, '0')
  return hours > 0
    ? `${hours}:${String(minutes).padStart(2, '0')}:${seconds}`
    : `${minutes}:${seconds}`
}

const month = new Intl.DateTimeFormat('en-GB', { month: 'long', year: 'numeric' })

// A month in the viewer's timezone, for grouping: "November 2026".
export const formatMonth = (iso: string) => month.format(new Date(iso))
