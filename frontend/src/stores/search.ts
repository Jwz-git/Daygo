import { defineStore } from 'pinia'
import { computed, ref, shallowRef } from 'vue'

import type { CardSearchHitDTO } from '@/api/dto'
import { getTimelineSearchDevelopmentFixture } from '@/api/developmentFixtures'
import { getDayContext, searchCards, TimelineUnavailableError } from '@/api/timeline'
import { parseBindingErrorCode } from '@/lib/bindingError'
import { shiftCalendarDate } from '@/lib/calendarDate'
import type { TimelineSearchRange, TimelineSearchStatus } from '@/views/Timeline/searchTypes'

export const SEARCH_DEBOUNCE_MS = 250

export type TimelineSearchErrorCode =
  | 'invalid_argument'
  | 'database_error'
  | 'unavailable'
  | 'failed'

export function mapSearchErrorCode(cause: unknown): TimelineSearchErrorCode {
  if (cause instanceof TimelineUnavailableError) return 'unavailable'
  const code = parseBindingErrorCode(cause)
  if (code === 'invalid_argument') return 'invalid_argument'
  if (code === 'database_error') return 'database_error'
  return 'failed'
}

export function searchErrorKey(code: TimelineSearchErrorCode | null): string {
  switch (code) {
    case 'invalid_argument':
      return 'timeline.search.error.invalid_argument'
    case 'database_error':
      return 'timeline.search.error.database_error'
    case 'unavailable':
      return 'timeline.search.error.unavailable'
    default:
      return 'timeline.search.error.failed'
  }
}

interface ResolvedDateRange {
  fromDay: string
  toDay: string
}

async function resolveDateRange(range: TimelineSearchRange): Promise<ResolvedDateRange> {
  if (range === 'all') return { fromDay: '', toDay: '' }
  const context = await getDayContext('')
  const today = context.day
  const offset = range === '7d' ? -6 : -29
  const fromDay = shiftCalendarDate(today, offset)
  if (fromDay === null) return { fromDay: '', toDay: '' }
  return { fromDay, toDay: today }
}

export const useSearchStore = defineStore('timelineSearch', () => {
  const query = ref('')
  const range = ref<TimelineSearchRange>('all')
  const category = ref('')
  const items = shallowRef<CardSearchHitDTO[]>([])
  const nextCursor = ref('')
  const loading = ref(false)
  const loadingMore = ref(false)
  const debouncing = ref(false)
  const errorCode = ref<TimelineSearchErrorCode | null>(null)
  const usingDevelopmentFixture = ref(false)

  let requestVersion = 0
  let debounceTimer: ReturnType<typeof setTimeout> | null = null
  let activeRangeWindow: ResolvedDateRange = { fromDay: '', toDay: '' }

  const hasMore = computed(() => nextCursor.value !== '')

  const status = computed<TimelineSearchStatus>(() => {
    if (query.value.trim() === '') return 'empty'
    if (loading.value || (debouncing.value && items.value.length === 0)) return 'loading'
    if (errorCode.value !== null && items.value.length === 0) return 'error'
    if (items.value.length > 0) return 'results'
    return 'no-results'
  })

  function clearDebounce(): void {
    if (debounceTimer !== null) {
      globalThis.clearTimeout(debounceTimer)
      debounceTimer = null
    }
    debouncing.value = false
  }

  async function executeSearch(version: number): Promise<void> {
    const trimmed = query.value.trim()
    if (trimmed === '') return

    loading.value = true
    loadingMore.value = false
    errorCode.value = null
    usingDevelopmentFixture.value = false

    try {
      const windowRange = await resolveDateRange(range.value)
      if (version !== requestVersion) return
      const result = await searchCards({
        query: trimmed,
        fromDay: windowRange.fromDay,
        toDay: windowRange.toDay,
        category: category.value,
      })
      if (version !== requestVersion) return
      activeRangeWindow = windowRange
      items.value = result.items
      nextCursor.value = result.nextCursor
    } catch (cause: unknown) {
      if (version !== requestVersion) return
      if (cause instanceof TimelineUnavailableError) {
        const fixture = getTimelineSearchDevelopmentFixture(trimmed, category.value)
        if (fixture !== null) {
          items.value = fixture
          nextCursor.value = ''
          usingDevelopmentFixture.value = true
          errorCode.value = null
          return
        }
      }
      items.value = []
      nextCursor.value = ''
      errorCode.value = mapSearchErrorCode(cause)
    } finally {
      if (version === requestVersion) loading.value = false
    }
  }

  function setQuery(next: string): void {
    query.value = next
    clearDebounce()
    const version = ++requestVersion
    nextCursor.value = ''
    loadingMore.value = false
    errorCode.value = null

    if (next.trim() === '') {
      items.value = []
      loading.value = false
      usingDevelopmentFixture.value = false
      return
    }

    debouncing.value = true
    debounceTimer = globalThis.setTimeout(() => {
      debounceTimer = null
      debouncing.value = false
      void executeSearch(version)
    }, SEARCH_DEBOUNCE_MS)
  }

  function setRange(next: TimelineSearchRange): void {
    if (range.value === next) return
    range.value = next
    clearDebounce()
    const version = ++requestVersion
    items.value = []
    nextCursor.value = ''
    loadingMore.value = false
    errorCode.value = null

    if (query.value.trim() !== '') {
      void executeSearch(version)
    }
  }

  function setCategory(next: string): void {
    if (category.value === next) return
    category.value = next
    clearDebounce()
    const version = ++requestVersion
    items.value = []
    nextCursor.value = ''
    loadingMore.value = false
    errorCode.value = null

    if (query.value.trim() !== '') {
      void executeSearch(version)
    }
  }

  async function loadMore(): Promise<void> {
    const trimmed = query.value.trim()
    const cursor = nextCursor.value
    if (trimmed === '' || cursor === '' || loading.value || loadingMore.value) return

    const version = requestVersion
    loadingMore.value = true
    errorCode.value = null
    try {
      const result = await searchCards({
        query: trimmed,
        fromDay: activeRangeWindow.fromDay,
        toDay: activeRangeWindow.toDay,
        category: category.value,
        cursor,
      })
      if (version !== requestVersion) return
      items.value = [...items.value, ...result.items]
      nextCursor.value = result.nextCursor
    } catch (cause: unknown) {
      if (version !== requestVersion) return
      errorCode.value = mapSearchErrorCode(cause)
    } finally {
      if (version === requestVersion) loadingMore.value = false
    }
  }

  function retry(): void {
    if (query.value.trim() === '') return
    clearDebounce()
    const version = ++requestVersion
    nextCursor.value = ''
    void executeSearch(version)
  }

  function cancelPending(): void {
    clearDebounce()
    requestVersion += 1
    loading.value = false
    loadingMore.value = false
  }

  return {
    query,
    range,
    category,
    items,
    nextCursor,
    hasMore,
    loading,
    loadingMore,
    errorCode,
    usingDevelopmentFixture,
    status,
    setQuery,
    setRange,
    setCategory,
    loadMore,
    retry,
    cancelPending,
  }
})
