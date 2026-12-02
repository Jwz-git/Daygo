import assert from 'node:assert/strict'
import test from 'node:test'
import { createPinia, setActivePinia } from 'pinia'

import type { CardSearchHitDTO, CardSearchRequestDTO, CardSearchResultDTO } from '../src/api/dto'
import {
  parseCardSearchResult,
  searchCards,
  TimelineUnavailableError,
} from '../src/api/timeline'
import { SUPPORTED_LOCALES } from '../src/i18n/locales'
import { parseBindingErrorCode } from '../src/lib/bindingError'
import { loadLocale } from '../src/locales'
import {
  SEARCH_DEBOUNCE_MS,
  searchErrorKey,
  useSearchStore,
} from '../src/stores/search'
import { nativeFixtureWindow } from './nativeFixtureWindow'

async function withBackend(backend: Record<string, unknown>, run: () => Promise<void>): Promise<void> {
  const previousWindow = globalThis.window
  globalThis.window = nativeFixtureWindow(
    { go: { app: { Backend: backend } } } as unknown as Window & typeof globalThis,
  )
  try {
    await run()
  } finally {
    globalThis.window = previousWindow
  }
}

function deferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (reason?: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

function hit(id: number, day = '2026-09-11', overrides: Partial<CardSearchHitDTO> = {}): CardSearchHitDTO {
  return {
    cardId: id,
    day,
    startTs: 1789088400 + id * 60,
    endTs: 1789089000 + id * 60,
    category: 'Work',
    title: `Anonymous task ${id}`,
    matchField: 'title',
    snippet: `Snippet for task ${id}`,
    ...overrides,
  }
}

function lookupMessage(bundle: unknown, key: string): string {
  let current: unknown = bundle
  for (const part of key.split('.')) {
    if (typeof current !== 'object' || current === null || !(part in current)) return ''
    current = (current as Record<string, unknown>)[part]
  }
  return typeof current === 'string' ? current : ''
}

test('parseBindingErrorCode extracts stable codes from binding errors', () => {
  assert.equal(parseBindingErrorCode(new Error('daygo:invalid_argument: bad query')), 'invalid_argument')
  assert.equal(parseBindingErrorCode('daygo:database_error: locked'), 'database_error')
  assert.equal(parseBindingErrorCode({ message: 'daygo:not_capture_owner: readonly' }), 'not_capture_owner')
  assert.equal(parseBindingErrorCode(new Error('plain error')), null)
  assert.equal(parseBindingErrorCode(null), null)
})

test('parseCardSearchResult normalizes nil items and rejects malformed payloads without leaking text', async () => {
  assert.deepEqual(parseCardSearchResult({ items: null, nextCursor: '' }), {
    items: [],
    nextCursor: '',
  })

  const valid = parseCardSearchResult({
    items: [hit(1, '2026-09-11', { matchField: 'appSite' })],
    nextCursor: 'cursor-1',
  })
  assert.equal(valid.items.length, 1)
  assert.equal(valid.items[0]?.matchField, 'appSite')
  assert.equal(valid.nextCursor, 'cursor-1')

  const malformed: Array<{ payload: unknown; field: string }> = [
    { payload: null, field: 'searchResult' },
    { payload: 'secret-text', field: 'searchResult' },
    { payload: { items: [], nextCursor: 123 }, field: 'nextCursor' },
    { payload: { items: 'not-array', nextCursor: '' }, field: 'items' },
    { payload: { items: [null], nextCursor: '' }, field: 'items' },
    { payload: { items: [{ ...hit(1), cardId: 'bad' }], nextCursor: '' }, field: 'cardId' },
    { payload: { items: [{ ...hit(1), day: 42 }], nextCursor: '' }, field: 'day' },
    { payload: { items: [{ ...hit(1), startTs: Number.NaN }], nextCursor: '' }, field: 'startTs' },
    { payload: { items: [{ ...hit(1), endTs: 'later' }], nextCursor: '' }, field: 'endTs' },
    { payload: { items: [{ ...hit(1), category: null }], nextCursor: '' }, field: 'category' },
    { payload: { items: [{ ...hit(1), title: 0 }], nextCursor: '' }, field: 'title' },
    { payload: { items: [{ ...hit(1), snippet: false }], nextCursor: '' }, field: 'snippet' },
    {
      payload: { items: [{ ...hit(1), matchField: 'private-secret-field' }], nextCursor: '' },
      field: 'matchField',
    },
  ]

  for (const entry of malformed) {
    assert.throws(
      () => parseCardSearchResult(entry.payload),
      (error: unknown) =>
        error instanceof Error &&
        error.message === `invalid_binding_payload: ${entry.field}` &&
        !error.message.includes('secret'),
    )
  }

  const previousWindow = globalThis.window
  globalThis.window = {} as unknown as Window & typeof globalThis
  try {
    await assert.rejects(searchCards({ query: 'test' }), TimelineUnavailableError)
  } finally {
    globalThis.window = previousWindow
  }
})

test('search store debounces 250ms and clears results on blank query without calling binding', async (t) => {
  t.mock.timers.enable({ apis: ['setTimeout'] })
  const calls: CardSearchRequestDTO[] = []

  await withBackend(
    {
      SearchCards: async (req: CardSearchRequestDTO): Promise<CardSearchResultDTO> => {
        calls.push(req)
        return { items: [hit(1)], nextCursor: '' }
      },
    },
    async () => {
      setActivePinia(createPinia())
      const store = useSearchStore()

      store.setQuery('   ')
      t.mock.timers.tick(SEARCH_DEBOUNCE_MS + 10)
      await Promise.resolve()
      assert.equal(calls.length, 0)
      assert.equal(store.status, 'empty')

      store.setQuery('a')
      t.mock.timers.tick(100)
      store.setQuery('ap')
      t.mock.timers.tick(100)
      store.setQuery('  api  ')
      assert.equal(calls.length, 0)

      t.mock.timers.tick(SEARCH_DEBOUNCE_MS)
      await new Promise<void>((done) => setImmediate(done))
      assert.equal(calls.length, 1)
      assert.equal(calls[0]?.query, 'api')
      assert.equal(store.items.length, 1)
      assert.equal(store.status, 'results')

      // Clearing to whitespace resets state without issuing a request.
      store.setQuery('   ')
      t.mock.timers.tick(SEARCH_DEBOUNCE_MS)
      await new Promise<void>((done) => setImmediate(done))
      assert.equal(calls.length, 1)
      assert.equal(store.items.length, 0)
      assert.equal(store.status, 'empty')
    },
  )
})

test('search store discards late responses from earlier queries', async (t) => {
  t.mock.timers.enable({ apis: ['setTimeout'] })
  const first = deferred<CardSearchResultDTO>()
  const second = deferred<CardSearchResultDTO>()
  let count = 0

  await withBackend(
    {
      SearchCards: async () => {
        count += 1
        return count === 1 ? first.promise : second.promise
      },
    },
    async () => {
      setActivePinia(createPinia())
      const store = useSearchStore()

      store.setQuery('alpha')
      t.mock.timers.tick(SEARCH_DEBOUNCE_MS)
      await Promise.resolve()

      store.setQuery('beta')
      t.mock.timers.tick(SEARCH_DEBOUNCE_MS)
      await Promise.resolve()

      second.resolve({ items: [hit(20, '2026-09-11', { title: 'Beta result' })], nextCursor: '' })
      await new Promise<void>((done) => setImmediate(done))
      assert.equal(store.items[0]?.cardId, 20)

      first.resolve({ items: [hit(10, '2026-09-11', { title: 'Stale alpha' })], nextCursor: 'stale' })
      await new Promise<void>((done) => setImmediate(done))
      assert.equal(store.items.length, 1)
      assert.equal(store.items[0]?.cardId, 20)
      assert.equal(store.nextCursor, '')
    },
  )
})

test('search store appends paginated results and resets on range or category filter change', async (t) => {
  t.mock.timers.enable({ apis: ['setTimeout'] })
  const calls: CardSearchRequestDTO[] = []

  await withBackend(
    {
      GetDayContext: async (day: string) => ({
        day: day || '2026-09-11',
        standupDay: day || '2026-09-11',
        weekStart: '2026-09-07',
        dayStartTs: 1789070400,
        dayEndTs: 1789156800,
        nowTs: 1789110600,
        timeZone: 'Asia/Shanghai',
        dayBoundaryHour: 4,
      }),
      SearchCards: async (req: CardSearchRequestDTO): Promise<CardSearchResultDTO> => {
        calls.push(req)
        if (req.cursor === 'page-2') {
          return { items: [hit(2, '2026-09-10')], nextCursor: '' }
        }
        if (req.category === 'Design') {
          return { items: [hit(30, '2026-09-09', { category: 'Design' })], nextCursor: '' }
        }
        return { items: [hit(1, '2026-09-11')], nextCursor: 'page-2' }
      },
    },
    async () => {
      setActivePinia(createPinia())
      const store = useSearchStore()

      store.setQuery('spec')
      t.mock.timers.tick(SEARCH_DEBOUNCE_MS)
      await new Promise<void>((done) => setImmediate(done))
      assert.deepEqual(store.items.map((item) => item.cardId), [1])
      assert.equal(store.hasMore, true)

      await store.loadMore()
      assert.deepEqual(store.items.map((item) => item.cardId), [1, 2])
      assert.equal(store.hasMore, false)
      assert.equal(calls[1]?.cursor, 'page-2')

      // Switching to 7d derives fromDay from backend logical day 2026-09-11 via shiftCalendarDate(-6).
      store.setRange('7d')
      await new Promise<void>((done) => setImmediate(done))
      const range7Call = calls[2]
      assert.equal(range7Call?.fromDay, '2026-09-05')
      assert.equal(range7Call?.toDay, '2026-09-11')
      assert.equal(range7Call?.cursor, '')
      assert.deepEqual(store.items.map((item) => item.cardId), [1])

      // Switching to 30d derives fromDay via shiftCalendarDate(-29).
      store.setRange('30d')
      await new Promise<void>((done) => setImmediate(done))
      const range30Call = calls[3]
      assert.equal(range30Call?.fromDay, '2026-08-13')
      assert.equal(range30Call?.toDay, '2026-09-11')
      assert.equal(range30Call?.cursor, '')

      // Changing category resets pagination and forwards the exact stored category name.
      store.setCategory('Design')
      await new Promise<void>((done) => setImmediate(done))
      const catCall = calls[4]
      assert.equal(catCall?.category, 'Design')
      assert.equal(catCall?.cursor, '')
      assert.deepEqual(store.items.map((item) => item.cardId), [30])
    },
  )
})

test('search store maps binding error codes to localized keys across all nine locales', async (t) => {
  t.mock.timers.enable({ apis: ['setTimeout'] })
  const cases: Array<{ cause: unknown; expectedCode: string }> = [
    { cause: new Error('daygo:invalid_argument: query too long'), expectedCode: 'invalid_argument' },
    { cause: new Error('daygo:database_error: busy'), expectedCode: 'database_error' },
    { cause: new TimelineUnavailableError(), expectedCode: 'unavailable' },
    { cause: new Error('unexpected boom'), expectedCode: 'failed' },
  ]

  for (const entry of cases) {
    await withBackend(
      {
        SearchCards: async () => { throw entry.cause },
      },
      async () => {
        setActivePinia(createPinia())
        const store = useSearchStore()
        store.setQuery('notes')
        t.mock.timers.tick(SEARCH_DEBOUNCE_MS)
        await new Promise<void>((done) => setImmediate(done))
        assert.equal(store.errorCode, entry.expectedCode)
        assert.equal(store.status, 'error')
        assert.equal(searchErrorKey(store.errorCode), `timeline.search.error.${entry.expectedCode}`)
      },
    )
  }

  for (const locale of SUPPORTED_LOCALES) {
    const bundle = await loadLocale(locale)
    for (const code of ['invalid_argument', 'database_error', 'unavailable', 'failed'] as const) {
      const key = searchErrorKey(code)
      assert.notEqual(lookupMessage(bundle, key), '', `missing ${key} in ${locale}`)
    }
  }
})
