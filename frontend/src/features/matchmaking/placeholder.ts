import type { WalkerMatch } from '@/types/api'

// Stand-in results until GET /walkers exists (plan-matchmaking.md). Shaped
// and ordered like the real response: temperament matches first, then
// nearest. Delete this file, and the fetcher argument in api.ts, once the
// endpoint lands.
const placeholderWalkers: WalkerMatch[] = [
  {
    id: 101,
    name: 'Sari Wulandari',
    avatar_url: null,
    distance_km: 0.8,
    handles_temperament: true,
    rating: { average: 4.9, count: 37 },
  },
  {
    id: 102,
    name: 'Budi Santoso',
    avatar_url: null,
    distance_km: 1.6,
    handles_temperament: true,
    rating: { average: 4.7, count: 12 },
  },
  {
    id: 103,
    name: 'Rina Kartika',
    avatar_url: null,
    distance_km: 3.1,
    handles_temperament: true,
    rating: { average: null, count: 0 },
  },
  {
    id: 104,
    name: 'Agus Pratama',
    avatar_url: null,
    distance_km: 1.2,
    handles_temperament: false,
    rating: { average: 4.5, count: 8 },
  },
  {
    id: 105,
    name: 'Dewi Lestari',
    avatar_url: null,
    distance_km: 4.4,
    handles_temperament: false,
    rating: { average: 5, count: 3 },
  },
]

// Resolves after a short delay, so the "Finding walkers…" state shows the
// way it will with a real request.
export const placeholderFetcher = () =>
  new Promise<WalkerMatch[]>((resolve) => setTimeout(() => resolve(placeholderWalkers), 700))
