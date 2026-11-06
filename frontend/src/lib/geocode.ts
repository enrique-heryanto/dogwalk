import { geocoder } from '@/config/app'

// Place search and pin → address through Nominatim (OSM's geocoder).
//
// Nominatim's usage policy (operations.osmfoundation.org/policies/nominatim):
// at most 1 request a second and no search-as-you-type. So search only runs
// when the user submits it, and reverse geocoding only when a pin is placed
// or dropped, never per keystroke or per drag frame.
//
// Geocoding is a convenience, not something the forms depend on: failures
// come back as no results / no address rather than throwing, and an aborted
// request (a newer one replaced it) rejects with the AbortError as usual.

export type Place = {
  label: string
  latitude: number
  longitude: number
}

type NominatimPlace = { display_name: string; lat: string; lon: string }

const MIN_INTERVAL_MS = 1000
let nextSlot = 0

// Spaces requests at least MIN_INTERVAL_MS apart (e.g. dragging the pin
// around quickly). Each caller reserves the next free slot, then waits for it.
async function waitTurn(signal?: AbortSignal) {
  const now = Date.now()
  const at = Math.max(now, nextSlot)
  nextSlot = at + MIN_INTERVAL_MS
  if (at > now) await new Promise((resolve) => setTimeout(resolve, at - now))
  signal?.throwIfAborted()
}

async function get<T>(path: string, params: Record<string, string>, signal?: AbortSignal) {
  await waitTurn(signal)
  const query = new URLSearchParams({ format: 'jsonv2', ...params })
  // The browser's own Accept-Language picks the address language.
  const res = await fetch(`${geocoder.url}${path}?${query}`, { signal })
  if (!res.ok) throw new Error(`geocoder: ${res.status}`)
  return (await res.json()) as T
}

const isAbort = (error: unknown) => error instanceof DOMException && error.name === 'AbortError'

export async function searchPlaces(query: string, signal?: AbortSignal): Promise<Place[]> {
  try {
    const places = await get<NominatimPlace[]>(
      '/search',
      { q: query, countrycodes: geocoder.countryCodes, limit: '5' },
      signal,
    )
    return places
      .map((p) => ({ label: p.display_name, latitude: Number(p.lat), longitude: Number(p.lon) }))
      .filter((p) => Number.isFinite(p.latitude) && Number.isFinite(p.longitude))
  } catch (error) {
    if (isAbort(error)) throw error
    return []
  }
}

// The address at a point, or null when there's none (open sea) or the
// lookup failed.
export async function reverseGeocode(
  latitude: number,
  longitude: number,
  signal?: AbortSignal,
): Promise<string | null> {
  try {
    const place = await get<Partial<NominatimPlace> & { error?: string }>(
      '/reverse',
      { lat: String(latitude), lon: String(longitude) },
      signal,
    )
    return place.display_name ?? null
  } catch (error) {
    if (isAbort(error)) throw error
    return null
  }
}
