import L from 'leaflet'

// Leaflet's default marker is a PNG whose URL breaks once Vite bundles the
// CSS; an inline SVG also takes the theme colour. The empty className drops
// leaflet-div-icon's white box. Anchored at the pin's tip.
export const pinIcon = L.divIcon({
  className: '',
  html: `<svg viewBox="0 0 24 24" class="size-10 text-primary drop-shadow-md" fill="currentColor" stroke="#fff" stroke-width="1.25" aria-hidden="true"><path d="M12 1.75a7.25 7.25 0 0 0-7.25 7.25c0 5.2 7.25 13.25 7.25 13.25S19.25 14.2 19.25 9A7.25 7.25 0 0 0 12 1.75Z"/><circle cx="12" cy="9" r="2.6" fill="#fff" stroke="none"/></svg>`,
  iconSize: [40, 40],
  iconAnchor: [20, 37],
})
