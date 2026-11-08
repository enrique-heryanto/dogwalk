const score = new Intl.NumberFormat('en-GB', { minimumFractionDigits: 1, maximumFractionDigits: 1 })

// An average review score: 4.8.
export const formatScore = (average: number) => score.format(average)

export const formatReviewCount = (count: number) => `${count} ${count === 1 ? 'review' : 'reviews'}`
