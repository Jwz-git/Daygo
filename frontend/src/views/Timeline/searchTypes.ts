import type { CardSearchHitDTO } from '@/api/dto'

export type TimelineSearchRange = 'all' | '7d' | '30d'

export type TimelineSearchStatus = 'empty' | 'loading' | 'results' | 'no-results' | 'error'

export type TimelineSearchHit = CardSearchHitDTO

export interface TimelineSearchCategoryOption {
  name: string
  colorHex: string
}
