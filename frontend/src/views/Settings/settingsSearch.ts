import { ref, watch, type Ref } from 'vue'

import type { SettingsSearchItemDTO } from '@/api/dto'

export type SettingsSearchStatus = 'idle' | 'loading' | 'ready' | 'error'

const SEARCH_DEBOUNCE_MS = 120

/**
 * Parent group fallbacks for settings targets that may not currently be
 * mounted in the DOM (for example, routing order before any provider exists,
 * updater rows when the updater is unavailable, or Windows-only rows).
 */
export const SETTING_FALLBACK_PARENT: Readonly<Record<string, string>> = {
  theme: 'general-settings',
  'interface-language': 'general-settings',
  'launch-at-login': 'general-settings',
  'journal-reminder': 'general-settings',
  'test-tools': 'general-settings',
  'automatic-updates': 'software-update',
  'check-updates': 'software-update',
  'installed-apps': 'screen-privacy',
  'blocked-apps': 'screen-privacy',
  'add-ai-service': 'ai-services',
  'model-playground': 'ai-services',
  'model-order': 'ai-services',
  'capture-interval': 'recording-quality',
  'capture-height': 'recording-quality',
  'storage-usage': 'recording-storage',
  'storage-limit': 'recording-storage',
  'move-recording-directory': 'recording-directory',
  'database-status': 'diagnostics',
  'native-service': 'diagnostics',
  'capture-owner': 'diagnostics',
  'last-capture': 'diagnostics',
  'skipped-cards': 'diagnostics',
  'pending-batches': 'diagnostics',
  'failed-batches': 'diagnostics',
  'database-size': 'diagnostics',
  'slow-queries': 'diagnostics',
  'query-errors': 'diagnostics',
  'busy-errors': 'diagnostics',
  'maintenance-errors': 'diagnostics',
  'window-release': 'diagnostics',
}

export function fallbackChainOf(id: string): string[] {
  const chain: string[] = []
  const seen = new Set<string>()
  let current: string | undefined = id
  while (current !== undefined && current !== '' && !seen.has(current)) {
    seen.add(current)
    chain.push(current)
    current = SETTING_FALLBACK_PARENT[current]
  }
  return chain
}

export function collectSettingsSearchKeys(catalog: readonly SettingsSearchItemDTO[]): string[] {
  const keys = new Set<string>()
  for (const item of catalog) {
    if (item.titleKey !== '') keys.add(item.titleKey)
    if (item.hintKey !== '') keys.add(item.hintKey)
    for (const key of item.keywordKeys) {
      if (key !== '') keys.add(key)
    }
  }
  return [...keys]
}

export function buildSettingsSearchMessages(
  catalog: readonly SettingsSearchItemDTO[],
  translate: (key: string) => string,
): Record<string, string> {
  const messages: Record<string, string> = {}
  for (const key of collectSettingsSearchKeys(catalog)) {
    messages[key] = translate(key)
  }
  return messages
}

export interface SettingAnchorParent {
  tagName: string
  open?: boolean
  parentElement: SettingAnchorParent | null
}

export interface SettingAnchorElement {
  getAttribute(name: string): string | null
  parentElement: SettingAnchorParent | null
}

export interface ResolvedSettingAnchor<E extends SettingAnchorElement = SettingAnchorElement> {
  element: E
  matchedId: string
  exact: boolean
}

/**
 * Finds the exact [data-setting-id] inside a rendered section pane, or falls
 * back along SETTING_FALLBACK_PARENT when the target row is not mounted.
 */
export function findSettingAnchor<E extends SettingAnchorElement>(
  container: { querySelectorAll(selector: string): Iterable<E> },
  id: string,
): ResolvedSettingAnchor<E> | null {
  const byId = new Map<string, E>()
  for (const element of container.querySelectorAll('[data-setting-id]')) {
    const value = element.getAttribute('data-setting-id')
    if (value !== null && value !== '' && !byId.has(value)) byId.set(value, element)
  }
  for (const candidate of fallbackChainOf(id)) {
    const element = byId.get(candidate)
    if (element !== undefined) {
      return { element, matchedId: candidate, exact: candidate === id }
    }
  }
  return null
}

/**
 * Opens any collapsed ancestor <details> so nested rows (such as diagnostics
 * metrics) become visible before scrolling and highlighting.
 */
export function expandAncestorDetails(element: SettingAnchorElement): boolean {
  let expanded = false
  let current = element.parentElement
  while (current !== null) {
    if (current.tagName.toUpperCase() === 'DETAILS' && current.open !== true) {
      current.open = true
      expanded = true
    }
    current = current.parentElement
  }
  return expanded
}

export interface SettingsSearchControllerOptions {
  locale: Ref<string>
  translate: (key: string) => string
  loadCatalog: () => Promise<SettingsSearchItemDTO[]>
  search: (query: string, messages: Record<string, string>) => Promise<SettingsSearchItemDTO[]>
}

export function createSettingsSearchController(options: SettingsSearchControllerOptions) {
  const query = ref('')
  const open = ref(false)
  const status = ref<SettingsSearchStatus>('idle')
  const results = ref<SettingsSearchItemDTO[]>([])
  const activeIndex = ref(-1)
  const composing = ref(false)
  const messages = ref<Record<string, string>>({})

  let catalog: SettingsSearchItemDTO[] | null = null
  let catalogPromise: Promise<SettingsSearchItemDTO[]> | null = null
  let messagesLocale = ''
  let searchTimer: ReturnType<typeof setTimeout> | null = null
  let requestSeq = 0
  let disposed = false

  function rebuildMessages(): Record<string, string> {
    if (catalog === null) return messages.value
    const next = buildSettingsSearchMessages(catalog, options.translate)
    messages.value = next
    messagesLocale = options.locale.value
    return next
  }

  async function ensureCatalog(): Promise<SettingsSearchItemDTO[]> {
    if (catalog !== null) {
      if (messagesLocale !== options.locale.value) rebuildMessages()
      return catalog
    }
    if (catalogPromise === null) {
      catalogPromise = options.loadCatalog().then(
        (loaded) => {
          catalog = loaded
          rebuildMessages()
          return loaded
        },
        (error: unknown) => {
          catalogPromise = null
          throw error
        },
      )
    }
    const loaded = await catalogPromise
    if (messagesLocale !== options.locale.value) rebuildMessages()
    return loaded
  }

  function invalidateResults(): void {
    if (searchTimer !== null) {
      clearTimeout(searchTimer)
      searchTimer = null
    }
    requestSeq += 1
    results.value = []
    activeIndex.value = -1
  }

  async function startSearch(openPopover: boolean, debounce = false): Promise<void> {
    if (disposed) return
    invalidateResults()
    const trimmed = query.value.trim()
    if (trimmed === '') {
      status.value = 'idle'
      open.value = false
      return
    }

    if (openPopover) open.value = true
    status.value = 'loading'
    const seq = requestSeq
    if (debounce) {
      searchTimer = setTimeout(() => {
        searchTimer = null
        void runSearch(trimmed, seq)
      }, SEARCH_DEBOUNCE_MS)
      return
    }
    await runSearch(trimmed, seq)
  }

  async function runSearch(trimmed: string, seq: number): Promise<void> {
    try {
      if (catalog === null) {
        await ensureCatalog()
        if (disposed || seq !== requestSeq) return
      }
      const localized = messagesLocale === options.locale.value ? messages.value : rebuildMessages()
      const matched = await options.search(trimmed, localized)
      if (disposed || seq !== requestSeq) return
      results.value = matched
      activeIndex.value = matched.length > 0 ? 0 : -1
      status.value = 'ready'
    } catch {
      if (disposed || seq !== requestSeq) return
      status.value = 'error'
    }
  }

  function preload(): Promise<void> {
    return ensureCatalog().then(
      () => undefined,
      () => undefined,
    )
  }

  function setQuery(next: string, isComposing = false): void {
    if (isComposing && !composing.value) onCompositionStart()
    if (next === query.value) {
      focus()
      return
    }
    query.value = next
    if (!composing.value) void startSearch(true, true)
  }

  function onCompositionStart(): void {
    composing.value = true
    invalidateResults()
    status.value = 'idle'
  }

  function onCompositionEnd(committed: string): void {
    composing.value = false
    query.value = committed
    void startSearch(true, true)
  }

  function clear(): void {
    invalidateResults()
    composing.value = false
    query.value = ''
    status.value = 'idle'
    open.value = false
  }

  function retry(): Promise<void> {
    return startSearch(true)
  }

  function focus(): void {
    if (composing.value || query.value.trim() === '') return
    open.value = true
    if (status.value === 'idle') void startSearch(true)
  }

  function close(): void {
    open.value = false
  }

  function setActiveIndex(index: number): void {
    if (index >= 0 && index < results.value.length) activeIndex.value = index
  }

  function moveActive(step: 1 | -1): void {
    if (composing.value || query.value.trim() === '') return
    const count = results.value.length
    if (!open.value) {
      focus()
      if (count > 0) activeIndex.value = step === 1 ? 0 : count - 1
      return
    }
    if (count === 0) return
    if (activeIndex.value < 0) {
      activeIndex.value = step === 1 ? 0 : count - 1
      return
    }
    activeIndex.value = (activeIndex.value + step + count) % count
  }

  function canChoose(item: SettingsSearchItemDTO): boolean {
    return open.value && !composing.value && status.value === 'ready' && results.value.includes(item)
  }

  function activeResult(): SettingsSearchItemDTO | null {
    const item = results.value[activeIndex.value]
    return item !== undefined && canChoose(item) ? item : null
  }

  const stopLocaleWatch = watch(
    () => options.locale.value,
    () => {
      if (catalog !== null) rebuildMessages()
      if (query.value.trim() !== '' && !composing.value) {
        void startSearch(open.value)
      }
    },
    { flush: 'sync' },
  )

  function dispose(): void {
    disposed = true
    invalidateResults()
    stopLocaleWatch()
  }

  return {
    query,
    open,
    status,
    results,
    activeIndex,
    composing,
    messages,
    preload,
    setQuery,
    onCompositionStart,
    onCompositionEnd,
    clear,
    retry,
    focus,
    close,
    setActiveIndex,
    moveActive,
    canChoose,
    activeResult,
    dispose,
  }
}
