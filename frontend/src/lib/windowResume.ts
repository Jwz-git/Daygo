import { shallowRef } from 'vue'
import type { RouteLocationNormalizedLoaded, RouteLocationRaw } from 'vue-router'
import { SETTINGS_SECTIONS, type SettingsSection } from '@/api/dto'
import type { WindowPlayerDTO, WindowResumeDTO } from '../../bindings/github.com/Jwz-git/Daygo/internal/app/models'

export const STATUS_PANEL_PLAN_HASH = '#today-plan'

type ViewSnapshot = Pick<WindowResumeDTO, 'route' | 'day' | 'cardId' | 'settingsSection'>

export function settingsSnapshot(
  platform: string | undefined,
  route: Pick<RouteLocationNormalizedLoaded, 'name' | 'hash' | 'query'>,
  section: SettingsSection,
): ViewSnapshot | null {
  if ((platform !== 'darwin' && platform !== 'windows') || route.name !== 'settings' || route.hash ||
      Object.keys(route.query).some(key => key !== 'section') ||
      (route.query.section === undefined ? 'general' : route.query.section) !== section) return null
  return { route: 'settings', settingsSection: section, day: '', cardId: 0 }
}

export function resumeLocation(snapshot: WindowResumeDTO): RouteLocationRaw {
  if (snapshot.route === 'settings') {
    const section = SETTINGS_SECTIONS.find(value => value === snapshot.settingsSection)
    return { name: 'settings', query: { section } }
  }
  return { name: snapshot.route, query: snapshot.route !== 'weekly' && snapshot.day ? { day: snapshot.day } : {} }
}

// Inspect live DOM properties too. A partial number or time can differ from
// the committed value without ever firing a change event.
export function savedSettingsInput(input: Pick<HTMLInputElement, 'type' | 'checked' | 'value' | 'dataset'> & {
  validity: Pick<ValidityState, 'valid'>
}): boolean {
  const saved = input.dataset.resumeValue
  if (saved === undefined || !input.validity.valid) return false
  switch (input.type) {
    case 'checkbox': return String(input.checked) === saved
    case 'text':
    case 'search': return saved === '' && input.value === ''
    case 'time':
    case 'number': return saved !== '' && input.value === saved
    default: return false
  }
}

// Lives only inside this WebView. Views whose state has no restore contract
// keep their existing window, including any stores retained after navigation.
const viewReader = shallowRef<() => ViewSnapshot | null>()
const player = shallowRef<() => { cardId: number; state: WindowPlayerDTO }>()
let pendingActions = 0
const actionsIdle = shallowRef(true)
let restored: WindowResumeDTO | null = null
let cardToSelect = 0
export function takeRestoredWeek(): string {
  if (restored?.route !== 'weekly') return ''
  const day = restored.day
  restored = null
  return day
}

// Installed on Pinia before hydration. A save or generation can outlive its
// route, so its completion must be visible to the window-release handshake.
export function trackWindowAction(): () => void {
  actionsIdle.value = false
  pendingActions++
  return () => { actionsIdle.value = --pendingActions === 0 }
}

export function registerWindowView(read: NonNullable<typeof viewReader.value>): () => void {
  viewReader.value = read
  return () => { if (viewReader.value === read) viewReader.value = undefined }
}

export function registerWindowPlayer(read: NonNullable<typeof player.value>): () => void {
  player.value = read
  return () => { if (player.value === read) player.value = undefined }
}

// Closed set reported to diagnostics while a hidden window keeps its page.
// Kept in sync with windowHoldReasons in internal/app/window_resume.go.
export const WINDOW_HOLD_REASONS = [
  'startup', 'action', 'route', 'view', 'retained', 'dialog', 'alert', 'busy', 'editing',
] as const
export type WindowHoldReason = (typeof WINDOW_HOLD_REASONS)[number]

export function windowSnapshotOrHold(): WindowResumeDTO | WindowHoldReason {
  if (!actionsIdle.value) return 'action'
  if (!viewReader.value) return 'route'
  const view = viewReader.value()
  if (!view) return 'view'
  const media = player.value?.()
  if (media && media.cardId !== view.cardId) return 'view'
  return { ...view, player: media?.state ?? null }
}

export function windowSnapshot(): WindowResumeDTO | null {
  const result = windowSnapshotOrHold()
  return typeof result === 'string' ? null : result
}

// Rendered guards that keep a hidden page, classified for diagnostics. The
// union of selectors and the settings rules decide release exactly as before.
export function pageHoldReason(
  route: string,
  ready: boolean,
  has: (selector: string) => boolean,
  settingsInputsSaved: () => boolean,
): WindowHoldReason | null {
  if (!ready) return 'startup'
  if (has('[data-retain-window]')) return 'retained'
  if (has('[role="dialog"]:not(.lightbox__panel)')) return 'dialog'
  if (has('[role="alert"]')) return 'alert'
  if (has('[aria-busy="true"]')) return 'busy'
  if (has('textarea:not([data-journal-field]), select, [contenteditable="true"]')) return 'editing'
  if (route === 'settings') {
    if (has('[role="alertdialog"]')) return 'dialog'
    return has('form, details[open], [role="listbox"]') || !settingsInputsSaved() ? 'editing' : null
  }
  return has('input') ? 'editing' : null
}

export function restoreWindow(snapshot: WindowResumeDTO): void {
  restored = snapshot
  cardToSelect = snapshot.cardId
}
export function clearWindowRestore(): void {
  restored = null
  cardToSelect = 0
}
export function takeRestoredCardID(): number {
  const id = cardToSelect
  cardToSelect = 0
  return id
}
export function takeRestoredPlayer(cardId: number): WindowPlayerDTO | null {
  if (!restored || restored.cardId !== cardId) return null
  const state = restored.player
  restored = null
  return state
}
