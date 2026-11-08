import type { WalkerMatch } from '@/types/api'

// Stand-in results until GET /walkers exists (plan-matchmaking.md), shaped
// and ordered like the real response: temperament matches first, then
// nearest. The ids are the accepting walkers in dogwalk/seed.sql (ana 1,
// budi 2, fajar 6, hadi 8), so their profile pages load real data from
// GET /users/:id; distances and ratings are made up. Unlike the real search,
// it doesn't leave out the caller. Delete this file, and the fetcher argument
// in api.ts, once the endpoint lands.
const placeholderWalkers: WalkerMatch[] = [
  {
    id: 2,
    name: 'Budi Santoso',
    avatar_url: null,
    distance_km: 1.6,
    handles_temperament: true,
    rating: { average: 4.3, count: 3 },
  },
  {
    id: 6,
    name: 'Fajar Nugroho',
    avatar_url: null,
    distance_km: 2.9,
    handles_temperament: true,
    rating: { average: 5, count: 1 },
  },
  {
    id: 1,
    name: 'Ana Wijaya',
    avatar_url: null,
    distance_km: 0.8,
    handles_temperament: false,
    rating: { average: null, count: 0 },
  },
  {
    id: 8,
    name: 'Hadi Gunawan',
    avatar_url: null,
    distance_km: 4.4,
    handles_temperament: false,
    rating: { average: null, count: 0 },
  },
]

// Resolves after a short delay, so the "Finding walkers…" state shows the
// way it will with a real request.
export const placeholderFetcher = () =>
  new Promise<WalkerMatch[]>((resolve) => setTimeout(() => resolve(placeholderWalkers), 700))
