import { desktopRuntime, hasDesktopBridge } from '@/api/desktopBridge'
import { normalizeSettings, normalizeSettingsSearchItem } from '@/api/normalizeDTO'
import {
  GetSettings,
  GetSettingsSearchCatalog,
  SearchSettings,
  UpdateSettings,
} from '../../bindings/github.com/Jwz-git/Daygo/internal/app/backend'

import {
  applyDevelopmentSettingsPatch,
  canUseDevelopmentTestData,
  getSettingsDevelopmentFixture,
} from '@/api/developmentFixtures'
import type { SettingsDTO, SettingsPatch, SettingsSearchItemDTO } from '@/api/dto'

/** Thrown when the page runs outside the Wails WebView and no fixture applies. */
export const WAILS_UNAVAILABLE = 'wails_unavailable'

function hasBridge(): boolean {
  return hasDesktopBridge()
}

/*
 * Dev-browser stand-in: vite serves frontend/dev-fixtures/settings.json at
 * /__daygo_dev__/settings. Patches apply to this in-memory copy only, so the
 * whole settings UI can be exercised in a plain browser. Never in production
 * (import.meta.env.DEV guard inside the fixture fetch) and never a substitute
 * for the backend's normalization.
 */
let developmentSettings: SettingsDTO | null = null

async function loadDevelopmentSettings(): Promise<SettingsDTO | null> {
  if (!import.meta.env.DEV || !canUseDevelopmentTestData()) return null
  developmentSettings ??= await getSettingsDevelopmentFixture()
  return developmentSettings
}

/** The effective settings, with backend defaults already applied. */
export async function getSettings(): Promise<SettingsDTO> {
  if (hasBridge()) return normalizeSettings(await GetSettings())

  const dev = await loadDevelopmentSettings()
  if (dev !== null) return dev
  throw new Error(WAILS_UNAVAILABLE)
}

/**
 * Applies a partial patch. The return value is the post-normalization state,
 * which is the only authority to display — never the value that was sent.
 */
export async function updateSettings(patch: SettingsPatch): Promise<SettingsDTO> {
  if (hasBridge()) return normalizeSettings(await UpdateSettings(patch))

  const dev = await loadDevelopmentSettings()
  if (dev === null) throw new Error(WAILS_UNAVAILABLE)
  developmentSettings = applyDevelopmentSettingsPatch(dev, patch)
  return developmentSettings
}

/** Static settings search catalog describing which i18n keys to resolve. */
export async function getSettingsSearchCatalog(): Promise<SettingsSearchItemDTO[]> {
  if (!hasBridge()) throw new Error(WAILS_UNAVAILABLE)
  return ((await GetSettingsSearchCatalog()) ?? []).map(normalizeSettingsSearchItem)
}

/** Ranks the settings catalog using the current locale's translated strings. */
export async function searchSettings(
  query: string,
  messages: Record<string, string>,
): Promise<SettingsSearchItemDTO[]> {
  if (!hasBridge()) throw new Error(WAILS_UNAVAILABLE)
  return ((await SearchSettings(query, messages)) ?? []).map(normalizeSettingsSearchItem)
}

interface SettingsChangedPayload {
  keys: string[]
}

interface WailsRuntime {
  EventsOnMultiple: (
    eventName: string,
    callback: (...data: unknown[]) => void,
    maxCallbacks: number,
  ) => () => void
}

function isWailsRuntime(value: unknown): value is WailsRuntime {
  return typeof value === 'object' && value !== null &&
    'EventsOnMultiple' in value && typeof value.EventsOnMultiple === 'function'
}

function settingsChangedPayload(value: unknown): SettingsChangedPayload | null {
  if (typeof value !== 'object' || value === null || !('keys' in value)) return null
  if (!Array.isArray(value.keys) || !value.keys.every((key) => typeof key === 'string')) return null
  return { keys: value.keys }
}

export function onSettingsChanged(callback: (keys: readonly string[]) => void): () => void {
  if (!isWailsRuntime(desktopRuntime())) return () => undefined
  return desktopRuntime()!.EventsOnMultiple('settings:changed', (raw: unknown) => {
    const payload = settingsChangedPayload(raw)
    if (payload !== null) callback(payload.keys)
  }, -1) ?? (() => undefined)
}
