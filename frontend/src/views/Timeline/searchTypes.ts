export type TimelineSearchRange = 'all' | '7d' | '30d'

export type TimelineSearchStatus = 'empty' | 'loading' | 'results' | 'no-results' | 'error'

/**
 * Local view-model aligned with docs/05 CardSearchHitDTO for the pure search
 * panel layout; replaced by the generated binding type when W3 wires SearchCards.
 */
export interface TimelineSearchHit {
  cardId: number
  day: string
  startTs: number
  endTs: number
  category: string
  title: string
  matchField: string
  snippet: string
}

export interface TimelineSearchCategoryOption {
  name: string
  colorHex: string
}
