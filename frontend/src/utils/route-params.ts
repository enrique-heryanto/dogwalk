// A route's :id param as a positive integer, or null for anything else
// ("abc", "1.5", "0", missing), so pages can show "not found" without asking
// the API about an id it would reject anyway.
export function parseId(raw: string | undefined): number | null {
  if (!raw || !/^\d+$/.test(raw)) return null
  const id = Number(raw)
  return Number.isSafeInteger(id) && id > 0 ? id : null
}
