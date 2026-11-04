// birth_date is a plain YYYY-MM-DD, read as a local date: new Date('2023-05-01')
// would parse it as UTC midnight, a day early in timezones west of UTC.
function parseLocalDate(isoDate: string) {
  const [y, m, d] = isoDate.split('-').map(Number) as [number, number, number]
  return { y, m, d }
}

// "3 yrs", "1 yr", or months under a year ("7 mos").
export function formatAge(birthDate: string, today = new Date()) {
  const { y, m, d } = parseLocalDate(birthDate)
  let months = (today.getFullYear() - y) * 12 + (today.getMonth() + 1 - m)
  if (today.getDate() < d) months -= 1
  months = Math.max(months, 0)

  if (months < 12) return `${months} ${months === 1 ? 'mo' : 'mos'}`
  const years = Math.floor(months / 12)
  return `${years} ${years === 1 ? 'yr' : 'yrs'}`
}

const longDate = new Intl.DateTimeFormat('en-GB', {
  day: 'numeric',
  month: 'short',
  year: 'numeric',
})

// "15 Apr 2023".
export function formatBirthDate(birthDate: string) {
  const { y, m, d } = parseLocalDate(birthDate)
  return longDate.format(new Date(y, m - 1, d))
}
