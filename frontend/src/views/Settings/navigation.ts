import { SETTINGS_SECTIONS, type SettingsSection } from '@/api/dto'
import type { IconName } from '@/components/icons/glyphs'

export { SETTINGS_SECTIONS, type SettingsSection }

export const SETTINGS_SECTION_ICONS: Record<SettingsSection, IconName> = {
  general: 'settings',
  recording: 'lock',
  providers: 'sparkle',
  storage: 'layers',
  agentAccess: 'link',
}

export function settingsSectionFromQuery(value: unknown): SettingsSection {
  return typeof value === 'string' && SETTINGS_SECTIONS.includes(value as SettingsSection)
    ? value as SettingsSection
    : 'general'
}
