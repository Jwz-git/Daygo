import { desktopBackend, desktopRuntime } from '@/api/desktopBridge'
import { normalizeTimelineDay, oneOf } from '@/api/normalizeDTO'
import type { GeneratedBindings } from '@/api/generatedBindings'
import {
  CARD_SEARCH_MATCH_FIELDS,
  type CapabilitiesDTO,
  type CardSearchHitDTO,
  type CardSearchRequestDTO,
  type CardSearchResultDTO,
  type CategoryDTO,
  type CategoryPresetDTO,
  type DayContextDTO,
  type TimelineDayDTO,
} from '@/api/dto'

type TimelineBackend = GeneratedBindings<
  | 'SaveCategories'
  | 'ApplyCategoryPreset'
  | 'GetCapabilities'
  | 'GetDayContext'
  | 'GetTimelineDay'
  | 'SearchCards'
  | 'UpdateCardCategory'
  | 'UpdateCardTitle'
  | 'UpdateCardSummary'
  | 'UpdateCardDetailedSummary'
  | 'DeleteCard'
  | 'RetryBatches'
  | 'StopRetries'
  | 'ReprocessDay'
  | 'ReprocessCard'
  | 'DeleteBatches'
  | 'DeleteDayFailures'
  | 'ClearHistoryData'
>

export const TIMELINE_UNAVAILABLE = 'timeline_unavailable'

export class TimelineUnavailableError extends Error {
  constructor() {
    super(TIMELINE_UNAVAILABLE)
    this.name = 'TimelineUnavailableError'
  }
}

export interface TimelineActionAvailability {
  updateCategory: boolean
  updateTitle: boolean
  updateSummary: boolean
  updateDetailedSummary: boolean
  deleteCard: boolean
  retryBatches: boolean
  stopRetries: boolean
  reprocessDay: boolean
  reprocessCard: boolean
  deleteBatches: boolean
  deleteDayFailures: boolean
  clearHistory: boolean
  manageCategories: boolean
}

function backend(): TimelineBackend | null {
  return desktopBackend()
}

export function hasTimelineDayBinding(): boolean {
  const current = backend()
  return (
    typeof current?.GetDayContext === 'function' &&
    typeof current.GetTimelineDay === 'function'
  )
}

export function hasTimelineSearchBinding(): boolean {
  return typeof backend()?.SearchCards === 'function'
}

export function getTimelineActionAvailability(): TimelineActionAvailability {
  const current = backend()
  return {
    updateCategory: typeof current?.UpdateCardCategory === 'function',
    updateTitle: typeof current?.UpdateCardTitle === 'function',
    updateSummary: typeof current?.UpdateCardSummary === 'function',
    updateDetailedSummary: typeof current?.UpdateCardDetailedSummary === 'function',
    deleteCard: typeof current?.DeleteCard === 'function',
    retryBatches: typeof current?.RetryBatches === 'function',
    stopRetries: typeof current?.StopRetries === 'function',
    reprocessDay: typeof current?.ReprocessDay === 'function',
    reprocessCard: typeof current?.ReprocessCard === 'function',
    deleteBatches: typeof current?.DeleteBatches === 'function',
    deleteDayFailures: typeof current?.DeleteDayFailures === 'function',
    clearHistory: typeof current?.ClearHistoryData === 'function',
    // manageCategories is handled by the UI; no backend binding needed
    manageCategories: false,
  }
}

function requiredMethod<K extends keyof TimelineBackend>(name: K): NonNullable<TimelineBackend[K]> {
  const method = backend()?.[name]
  if (typeof method !== 'function') throw new TimelineUnavailableError()
  return method as NonNullable<TimelineBackend[K]>
}

export async function getDayContext(day = ''): Promise<DayContextDTO> {
  const method = backend()?.GetDayContext
  if (typeof method !== 'function') throw new TimelineUnavailableError()
  return method(day)
}

export async function getTimelineDay(day: string): Promise<TimelineDayDTO> {
  const method = backend()?.GetTimelineDay
  if (typeof method !== 'function') throw new TimelineUnavailableError()
  return normalizeTimelineDay(await method(day))
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null
}

function requireFiniteNumber(value: unknown, field: string): number {
  if (typeof value !== 'number' || !Number.isFinite(value)) {
    throw new Error(`invalid_binding_payload: ${field}`)
  }
  return value
}

function requireString(value: unknown, field: string): string {
  if (typeof value !== 'string') {
    throw new Error(`invalid_binding_payload: ${field}`)
  }
  return value
}

export function parseCardSearchResult(raw: unknown): CardSearchResultDTO {
  if (!isRecord(raw)) throw new Error('invalid_binding_payload: searchResult')
  const nextCursor = requireString(raw.nextCursor, 'nextCursor')
  const rawItems = raw.items
  if (rawItems !== null && rawItems !== undefined && !Array.isArray(rawItems)) {
    throw new Error('invalid_binding_payload: items')
  }
  const items: CardSearchHitDTO[] = (rawItems ?? []).map((entry) => {
    if (!isRecord(entry)) throw new Error('invalid_binding_payload: items')
    return {
      cardId: requireFiniteNumber(entry.cardId, 'cardId'),
      day: requireString(entry.day, 'day'),
      startTs: requireFiniteNumber(entry.startTs, 'startTs'),
      endTs: requireFiniteNumber(entry.endTs, 'endTs'),
      category: requireString(entry.category, 'category'),
      title: requireString(entry.title, 'title'),
      matchField: oneOf(requireString(entry.matchField, 'matchField'), CARD_SEARCH_MATCH_FIELDS, 'matchField'),
      snippet: requireString(entry.snippet, 'snippet'),
    }
  })
  return { items, nextCursor }
}

export async function searchCards(
  req: Partial<CardSearchRequestDTO> & { query: string },
): Promise<CardSearchResultDTO> {
  const payload: CardSearchRequestDTO = {
    query: req.query,
    fromDay: req.fromDay ?? '',
    toDay: req.toDay ?? '',
    category: req.category ?? '',
    limit: req.limit ?? 0,
    cursor: req.cursor ?? '',
  }
  const raw: unknown = await requiredMethod('SearchCards')(payload)
  return parseCardSearchResult(raw)
}

export async function getTimelineCapabilities(): Promise<CapabilitiesDTO | null> {
  const method = backend()?.GetCapabilities
  if (typeof method !== 'function') return null
  const value = await method()
  return { ...value, features: value.features ?? [] }
}

export async function saveCategories(categories: CategoryDTO[]): Promise<void> {
  return requiredMethod('SaveCategories')(categories)
}

/** First-run only: the backend refuses once onboarding is complete. */
export async function applyCategoryPreset(rows: CategoryPresetDTO[]): Promise<void> {
  return requiredMethod('ApplyCategoryPreset')(rows)
}

export async function updateCardCategory(cardID: number, category: string): Promise<void> {
  return requiredMethod('UpdateCardCategory')(cardID, category)
}

export async function updateCardTitle(cardID: number, title: string): Promise<void> {
  return requiredMethod('UpdateCardTitle')(cardID, title)
}

export async function updateCardSummary(cardID: number, text: string): Promise<void> {
  return requiredMethod('UpdateCardSummary')(cardID, text)
}

export async function updateCardDetailedSummary(cardID: number, text: string): Promise<void> {
  return requiredMethod('UpdateCardDetailedSummary')(cardID, text)
}

export async function deleteCard(cardID: number): Promise<void> {
  return requiredMethod('DeleteCard')(cardID)
}

export async function retryBatches(batchIDs: number[]): Promise<void> {
  return requiredMethod('RetryBatches')(batchIDs)
}

export async function stopRetries(batchIDs: number[]): Promise<void> {
  return requiredMethod('StopRetries')(batchIDs)
}

export async function reprocessDay(day: string): Promise<void> {
  return requiredMethod('ReprocessDay')(day)
}

export async function reprocessCard(cardID: number): Promise<void> {
  return requiredMethod('ReprocessCard')(cardID)
}

export async function deleteBatches(batchIDs: number[]): Promise<void> {
  return requiredMethod('DeleteBatches')(batchIDs)
}

export async function deleteDayFailures(day: string): Promise<void> {
  return requiredMethod('DeleteDayFailures')(day)
}

export async function clearHistoryData(): Promise<void> {
  return requiredMethod('ClearHistoryData')()
}

/**
 * Subscribe without importing generated runtime code into browser previews.
 * Wails owns the returned disposer; a missing runtime is a valid no-op state.
 */
export function onTimelineUpdated(callback: (day: string | null) => void): () => void {
  const method = desktopRuntime()?.EventsOnMultiple
  if (typeof method !== 'function') return () => undefined

  return method(
    'timeline:updated',
    (raw: unknown) => {
      if (typeof raw !== 'object' || raw === null) return callback(null)
      const day = (raw as Record<string, unknown>).day
      callback(typeof day === 'string' ? day : null)
    },
    -1,
  )
}

/**
 * A batch reaching its failed terminal state changes the day's failure list
 * without rewriting any card, so no `timeline:updated` follows it. The payload
 * carries only instants; the logical day stays a backend decision, so callers
 * reload their current day instead of deriving one here.
 */
export function onBatchFailed(callback: () => void): () => void {
  const method = desktopRuntime()?.EventsOnMultiple
  if (typeof method !== 'function') return () => undefined
  return method('batch:failed', () => callback(), -1)
}
