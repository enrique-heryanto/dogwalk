import type { MatchCriterion } from '@/types/api'

const score = new Intl.NumberFormat('en-GB', { minimumFractionDigits: 1, maximumFractionDigits: 1 })

// An average review score: 4.8.
export const formatScore = (average: number) => score.format(average)

export const formatReviewCount = (count: number) => `${count} ${count === 1 ? 'review' : 'reviews'}`

// What a walker's match_score says, for a search result: a full match, or
// how close they come.
export const formatMatchScore = (score: number) => (score === 100 ? 'Full match' : `${score}% match`)

// What each GET /walkers mismatch means to the owner, in the dog form's terms.
const mismatchLabels: Record<MatchCriterion, string> = {
  size: 'size',
  is_reactive: 'reactive dogs',
  is_escape_artist: 'escape artists',
  energy_level: 'energy level',
  leash_behavior: 'leash behaviour',
  age_group: 'age',
  temperament: 'temperament',
}

// The dog fields a walker doesn't cover, in the API's order: "size, energy
// level".
export const formatMismatches = (mismatches: MatchCriterion[]) =>
  mismatches.map((m) => mismatchLabels[m]).join(', ')
