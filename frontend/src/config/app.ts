// Placeholder until the product name and logo are decided ("[APP NAME]" in the
// design handoff).
export const appName = 'Dogwalk'

// Phone numbers are entered as a national number after this fixed prefix and
// sent joined ("+6281234567890").
export const phoneCountryCode = '+62'

// Where the location picker's map starts when nothing is picked yet
// (central Jakarta).
export const defaultMapCenter = { latitude: -6.2088, longitude: 106.8456 }

// OpenStreetMap's own tile server. Its usage policy requires the visible
// attribution; fine for this app's traffic, swap for a tile provider before
// heavy production use.
export const mapTiles = {
  url: 'https://tile.openstreetmap.org/{z}/{x}/{y}.png',
  attribution:
    '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors',
  maxZoom: 19,
}

// Nominatim (OSM's geocoder), for place search and pin → address. Searches
// are limited to these countries (ISO 3166-1 alpha-2, comma-separated).
export const geocoder = {
  url: 'https://nominatim.openstreetmap.org',
  countryCodes: 'id',
}

// What every walk costs, in whole rupiah. Mirrors the backend's flat
// walkPrice (internal/booking/service.go), which is what's actually charged.
export const walkPrice = 50_000
