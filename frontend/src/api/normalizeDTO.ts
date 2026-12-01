import type * as app from '../../bindings/github.com/Jwz-git/Daygo/internal/app/models'
import { APP_THEMES, CATEGORY_ARCHETYPES, PROVIDER_PROTOCOLS, SETTINGS_SECTIONS } from '@/api/dto'
import type {
  AppSitesDTO, DayGoalDTO, ChatMessageDTO, DailyRecapDTO, JournalDayDTO, PlanDayDTO,
  ProviderDTO, SettingsDTO, SettingsSearchItemDTO, TimelineDayDTO, WeeklyDashboardDTO, WireDTO,
} from '@/api/dto'
import { SUPPORTED_LOCALES } from '@/i18n/locales'

export function oneOf<const Values extends readonly string[]>(value: string, values: Values, field: string): Values[number] {
  const match = values.find((candidate) => candidate === value)
  // The field is a fixed label, never the returned value or payload content.
  if (match === undefined) throw new Error(`invalid_binding_payload: ${field}`)
  return match
}

export function normalizeSettings(value: WireDTO<app.SettingsDTO>): SettingsDTO {
  return {
    ...value,
    privacy: { ...value.privacy, blockedApplicationIds: value.privacy.blockedApplicationIds ?? [] },
    appearance: {
      ...value.appearance,
      theme: oneOf(value.appearance.theme, APP_THEMES, 'theme'),
      language: oneOf(value.appearance.language, ['', ...SUPPORTED_LOCALES], 'language'),
    },
    chat: { ...value.chat, editMode: oneOf(value.chat.editMode, ['readonly', 'edits'], 'editMode') },
  }
}

export function normalizeSettingsSearchItem(value: WireDTO<app.SettingsSearchItemDTO>): SettingsSearchItemDTO {
  return {
    id: value.id,
    section: oneOf(value.section, SETTINGS_SECTIONS, 'section'),
    titleKey: value.titleKey,
    hintKey: value.hintKey ?? '',
    keywordKeys: value.keywordKeys ?? [],
  }
}

export function normalizeProvider(value: WireDTO<app.ProviderDTO>): ProviderDTO {
  return { ...value, models: value.models ?? [], protocol: oneOf(value.protocol, PROVIDER_PROTOCOLS, 'protocol') }
}

export function normalizeChatMessage(value: WireDTO<app.ChatMessageDTO>): ChatMessageDTO {
  return {
    ...value,
    role: oneOf(value.role, ['user', 'assistant', 'tool_call', 'tool_result'], 'role'),
    status: oneOf(value.status, ['ok', 'failed', 'canceled', ''], 'status'),
  }
}

function normalizeAppSites(value: WireDTO<app.AppSitesDTO> | null | undefined): AppSitesDTO | null {
  return value == null ? null : { primary: value.primary ?? null, secondary: value.secondary ?? null }
}

export function normalizeTimelineDay(value: WireDTO<app.TimelineDayDTO>): TimelineDayDTO {
  return {
    ...value,
    failures: (value.failures ?? []).map((item) => ({ ...item, batchIds: item.batchIds ?? [] })),
    processingRanges: (value.processingRanges ?? []).map((item) => ({ ...item, batchIds: item.batchIds ?? [] })),
    cards: (value.cards ?? []).map((card) => ({
      ...card,
      batchId: card.batchId ?? null,
      videoSummaryUrl: card.videoSummaryUrl ?? null,
      appSites: normalizeAppSites(card.appSites),
      activityPoints: card.activityPoints ?? [],
      otherVideoSummaryUrls: card.otherVideoSummaryUrls ?? [],
      distractions: (card.distractions ?? []).map((item) => ({ ...item, videoSummaryUrl: item.videoSummaryUrl ?? null })),
    })),
    categories: (value.categories ?? []).map((category) => ({
      ...category,
      archetype: oneOf(category.archetype, CATEGORY_ARCHETYPES, 'archetype'),
    })),
  }
}

export function normalizeRecap(value: WireDTO<app.DailyRecapDTO>): DailyRecapDTO {
  return { ...value, highlights: value.highlights ?? [], tasks: value.tasks ?? [], generatedAtTs: value.generatedAtTs ?? null }
}

export function normalizeJournal(value: WireDTO<app.JournalDayDTO>): JournalDayDTO {
  return {
    ...value, intentions: value.intentions ?? null, notes: value.notes ?? null,
    goals: value.goals ?? null, reflections: value.reflections ?? null, updatedAtTs: value.updatedAtTs ?? null,
  }
}

export function normalizePlanDay(value: WireDTO<app.PlanDayDTO>): PlanDayDTO {
  return {
    ...value,
    blocks: (value.blocks ?? []).map((block) => ({
      ...block,
      notes: block.notes ?? null,
      completedAtTs: block.completedAtTs ?? null,
      status: oneOf(block.status, ['planned', 'done', 'skipped'], 'status'),
    })),
  }
}

export function normalizeWeeklyDashboard(value: WireDTO<app.WeeklyDashboardDTO>): WeeklyDashboardDTO {
  return {
    ...value,
    categories: value.categories ?? [],
    days: (value.days ?? []).map((day) => ({
      ...day, categories: day.categories ?? [], segments: (day.segments ?? []).map((segment) => ({ ...segment, distractions: segment.distractions ?? [], appSites: normalizeAppSites(segment.appSites) })),
    })),
  }
}

export function normalizeGoal(value: WireDTO<app.DayGoalDTO>): DayGoalDTO {
 return { ...value, focusCategories: value.focusCategories ?? [], distractionCategories: value.distractionCategories ?? [] }
}
