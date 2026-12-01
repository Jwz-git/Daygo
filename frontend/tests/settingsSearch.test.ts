import assert from 'node:assert/strict'
import { readFileSync, readdirSync } from 'node:fs'
import { join } from 'node:path'
import test from 'node:test'
import { createPinia } from 'pinia'
import { nextTick, ref } from 'vue'

import type { ProviderDTO, SettingsSearchItemDTO } from '../src/api/dto'
import { WAILS_UNAVAILABLE, getSettingsSearchCatalog, searchSettings } from '../src/api/settings'
import { loadLocale } from '../src/locales'
import { useProvidersStore } from '../src/stores/providers'
import {
  buildSettingsSearchMessages,
  collectSettingsSearchKeys,
  createSettingsSearchController,
  expandAncestorDetails,
  findSettingAnchor,
  type SettingAnchorElement,
  type SettingAnchorParent,
} from '../src/views/Settings/settingsSearch'
import { nativeFixtureWindow } from './nativeFixtureWindow'

async function withBackend(backend: Record<string, unknown>, run: () => Promise<void>): Promise<void> {
  const previousWindow = globalThis.window
  globalThis.window = nativeFixtureWindow({ go: { app: { Backend: backend } } } as unknown as Window & typeof globalThis)
  try {
    await run()
  } finally {
    globalThis.window = previousWindow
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

function deferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (reason?: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

const SAMPLE_CATALOG: SettingsSearchItemDTO[] = [
  {
    id: 'theme',
    section: 'general',
    titleKey: 'settings.appearance.theme',
    hintKey: 'settings.appearance.themeDescription',
    keywordKeys: ['settings.appearance.themeOption.light', 'settings.appearance.themeOption.dark'],
  },
  {
    id: 'add-ai-service',
    section: 'providers',
    titleKey: 'settings.providers.add',
    hintKey: '',
    keywordKeys: ['settings.providers.columnApi', 'settings.providers.form.apiKey'],
  },
  {
    id: 'capture-interval',
    section: 'storage',
    titleKey: 'settings.storage.interval',
    hintKey: 'settings.storage.intervalHint',
    keywordKeys: [],
  },
  {
    id: 'database-size',
    section: 'storage',
    titleKey: 'settings.storage.diagnostics.databaseSize',
    hintKey: '',
    keywordKeys: [],
  },
]

test('settings search bindings normalize null arrays, preserve order and validate sections', async () => {
  await withBackend({
    GetSettingsSearchCatalog: async () => null,
    SearchSettings: async () => null,
  }, async () => {
    assert.deepEqual(await getSettingsSearchCatalog(), [])
    assert.deepEqual(await searchSettings('theme', {}), [])
  })

  await withBackend({
    SearchSettings: async () => [
      { id: 'database-size', section: 'storage', titleKey: 'settings.storage.diagnostics.databaseSize' },
      { id: 'theme', section: 'general', titleKey: 'settings.appearance.theme', hintKey: 'settings.appearance.themeDescription', keywordKeys: null },
    ],
  }, async () => {
    const items = await searchSettings('query', {})
    assert.deepEqual(items.map((item) => item.id), ['database-size', 'theme'])
    assert.equal(items[0]?.hintKey, '')
    assert.deepEqual(items[0]?.keywordKeys, [])
    assert.deepEqual(items[1]?.keywordKeys, [])
  })

  await withBackend({
    GetSettingsSearchCatalog: async () => [{ id: 'x', section: 'invented', titleKey: 'settings.title' }],
  }, async () => {
    await assert.rejects(getSettingsSearchCatalog(), /invalid_binding_payload: section/)
  })

  const previousWindow = globalThis.window
  globalThis.window = undefined as unknown as Window & typeof globalThis
  try {
    await assert.rejects(getSettingsSearchCatalog(), (err: unknown) => err instanceof Error && err.message === WAILS_UNAVAILABLE)
    await assert.rejects(searchSettings('a', {}), (err: unknown) => err instanceof Error && err.message === WAILS_UNAVAILABLE)
  } finally {
    globalThis.window = previousWindow
  }
})

test('every backend catalog item has a matching data-setting-id anchor and valid i18n keys', async () => {
  const goSource = readFileSync(join(process.cwd(), '../internal/app/settings_search.go'), 'utf8')
  const catalogEntries = [...goSource.matchAll(/searchItem\(\s*"([^"]+)"\s*,\s*"([^"]+)"\s*,\s*"([^"]+)"\s*,\s*"([^"]*)"([^)]*)\)/g)]
  assert.ok(catalogEntries.length >= 40, `expected full backend catalog, parsed ${catalogEntries.length}`)

  const settingsDir = join(process.cwd(), 'src/views/Settings')
  const vueSources = readdirSync(settingsDir)
    .filter((name) => name.endsWith('.vue'))
    .map((name) => readFileSync(join(settingsDir, name), 'utf8'))
    .join('\n')
  const anchorIds = new Set([...vueSources.matchAll(/data-setting-id="([^"]+)"/g)].map((match) => match[1]))

  const zhBundle = await loadLocale('zh-CN')
  const enBundle = await loadLocale('en')

  for (const [, , id, titleKey, hintKey, rest] of catalogEntries) {
    assert.ok(anchorIds.has(id), `missing data-setting-id="${id}" in Settings views`)
    const keys = [titleKey, ...(hintKey !== '' ? [hintKey] : []), ...[...rest.matchAll(/"([^"]+)"/g)].map((m) => m[1])]
    for (const key of keys) {
      assert.notEqual(lookupMessage(zhBundle, key), '', `missing zh-CN translation for ${key}`)
      assert.notEqual(lookupMessage(enBundle, key), '', `missing en translation for ${key}`)
    }
  }
})

test('message builder resolves catalog keys and switches cleanly across locales', async (t) => {
  t.mock.timers.enable({ apis: ['setTimeout'] })
  const zhBundle = await loadLocale('zh-CN')
  const enBundle = await loadLocale('en')
  const bundles: Record<string, unknown> = { 'zh-CN': zhBundle, en: enBundle }
  const locale = ref('zh-CN')

  const calls: Array<{ query: string; messages: Record<string, string> }> = []
  const controller = createSettingsSearchController({
    locale,
    translate: (key) => lookupMessage(bundles[locale.value], key),
    loadCatalog: async () => SAMPLE_CATALOG,
    search: async (query, messages) => {
      calls.push({ query, messages: { ...messages } })
      return SAMPLE_CATALOG.filter((item) => {
        const text = [item.titleKey, item.hintKey, ...item.keywordKeys]
          .filter((key) => key !== '')
          .map((key) => messages[key] ?? '')
          .join(' ')
          .toLowerCase()
        return text.includes(query.toLowerCase())
      })
    },
  })

  try {
    const keys = collectSettingsSearchKeys(SAMPLE_CATALOG)
    assert.ok(keys.includes('settings.appearance.themeOption.dark'))
    assert.ok(keys.includes('settings.storage.interval'))
    assert.ok(keys.includes('settings.storage.diagnostics.databaseSize'))

    const zhMessages = buildSettingsSearchMessages(SAMPLE_CATALOG, (key) => lookupMessage(zhBundle, key))
    assert.equal(zhMessages['settings.storage.interval'], '截图间隔')
    assert.equal(zhMessages['settings.appearance.themeOption.dark'], '深色')
    assert.equal(zhMessages['settings.storage.diagnostics.databaseSize'], '数据库大小')
    assert.ok(zhMessages['settings.providers.columnApi']?.includes('API Key'))

    controller.setQuery('深色')
    t.mock.timers.runAll()
    await new Promise((resolve) => setImmediate(resolve))
    assert.deepEqual(controller.results.value.map((item) => item.id), ['theme'])
    assert.equal(controller.open.value, true)

    // Switch language while popover is open: messages rebuild and query refreshes.
    const visible = controller.results.value[0]!
    locale.value = 'en'
    assert.equal(controller.canChoose(visible), false)
    await nextTick()
    await new Promise((resolve) => setImmediate(resolve))
    assert.equal(controller.messages.value['settings.appearance.themeOption.dark'], 'Dark')
    assert.equal(controller.open.value, true)
    assert.deepEqual(controller.results.value, [])
    assert.equal(calls.at(-1)?.messages['settings.storage.interval'], 'Capture interval')

    // Searching in English now matches the English labels.
    controller.setQuery('Dark')
    t.mock.timers.runAll()
    await new Promise((resolve) => setImmediate(resolve))
    assert.deepEqual(controller.results.value.map((item) => item.id), ['theme'])

    // Switching language while closed refreshes in the background without popping open.
    controller.close()
    locale.value = 'zh-CN'
    await nextTick()
    await new Promise((resolve) => setImmediate(resolve))
    assert.equal(controller.open.value, false)
    assert.equal(controller.messages.value['settings.appearance.theme'], '主题')
  } finally {
    controller.dispose()
  }
})

test('rapid queries keep only the latest response and clear cancels in-flight updates', async (t) => {
  t.mock.timers.enable({ apis: ['setTimeout'] })
  const locale = ref('zh-CN')
  const first = deferred<SettingsSearchItemDTO[]>()
  const second = deferred<SettingsSearchItemDTO[]>()
  const third = deferred<SettingsSearchItemDTO[]>()
  const pending = [first, second, third]
  let callIndex = 0

  const controller = createSettingsSearchController({
    locale,
    translate: (key) => key,
    loadCatalog: async () => SAMPLE_CATALOG,
    search: () => pending[callIndex++]!.promise,
  })

  try {
    await controller.preload()
    controller.setQuery('截')
    t.mock.timers.runAll()
    controller.setQuery('截图间隔')
    t.mock.timers.runAll()

    // Second request finishes before the first; stale first must be ignored.
    second.resolve([SAMPLE_CATALOG[2]!])
    await new Promise((resolve) => setImmediate(resolve))
    assert.deepEqual(controller.results.value.map((item) => item.id), ['capture-interval'])
    assert.equal(controller.status.value, 'ready')

    first.resolve([SAMPLE_CATALOG[0]!, SAMPLE_CATALOG[1]!])
    await new Promise((resolve) => setImmediate(resolve))
    assert.deepEqual(controller.results.value.map((item) => item.id), ['capture-interval'])

    controller.close()
    controller.focus()
    assert.equal(controller.activeResult()?.id, 'capture-interval')
    assert.equal(callIndex, 2, 'reopening an unchanged query reuses its results')

    // Start a third search then clear before it fails; error must be ignored.
    const visible = controller.results.value[0]!
    controller.setQuery('API Key')
    assert.deepEqual(controller.results.value, [], 'navigable results must disappear as soon as the input changes')
    assert.equal(controller.activeResult(), null, 'must not activate stale result while loading')
    assert.equal(controller.canChoose(visible), false)
    t.mock.timers.runAll()
    controller.clear()
    third.reject(new Error('network_failed'))
    await new Promise((resolve) => setImmediate(resolve))
    assert.equal(controller.status.value, 'idle')
    assert.equal(controller.open.value, false)
    assert.deepEqual(controller.results.value, [])
  } finally {
    controller.dispose()
  }
})

test('fast typing sends one search and composition immediately invalidates displayed results', async (t) => {
  t.mock.timers.enable({ apis: ['setTimeout'] })
  const queries: string[] = []
  const controller = createSettingsSearchController({
    locale: ref('zh-CN'),
    translate: (key) => key,
    loadCatalog: async () => SAMPLE_CATALOG,
    search: async (query) => {
      queries.push(query)
      return [SAMPLE_CATALOG[2]!]
    },
  })

  try {
    await controller.preload()
    controller.setQuery('截')
    controller.setQuery('截图')
    controller.setQuery('截图间隔')
    assert.deepEqual(queries, [])
    t.mock.timers.runAll()
    await new Promise((resolve) => setImmediate(resolve))
    assert.deepEqual(queries, ['截图间隔'])
    assert.equal(controller.activeResult()?.id, 'capture-interval')

    controller.onCompositionStart()
    assert.deepEqual(controller.results.value, [])
    assert.equal(controller.activeResult(), null)
    controller.setQuery('shuju', true)
    t.mock.timers.runAll()
    assert.deepEqual(queries, ['截图间隔'])

    controller.onCompositionEnd('数据库大小')
    controller.setQuery('数据库大小')
    t.mock.timers.runAll()
    await new Promise((resolve) => setImmediate(resolve))
    assert.deepEqual(queries, ['截图间隔', '数据库大小'])
  } finally {
    controller.dispose()
  }
})

test('IME composition defers search until compositionend and blocks Enter activation', async (t) => {
  t.mock.timers.enable({ apis: ['setTimeout'] })
  const locale = ref('zh-CN')
  const queries: string[] = []
  const controller = createSettingsSearchController({
    locale,
    translate: (key) => key,
    loadCatalog: async () => SAMPLE_CATALOG,
    search: async (query) => {
      queries.push(query)
      return [SAMPLE_CATALOG[2]!]
    },
  })

  try {
    await controller.preload()
    controller.onCompositionStart()
    controller.setQuery('jietu', true)
    t.mock.timers.runAll()
    await new Promise((resolve) => setImmediate(resolve))
    assert.deepEqual(queries, [])
    assert.equal(controller.activeResult(), null)

    controller.onCompositionEnd('截图间隔')
    t.mock.timers.runAll()
    await new Promise((resolve) => setImmediate(resolve))
    assert.deepEqual(queries, ['截图间隔'])
    assert.equal(controller.activeResult()?.id, 'capture-interval')
  } finally {
    controller.dispose()
  }
})

test('keyboard navigation wraps selection and error state recovers on retry', async (t) => {
  t.mock.timers.enable({ apis: ['setTimeout'] })
  const locale = ref('zh-CN')
  let shouldFailCatalog = true
  let shouldFailSearch = true

  const controller = createSettingsSearchController({
    locale,
    translate: (key) => key,
    loadCatalog: async () => {
      if (shouldFailCatalog) throw new Error('catalog failed')
      return SAMPLE_CATALOG
    },
    search: async () => {
      if (shouldFailSearch) throw new Error('search failed')
      return [SAMPLE_CATALOG[1]!, SAMPLE_CATALOG[2]!, SAMPLE_CATALOG[3]!]
    },
  })

  try {
    controller.setQuery('a')
    t.mock.timers.runAll()
    await new Promise((resolve) => setImmediate(resolve))
    assert.equal(controller.status.value, 'error')
    assert.equal(controller.open.value, true)

    shouldFailCatalog = false
    await controller.retry()
    assert.equal(controller.status.value, 'error')

    shouldFailSearch = false
    await controller.retry()
    assert.equal(controller.status.value, 'ready')
    assert.equal(controller.activeIndex.value, 0)
    assert.equal(controller.activeResult()?.id, 'add-ai-service')

    controller.moveActive(1)
    assert.equal(controller.activeResult()?.id, 'capture-interval')
    controller.moveActive(1)
    assert.equal(controller.activeResult()?.id, 'database-size')
    controller.moveActive(1)
    assert.equal(controller.activeResult()?.id, 'add-ai-service')
    controller.moveActive(-1)
    assert.equal(controller.activeResult()?.id, 'database-size')

    controller.close()
    assert.equal(controller.activeResult(), null)
    controller.moveActive(1)
    assert.equal(controller.open.value, true)
    assert.equal(controller.activeResult()?.id, 'add-ai-service')
  } finally {
    controller.dispose()
  }
})

test('routing location can await a provider hydration already started by the settings pane', async () => {
  const response = deferred<ProviderDTO[]>()
  const provider: ProviderDTO = {
    id: 'fixture', displayName: 'Fixture', protocol: 'openai', endpoint: 'https://example.invalid/v1',
    models: ['model'], maxImages: 0, userAgent: '', hasSecret: false,
  }
  await withBackend({
    ListProviders: () => response.promise,
    GetProviderRouting: async () => ({ chain: [] }),
  }, async () => {
    const store = useProvidersStore(createPinia())
    const pane = store.hydrate()
    let resultIsEmpty: boolean | undefined
    const locate = store.hydrate().then(() => { resultIsEmpty = store.isEmpty })
    await new Promise((resolve) => setImmediate(resolve))
    assert.equal(resultIsEmpty, undefined)
    response.resolve([provider])
    await Promise.all([pane, locate])
    assert.equal(resultIsEmpty, false)
  })
})

test('anchor resolution opens ancestor details and falls back to parent group when unrendered', () => {
  interface MockNode extends SettingAnchorElement, SettingAnchorParent {
    id: string
  }

  const makeNode = (id: string, tagName: string, parent: SettingAnchorParent | null = null, open?: boolean): MockNode => ({
    id,
    tagName,
    open,
    parentElement: parent,
    getAttribute: (name: string) => (name === 'data-setting-id' ? id : null),
  })

  const diagnosticsDetails = makeNode('diagnostics', 'DETAILS', null, false)
  const diagnosticsBody: SettingAnchorParent = { tagName: 'DIV', parentElement: diagnosticsDetails }
  const databaseSizeRow = makeNode('database-size', 'SECTION', diagnosticsBody)
  const aiServicesHead = makeNode('ai-services', 'HEADER', null)
  const softwareUpdateGroup = makeNode('software-update', 'SECTION', null)

  const container = {
    querySelectorAll: () => [diagnosticsDetails, databaseSizeRow, aiServicesHead, softwareUpdateGroup],
  }

  // Diagnostic detail row expands its collapsed ancestor <details>.
  const dbAnchor = findSettingAnchor(container, 'database-size')
  assert.equal(dbAnchor?.matchedId, 'database-size')
  assert.equal(dbAnchor?.exact, true)
  assert.equal(diagnosticsDetails.open, false)
  assert.equal(expandAncestorDetails(dbAnchor!.element), true)
  assert.equal(diagnosticsDetails.open, true)

  // Selecting the <details> group itself does not force-open it.
  diagnosticsDetails.open = false
  const diagAnchor = findSettingAnchor(container, 'diagnostics')
  assert.equal(diagAnchor?.matchedId, 'diagnostics')
  assert.equal(expandAncestorDetails(diagAnchor!.element), false)
  assert.equal(diagnosticsDetails.open, false)

  // Unrendered targets fall back to their parent group.
  const routingFallback = findSettingAnchor(container, 'model-order')
  assert.equal(routingFallback?.matchedId, 'ai-services')
  assert.equal(routingFallback?.exact, false)

  const updaterFallback = findSettingAnchor(container, 'automatic-updates')
  assert.equal(updaterFallback?.matchedId, 'software-update')
  assert.equal(updaterFallback?.exact, false)

  // Missing target and missing parent returns null (section top fallback).
  assert.equal(findSettingAnchor(container, 'local-tools'), null)
})
