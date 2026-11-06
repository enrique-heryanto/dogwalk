import 'leaflet/dist/leaflet.css'
import L, { type LeafletMouseEvent, type Map as LeafletMap } from 'leaflet'
import { LoaderCircle, LocateFixed, Search } from 'lucide-react'
import { useEffect, useId, useRef, useState, type KeyboardEvent } from 'react'
import { MapContainer, Marker, TileLayer, useMapEvents } from 'react-leaflet'
import { inputClassName } from '@/components/ui/field-styles'
import { defaultMapCenter, mapTiles } from '@/config/app'
import { reverseGeocode, searchPlaces, type Place } from '@/lib/geocode'
import type { Point } from '@/lib/location'

type LocationPickerProps = {
  label: string
  // The picked point, or null for no pin yet.
  value: Point | null
  // A new pin: tapped, dragged, found by search, or the device's location.
  onChange: (point: Point) => void
  // The address at the new pin, once it's known: the search result's name
  // straight away, or Nominatim's reverse lookup a moment later. Not called
  // when the lookup finds nothing.
  onAddress?: (address: string) => void
  // Shown when set: removes the pin (the profile's location is optional).
  onClear?: () => void
  error?: string
}

const PICKED_ZOOM = 16
const OVERVIEW_ZOOM = 12

// Leaflet's default marker is a PNG whose URL breaks once Vite bundles the
// CSS; an inline SVG also takes the theme colour. The empty className drops
// leaflet-div-icon's white box. Anchored at the pin's tip.
const pinIcon = L.divIcon({
  className: '',
  html: `<svg viewBox="0 0 24 24" class="size-10 text-primary drop-shadow-md" fill="currentColor" stroke="#fff" stroke-width="1.25" aria-hidden="true"><path d="M12 1.75a7.25 7.25 0 0 0-7.25 7.25c0 5.2 7.25 13.25 7.25 13.25S19.25 14.2 19.25 9A7.25 7.25 0 0 0 12 1.75Z"/><circle cx="12" cy="9" r="2.6" fill="#fff" stroke="none"/></svg>`,
  iconSize: [40, 40],
  iconAnchor: [20, 37],
})

const formatPoint = (p: Point) => `${p.latitude.toFixed(5)}, ${p.longitude.toFixed(5)}`

const isAbort = (error: unknown) => error instanceof DOMException && error.name === 'AbortError'

// Picks a point on an OpenStreetMap map: tap the map, drag the pin, search a
// place, or use the device's location. Each new pin looks up its address
// (onAddress) so the form's address field can follow it.
export function LocationPicker({
  label,
  value,
  onChange,
  onAddress,
  onClear,
  error,
}: LocationPickerProps) {
  const id = useId()
  const statusId = `${id}-status`
  const resultsId = `${id}-results`
  const mapRef = useRef<LeafletMap>(null)
  const searchBoxRef = useRef<HTMLDivElement>(null)

  const [query, setQuery] = useState('')
  const [results, setResults] = useState<Place[] | null>(null)
  const [searching, setSearching] = useState(false)
  const [lookingUp, setLookingUp] = useState(false)
  const [locating, setLocating] = useState(false)
  const [locateError, setLocateError] = useState<string | null>(null)

  // A newer search or pin cancels the older one's request.
  const searchAbort = useRef<AbortController | null>(null)
  const reverseAbort = useRef<AbortController | null>(null)
  useEffect(
    () => () => {
      searchAbort.current?.abort()
      reverseAbort.current?.abort()
    },
    [],
  )

  // The results float over the map, so a tap anywhere outside the search
  // box closes them (a tap on the map also drops the pin there).
  useEffect(() => {
    if (!results) return
    const closeOnOutside = (event: PointerEvent) => {
      if (!searchBoxRef.current?.contains(event.target as Node)) setResults(null)
    }
    document.addEventListener('pointerdown', closeOnOutside)
    return () => document.removeEventListener('pointerdown', closeOnOutside)
  }, [results])

  // Every new pin goes through here. With a known address (a search result)
  // there's nothing to look up.
  function place(point: Point, { address, fly = false }: { address?: string; fly?: boolean } = {}) {
    reverseAbort.current?.abort()
    setLocateError(null)
    onChange(point)
    if (fly) {
      const map = mapRef.current
      map?.flyTo([point.latitude, point.longitude], Math.max(map.getZoom(), PICKED_ZOOM))
    }
    if (address !== undefined) {
      setLookingUp(false)
      onAddress?.(address)
      return
    }
    if (!onAddress) return
    const controller = new AbortController()
    reverseAbort.current = controller
    setLookingUp(true)
    reverseGeocode(point.latitude, point.longitude, controller.signal)
      .then((found) => {
        if (found) onAddress(found)
        setLookingUp(false)
      })
      .catch((err: unknown) => {
        if (!isAbort(err)) setLookingUp(false)
      })
  }

  async function search() {
    const q = query.trim()
    if (!q) return
    searchAbort.current?.abort()
    const controller = new AbortController()
    searchAbort.current = controller
    setSearching(true)
    try {
      setResults(await searchPlaces(q, controller.signal))
      setSearching(false)
    } catch (err) {
      if (!isAbort(err)) setSearching(false)
    }
  }

  // Enter searches; it must not submit the form the picker sits in. Escape
  // closes the results (and doesn't clear the box, as it would by default).
  function onSearchKeyDown(event: KeyboardEvent<HTMLInputElement>) {
    if (event.key === 'Enter') {
      event.preventDefault()
      void search()
    } else if (event.key === 'Escape' && results) {
      event.preventDefault()
      setResults(null)
    }
  }

  function pickResult(result: Place) {
    setResults(null)
    place(result, { address: result.label, fly: true })
  }

  function locate() {
    if (!('geolocation' in navigator)) {
      setLocateError("This browser can't share your location. Search or tap the map instead.")
      return
    }
    setLocating(true)
    setLocateError(null)
    navigator.geolocation.getCurrentPosition(
      ({ coords }) => {
        setLocating(false)
        place({ latitude: coords.latitude, longitude: coords.longitude }, { fly: true })
      },
      (err) => {
        setLocating(false)
        setLocateError(
          err.code === err.PERMISSION_DENIED
            ? 'Location access is blocked. Allow it in your browser, or search or tap the map instead.'
            : "Couldn't find your location. Search or tap the map instead.",
        )
      },
      { enableHighAccuracy: true, timeout: 10_000 },
    )
  }

  const center = value ?? defaultMapCenter

  return (
    <div role="group" aria-labelledby={`${id}-label`} className="flex flex-col gap-1.5">
      <span id={`${id}-label`} className="text-sm leading-tight font-bold text-text-label">
        {label}
      </span>

      {/* relative: the results float over the map below instead of pushing
          it down. */}
      <div ref={searchBoxRef} className="relative">
        <div className="flex gap-2">
          <input
            type="search"
            enterKeyHint="search"
            aria-label="Search for a place"
            aria-expanded={results !== null}
            aria-controls={resultsId}
            placeholder="Search a street or place"
            className={inputClassName(false)}
            value={query}
            onChange={(e) => {
              setQuery(e.target.value)
              // The list (or the search still running) was for the old text.
              searchAbort.current?.abort()
              setSearching(false)
              setResults(null)
            }}
            onKeyDown={onSearchKeyDown}
          />
          <button
            type="button"
            aria-label="Search"
            onClick={() => void search()}
            disabled={searching}
            className="flex size-input shrink-0 items-center justify-center rounded-input bg-surface-muted text-on-cream-button disabled:opacity-60"
          >
            {searching ? (
              <LoaderCircle className="size-5 motion-safe:animate-spin" aria-hidden="true" />
            ) : (
              <Search className="size-5" aria-hidden="true" />
            )}
          </button>
        </div>

        {/* z-20: above the map (isolated, z auto) and the app shell's
            bottom nav (z-10). */}
        <div id={resultsId} aria-live="polite" className="absolute inset-x-0 top-full z-20 mt-1.5">
          {results &&
            (results.length === 0 ? (
              <p className="rounded-input border-[1.5px] border-border bg-surface px-4 py-3 text-helper text-text-muted shadow-card">
                No places found. Try another name, or tap the map.
              </p>
            ) : (
              <ul className="flex max-h-72 flex-col overflow-y-auto rounded-input border-[1.5px] border-border bg-surface shadow-card">
                {results.map((result) => (
                  <li key={`${result.latitude},${result.longitude},${result.label}`}>
                    <button
                      type="button"
                      onClick={() => pickResult(result)}
                      className="w-full px-4 py-2.5 text-left text-sm text-text hover:bg-surface-muted focus-visible:bg-surface-muted focus-visible:outline-none"
                    >
                      {result.label}
                    </button>
                  </li>
                ))}
              </ul>
            ))}
        </div>
      </div>

      {/* isolate: Leaflet's panes use z-index 400+, which would otherwise
          paint over the app shell's bottom nav. */}
      <div
        className={`relative isolate h-64 overflow-hidden rounded-input border-[1.5px] ${
          error ? 'border-error' : 'border-border'
        }`}
      >
        <MapContainer
          ref={mapRef}
          center={[center.latitude, center.longitude]}
          zoom={value ? PICKED_ZOOM : OVERVIEW_ZOOM}
          // Scrolling the page past the map shouldn't zoom it.
          scrollWheelZoom={false}
          className="size-full"
          aria-label={`${label} map. Tap to drop the pin.`}
          aria-describedby={statusId}
        >
          <TileLayer
            url={mapTiles.url}
            attribution={mapTiles.attribution}
            maxZoom={mapTiles.maxZoom}
          />
          <PlaceOnClick onPlace={(point) => place(point)} />
          {value && (
            <Marker
              position={[value.latitude, value.longitude]}
              icon={pinIcon}
              draggable
              title="Drag to move the pin"
              eventHandlers={{
                dragend: (event) => {
                  const { lat, lng } = (event.target as L.Marker).getLatLng().wrap()
                  place({ latitude: lat, longitude: lng })
                },
              }}
            />
          )}
        </MapContainer>
        <button
          type="button"
          onClick={locate}
          disabled={locating}
          className="absolute top-2.5 right-2.5 z-1000 flex h-icon-button items-center gap-1.5 rounded-pill bg-surface px-3.5 text-sm font-bold text-text shadow-card disabled:opacity-70"
        >
          {locating ? (
            <LoaderCircle className="size-4 motion-safe:animate-spin" aria-hidden="true" />
          ) : (
            <LocateFixed className="size-4 text-primary" aria-hidden="true" />
          )}
          Use my location
        </button>
      </div>

      <div className="flex min-h-5 items-start justify-between gap-3">
        <p
          id={statusId}
          aria-live="polite"
          className={`text-helper leading-tight ${error || locateError ? 'text-error' : 'text-text-muted'}`}
        >
          {error ??
            locateError ??
            (value
              ? `Pin at ${formatPoint(value)}${lookingUp ? ' · finding the address…' : ''}`
              : 'Tap the map to drop a pin, or search above.')}
        </p>
        {onClear && value && (
          <button
            type="button"
            onClick={() => {
              reverseAbort.current?.abort()
              setLookingUp(false)
              onClear()
            }}
            className="shrink-0 text-helper leading-tight font-bold text-link hover:text-link-hover"
          >
            Clear location
          </button>
        )}
      </div>
    </div>
  )
}

function PlaceOnClick({ onPlace }: { onPlace: (point: Point) => void }) {
  useMapEvents({
    click: (event: LeafletMouseEvent) => {
      // wrap(): a tap on a repeated copy of the world still gives -180..180.
      const { lat, lng } = event.latlng.wrap()
      onPlace({ latitude: lat, longitude: lng })
    },
  })
  return null
}
