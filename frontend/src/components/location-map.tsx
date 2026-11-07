import 'leaflet/dist/leaflet.css'
import { ExternalLink } from 'lucide-react'
import { MapContainer, Marker, TileLayer } from 'react-leaflet'
import { mapTiles } from '@/config/app'
import { googleMapsUrl, type Point } from '@/lib/location'
import { pinIcon } from '@/lib/map-pin'

type LocationMapProps = {
  point: Point
  // What the pin marks, for screen readers (e.g. the address).
  label: string
  className?: string
}

const ZOOM = 16

// A read-only OpenStreetMap map with one pin and a link to open the point in
// Google Maps. It can be panned and zoomed with buttons or pinch, but not
// scroll-zoomed, so scrolling the page past it doesn't get caught by the map.
// For picking a point, see LocationPicker.
//
// isolate keeps Leaflet's panes (z-index 400+) in their own stacking context,
// so the map can't cover the app's fixed nav; the link sits above them at
// z-1000.
export function LocationMap({ point, label, className = 'h-64' }: LocationMapProps) {
  const center: [number, number] = [point.latitude, point.longitude]

  return (
    <div className={`relative isolate overflow-hidden rounded-3xl bg-surface-muted shadow-card ${className}`}>
      <div role="img" aria-label={`Map of ${label}`} className="size-full">
        <MapContainer center={center} zoom={ZOOM} scrollWheelZoom={false} className="size-full">
          <TileLayer url={mapTiles.url} attribution={mapTiles.attribution} maxZoom={mapTiles.maxZoom} />
          <Marker position={center} icon={pinIcon} keyboard={false} interactive={false} />
        </MapContainer>
      </div>
      <a
        href={googleMapsUrl(point)}
        target="_blank"
        rel="noopener noreferrer"
        className="absolute top-2.5 right-2.5 z-1000 flex h-icon-button items-center gap-1.5 rounded-pill bg-surface px-3.5 text-sm font-bold text-text shadow-card"
      >
        <ExternalLink className="size-4 text-primary" aria-hidden="true" />
        Open in Google Maps
        <span className="sr-only">(opens in a new tab)</span>
      </a>
    </div>
  )
}
