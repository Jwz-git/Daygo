import { foldAscii, splitSearchTerms } from '@/lib/searchHighlight'
import type {
  CapabilitiesDTO,
  CardSearchHitDTO,
  DailyRecapDTO,
  DayContextDTO,
  SettingsDTO,
  SettingsPatch,
  TimelineDayDTO,
  WeeklyDashboardDTO,
} from '@/api/dto'

export interface TimelineDevelopmentFixture {
  context: DayContextDTO
  day: TimelineDayDTO
  capabilities: CapabilitiesDTO
}

export interface DailyDevelopmentFixture {
  context: DayContextDTO
  timeline: TimelineDayDTO
  recap: DailyRecapDTO
  capabilities: CapabilitiesDTO
}

export interface WeeklyDevelopmentFixture {
  dashboard: WeeklyDashboardDTO
}

export const TEST_DATA_QUERY_KEY = 'testData'

function explicitDevelopmentTestData(href: string): boolean | null {
  try {
    const url = new URL(href)
    const hashQuery = url.hash.includes('?') ? url.hash.slice(url.hash.indexOf('?') + 1) : ''
    const value = new URLSearchParams(hashQuery).get(TEST_DATA_QUERY_KEY)
      ?? url.searchParams.get(TEST_DATA_QUERY_KEY)
    if (value === 'off' || value === 'false' || value === '0') return false
    if (value === 'on' || value === 'true' || value === '1') return true
  } catch {
    // Invalid URLs have no explicit selection.
  }
  return null
}

/**
 * Keep an explicit choice while the SPA changes routes and drops the query.
 * Each browser page owns one selector, so separate tabs can exercise both
 * states concurrently without persistent storage or cross-test leakage.
 */
export function createDevelopmentTestDataSelector(
  isDevelopment: boolean,
): (href: string) => boolean {
  let selected = true
  return (href: string) => {
    if (!isDevelopment) return false
    selected = explicitDevelopmentTestData(href) ?? selected
    return selected
  }
}

let selectDevelopmentTestData: ((href: string) => boolean) | null = null

export function canUseDevelopmentTestData(): boolean {
  selectDevelopmentTestData ??= createDevelopmentTestDataSelector(import.meta.env.DEV)
  return selectDevelopmentTestData(window.location.href)
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null
}

function isTimelineFixture(value: unknown): value is TimelineDevelopmentFixture {
  if (!isRecord(value) || !isRecord(value.context) || !isRecord(value.day)) return false
  if (!isRecord(value.capabilities)) return false

  return (
    typeof value.context.day === 'string' &&
    typeof value.context.dayStartTs === 'number' &&
    typeof value.context.dayEndTs === 'number' &&
    Array.isArray(value.day.cards) &&
    Array.isArray(value.day.categories) &&
    Array.isArray(value.day.failures) &&
    Array.isArray(value.day.processingRanges) &&
    typeof value.capabilities.canWrite === 'boolean'
  )
}

function isDailyFixture(value: unknown): value is DailyDevelopmentFixture {
  if (!isRecord(value) || !isRecord(value.context) || !isRecord(value.timeline)) return false
  if (!isRecord(value.recap) || !isRecord(value.capabilities)) return false

  return (
    typeof value.context.day === 'string' &&
    typeof value.context.standupDay === 'string' &&
    typeof value.context.dayStartTs === 'number' &&
    typeof value.context.dayEndTs === 'number' &&
    Array.isArray(value.timeline.cards) &&
    Array.isArray(value.timeline.categories) &&
    typeof value.recap.standupDay === 'string' &&
    Array.isArray(value.recap.highlights) &&
    Array.isArray(value.recap.tasks) &&
    typeof value.recap.blockersBody === 'string' &&
    typeof value.capabilities.canWrite === 'boolean'
  )
}

function isWeeklyFixture(value: unknown): value is WeeklyDevelopmentFixture {
  if (!isRecord(value) || !isRecord(value.dashboard)) return false

  const dashboard = value.dashboard
  if (!Array.isArray(dashboard.categories) || !Array.isArray(dashboard.days)) return false
  if (!isRecord(dashboard.insights)) return false

  return (
    typeof dashboard.weekStart === 'string' &&
    typeof dashboard.weekStartTs === 'number' &&
    typeof dashboard.weekEndTs === 'number' &&
    typeof dashboard.trackedMinutes === 'number' &&
    typeof dashboard.focusMinutes === 'number' &&
    dashboard.categories.every(
      (category) =>
        isRecord(category) &&
        typeof category.name === 'string' &&
        typeof category.minutes === 'number' &&
        typeof category.share === 'number' &&
        typeof category.colorHex === 'string',
    ) &&
    dashboard.days.every(
      (day) =>
        isRecord(day) &&
        typeof day.day === 'string' &&
        typeof day.trackedMinutes === 'number' &&
        typeof day.focusMinutes === 'number' &&
        Array.isArray(day.categories) &&
        Array.isArray(day.segments) &&
        day.segments.every(
          (segment) =>
            isRecord(segment) &&
            typeof segment.startTs === 'number' &&
            typeof segment.endTs === 'number' &&
            typeof segment.category === 'string' &&
            typeof segment.isIdle === 'boolean',
        ),
    ) &&
    typeof dashboard.insights.longestFocusMinutes === 'number' &&
    typeof dashboard.insights.longestFocusDay === 'string' &&
    typeof dashboard.insights.peakHour === 'number' &&
    typeof dashboard.insights.mostActiveDay === 'string' &&
    typeof dashboard.insights.activeDays === 'number'
  )
}

function isSettingsFixture(value: unknown): value is SettingsDTO {
  if (!isRecord(value) || !isRecord(value.capture) || !isRecord(value.llm)) return false
  if (!isRecord(value.privacy) || !isRecord(value.storage) || !isRecord(value.appearance) || !isRecord(value.system)) return false
  if (!isRecord(value.notifications)) return false

  return (
    typeof value.capture.intervalSeconds === 'number' &&
    typeof value.capture.captureHeight === 'number' &&
    Array.isArray(value.privacy.blockedApplicationIds) &&
    typeof value.storage.recordingsLimitBytes === 'number' &&
    typeof value.appearance.theme === 'string' &&
    typeof value.appearance.language === 'string' &&
    typeof value.notifications.journalReminderEnabled === 'boolean' &&
    typeof value.notifications.journalReminderTime === 'string' &&
    typeof value.system.launchAtLogin === 'boolean' &&
    typeof value.system.showDockIcon === 'boolean' &&
    typeof value.system.agentEditsEnabled === 'boolean' &&
    typeof value.system.mcpHttpEnabled === 'boolean' &&
    typeof value.system.testToolsEnabled === 'boolean' &&
    typeof value.system.onboardingCompleted === 'boolean'
  )
}

/**
 * Applies a patch to a development fixture state. Dev-browser only: it stands in
 * for the backend's normalize-and-clamp step, but does not replicate it — the
 * real authority is always the value returned by the actual bindings.
 */
export function applyDevelopmentSettingsPatch(
  current: SettingsDTO,
  patch: SettingsPatch,
): SettingsDTO {
  const next: SettingsDTO = {
    capture: { ...current.capture },
    privacy: { blockedApplicationIds: [...current.privacy.blockedApplicationIds] },
    storage: { ...current.storage },
    appearance: { ...current.appearance },
    llm: { ...current.llm },
    chat: { ...current.chat },
    notifications: { ...current.notifications },
    system: { ...current.system },
  }
  if (patch.intervalSeconds !== undefined) next.capture.intervalSeconds = patch.intervalSeconds
  if (patch.captureHeight !== undefined) next.capture.captureHeight = patch.captureHeight
  if (patch.blockedApplicationIds !== undefined) {
    next.privacy.blockedApplicationIds = [...patch.blockedApplicationIds]
  }
  if (patch.theme !== undefined) next.appearance.theme = patch.theme
  if (patch.language !== undefined) next.appearance.language = patch.language
  if (patch.showTokenUsage !== undefined) next.llm.showTokenUsage = patch.showTokenUsage
  if (patch.recordingsLimitBytes !== undefined) {
    next.storage.recordingsLimitBytes = patch.recordingsLimitBytes
  }
  if (patch.launchAtLogin !== undefined) next.system.launchAtLogin = patch.launchAtLogin
  if (patch.showDockIcon !== undefined) next.system.showDockIcon = patch.showDockIcon
  if (patch.mcpHttpEnabled !== undefined) next.system.mcpHttpEnabled = patch.mcpHttpEnabled
  if (patch.agentEditsEnabled !== undefined) next.system.agentEditsEnabled = patch.agentEditsEnabled
  if (patch.testToolsEnabled !== undefined) next.system.testToolsEnabled = patch.testToolsEnabled
  if (patch.onboardingCompleted !== undefined) next.system.onboardingCompleted = patch.onboardingCompleted
  if (patch.chatMemory !== undefined) next.chat.memory = patch.chatMemory
  if (patch.journalReminderEnabled !== undefined) {
    next.notifications.journalReminderEnabled = patch.journalReminderEnabled
  }
  if (patch.journalReminderTime !== undefined) {
    next.notifications.journalReminderTime = patch.journalReminderTime
  }
  return next
}

async function fetchDevelopmentFixture<T>(
  path: string,
  validate: (value: unknown) => value is T,
): Promise<T | null> {
  if (!import.meta.env.DEV || !canUseDevelopmentTestData()) return null

  try {
    const response = await fetch(path, { cache: 'no-store' })
    if (!response.ok) return null
    const raw: unknown = await response.json()
    return validate(raw) ? raw : null
  } catch {
    return null
  }
}

/**
 * Browser/Wails development fallback only. Vite serves the payload from
 * frontend/dev-fixtures; that directory is outside src and never enters the
 * production bundle. A malformed or missing fixture quietly preserves the
 * normal "capability unavailable" state.
 */
export async function getTimelineDevelopmentFixture(): Promise<TimelineDevelopmentFixture | null> {
  return fetchDevelopmentFixture('/__daygo_dev__/timeline', isTimelineFixture)
}

export async function getDailyDevelopmentFixture(): Promise<DailyDevelopmentFixture | null> {
  return fetchDevelopmentFixture('/__daygo_dev__/daily', isDailyFixture)
}

export async function getWeeklyDevelopmentFixture(): Promise<WeeklyDevelopmentFixture | null> {
  return fetchDevelopmentFixture('/__daygo_dev__/weekly', isWeeklyFixture)
}

export async function getSettingsDevelopmentFixture(): Promise<SettingsDTO | null> {
  return fetchDevelopmentFixture('/__daygo_dev__/settings', isSettingsFixture)
}

function isApplicationNamesFixture(value: unknown): value is Record<string, string> {
  return isRecord(value) && Object.values(value).every((name) => typeof name === 'string')
}

/**
 * Bundle identifier to display name for the dev-browser privacy list. The real
 * native layer resolves names and icons; this fixture only keeps the settings
 * screen renderable outside the Wails app.
 */
export async function getApplicationNamesDevelopmentFixture(): Promise<Record<string, string> | null> {
  return fetchDevelopmentFixture('/__daygo_dev__/applications', isApplicationNamesFixture)
}

/**
 * Anonymous search results for Vite development preview only. Guarded by
 * `import.meta.env.DEV` so production bundles tree-shake the sample payload out.
 */
export function getTimelineSearchDevelopmentFixture(
  query: string,
  category = '',
): CardSearchHitDTO[] | null {
  if (!import.meta.env.DEV || !canUseDevelopmentTestData()) return null
  const terms = splitSearchTerms(query).map(foldAscii)
  if (terms.length === 0) return []

  const sampleHits: readonly CardSearchHitDTO[] = [
    {
      cardId: 1002,
      day: '2026-09-11',
      startTs: 1789090200,
      endTs: 1789093800,
      category: '专注工作',
      title: '编写接口测试与搜索面板布局',
      matchField: 'title',
      snippet: '整理时间线搜索筛选条、浅深色样式与高亮片段渲染逻辑，补齐单元测试用例。',
    },
    {
      cardId: 1000,
      day: '2026-09-11',
      startTs: 1789088400,
      endTs: 1789089300,
      category: '沟通',
      title: '回复消息与同步进度',
      matchField: 'summary',
      snippet: '在聊天工具里回复同事关于 API 契约和发版检查项的消息。',
    },
    {
      cardId: 901,
      day: '2026-09-10',
      startTs: 1789005600,
      endTs: 1789008300,
      category: '规划',
      title: '梳理本周任务优先级',
      matchField: 'summary',
      snippet: '整理键盘导航、搜索交互与异常告警提示的验收清单。',
    },
  ]

  return sampleHits.filter((hit) => {
    if (category !== '' && hit.category !== category) return false
    const haystack = foldAscii(`${hit.title} ${hit.snippet} ${hit.category}`)
    return terms.every((term) => haystack.includes(term))
  })
}
