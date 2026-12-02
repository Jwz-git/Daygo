<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { storeToRefs } from 'pinia'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import CalendarPopover from '@/components/CalendarPopover.vue'
import DgIcon from '@/components/DgIcon.vue'
import TokenUsageCard from '@/components/TokenUsageCard.vue'
import DevelopmentBadge from '@/components/DevelopmentBadge.vue'
import PageHeader from '@/components/PageHeader.vue'
import PeriodNav from '@/components/PeriodNav.vue'
import { calendarDayQuery, shiftCalendarDate } from '@/lib/calendarDate'
import { hasActiveDomOverlay, resolvePageShortcut } from '@/lib/shortcuts'
import { safeTimeZone } from '@/lib/timeZone'
import { useDailyStore } from '@/stores/daily'
import { useTokenUsageVisibilityStore } from '@/stores/tokenUsageVisibility'

import { registerWindowView } from '@/lib/windowResume'
import DailyJournalPanel from './DailyJournalPanel.vue'
import DailyMetricsPanel from './DailyMetricsPanel.vue'
import DailyRecapPanel from './DailyRecapPanel.vue'
import DailyStatePanel from './DailyStatePanel.vue'
import DailyWorkflowOverview from './DailyWorkflowOverview.vue'

const daily = useDailyStore()
const {
  context,
  day,
  recap,
  recapUnavailable,
  recapError,
  recapGenerating,
  recapGenerateError,
  recapGenerationAvailable,
  recapSaving,
  recapSaveError,
  recapSaveAvailable,
  journal,
  journalUnavailable,
  journalError,
  journalSaving,
  state,
  presentation,
  usingDevelopmentFixture,
  dayNavigationAvailable,
} = storeToRefs(daily)
const { locale, t } = useI18n()
const route = useRoute()
const router = useRouter()

// The card's read is the report's own concern; this only decides whether the
// card is rendered (settings.general.showTokenUsage, default off).
const { showTokenUsage: tokenUsageVisible } = storeToRefs(useTokenUsageVisibilityStore())

const dateTitle = computed(() => {
  if (context.value === null) return t('daily.title')
  return new Intl.DateTimeFormat(locale.value, {
    weekday: 'short',
    month: 'long',
    day: 'numeric',
    timeZone: safeTimeZone(context.value.timeZone),
  }).format(new Date(context.value.dayStartTs * 1000))
})

const canNavigateBackward = computed(
  () => dayNavigationAvailable.value && context.value !== null,
)

const canNavigateForward = computed(
  () =>
    dayNavigationAvailable.value &&
    context.value !== null &&
    context.value.nowTs >= context.value.dayEndTs,
)

function routeDay(): string {
  return calendarDayQuery(route.query.day)
}

function navigate(offset: -1 | 1): void {
  const current = context.value
  if (current === null) return
  const target = shiftCalendarDate(current.day, offset)
  if (target === null) return
  void router.push({ name: 'daily', query: { ...route.query, day: target } })
}

function goToToday(): void {
  if (route.query.day === undefined) {
    void daily.load()
    return
  }
  const query = { ...route.query }
  delete query.day
  void router.push({ name: 'daily', query })
}

const showCalendar = ref(false)

function pickDate(dayKey: string): void {
  showCalendar.value = false
  if (dayKey === '') return
  void router.push({ name: 'daily', query: { ...route.query, day: dayKey } })
}

const releaseView = registerWindowView(() => {
  if (route.name !== 'daily' || !context.value || daily.loading || recapGenerating.value || recapSaving.value ||
      journalSaving.value || showCalendar.value || Object.keys(route.query).some(key => key !== 'day')) return null
  return { route: 'daily', day: routeDay(), cardId: 0 }
})
onBeforeUnmount(releaseView)

function onKeydown(event: KeyboardEvent): void {
  const action = resolvePageShortcut('daily', event, {
    canBackward: canNavigateBackward.value,
    canForward: canNavigateForward.value,
    canCurrent: dayNavigationAvailable.value || usingDevelopmentFixture.value,
    hasOpenOverlay: showCalendar.value || hasActiveDomOverlay(document),
    activeElement: document.activeElement,
  })
  if (action === null) return
  event.preventDefault()
  if (action === 'previous') navigate(-1)
  else if (action === 'next') navigate(1)
  else if (action === 'current') goToToday()
}

onMounted(() => {
  daily.startEvents()
  document.addEventListener('keydown', onKeydown)
})

watch(() => route.query.day, () => void daily.load(routeDay()), { immediate: true })

onBeforeUnmount(() => {
  document.removeEventListener('keydown', onKeydown)
  daily.stopListening()
})
</script>

<template>
  <div class="page daily-page">
    <PageHeader :title="dateTitle" hide-title>
      <template #lead>
        <PeriodNav
          :label="t('daily.navigation.label')"
          :backward-title="dayNavigationAvailable ? t('common.navigation.previousDay') : t('daily.navigation.backendRequired')"
          :forward-title="!dayNavigationAvailable ? t('daily.navigation.backendRequired') : canNavigateForward ? t('common.navigation.nextDay') : t('daily.navigation.futureUnavailable')"
          :can-backward="canNavigateBackward"
          :can-forward="canNavigateForward"
          :current-label="t('common.action.today')"
          :current-title="dayNavigationAvailable || usingDevelopmentFixture ? t('common.navigation.today') : t('daily.navigation.backendRequired')"
          :current-disabled="!dayNavigationAvailable && !usingDevelopmentFixture"
          @navigate="navigate"
          @current="goToToday"
        />
        <div v-if="dayNavigationAvailable" class="calendar-anchor">
          <button
            type="button"
            class="tool-button"
            data-calendar-toggle
            :title="t('timeline.calendar.open')"
            :aria-label="t('timeline.calendar.open')"
            :aria-expanded="showCalendar"
            @click="showCalendar = !showCalendar"
          >
            <DgIcon name="calendar" :size="16" />
          </button>
          <Transition name="calendar-pop">
            <CalendarPopover
              v-if="showCalendar"
              :selected="context?.day ?? routeDay()"
              @select="pickDate"
              @close="showCalendar = false"
            />
          </Transition>
        </div>
        <h1 class="dg-page-date dg-display">{{ dateTitle }}</h1>
      </template>

      <template #trail>
        <DevelopmentBadge v-if="usingDevelopmentFixture">
          {{ t('daily.developmentFixture') }}
        </DevelopmentBadge>
        <span v-if="day" class="day-meta">
          {{ t('daily.meta.tracked', { count: day.trackedMinutes }) }}
        </span>
      </template>
    </PageHeader>

    <main class="daily-body dg-scroll">
      <div class="daily-content">
        <DailyStatePanel
          v-if="state !== 'populated' && state !== 'empty'"
          :state="state"
          @retry="daily.load(context?.day ?? '')"
        />

        <template v-else-if="context">
          <div class="daily-intro">
            <div>
              <span>{{ t('daily.overview.eyebrow') }}</span>
              <h2>{{ t('daily.overview.title') }}</h2>
            </div>
            <p>{{ t('daily.overview.description') }}</p>
          </div>

          <template v-if="presentation">
            <DailyWorkflowOverview
              :presentation="presentation"
              :time-zone="context.timeZone"
            />
            <DailyMetricsPanel :metrics="presentation.metrics" />
          </template>
          <DailyStatePanel
            v-else
            state="empty"
            @retry="daily.load(context.day)"
          />
          <DailyRecapPanel
            :recap="recap"
            :journal="journal"
            :unavailable="recapUnavailable"
            :failed="recapError !== null"
            :time-zone="context.timeZone"
            :day-start-ts="context.dayStartTs"
            :is-today="context.nowTs < context.dayEndTs"
            :generating="recapGenerating"
            :generate-failed="recapGenerateError !== null"
            :generation-available="recapGenerationAvailable"
            :saving="recapSaving"
            :save-failed="recapSaveError !== null"
            :save-available="recapSaveAvailable"
            @regenerate="daily.regenerateRecap"
            @save="daily.saveRecap"
          />
          <DailyJournalPanel
            :journal="journal"
            :unavailable="journalUnavailable"
            :failed="journalError !== null"
            :saving="journalSaving"
            @save="daily.saveJournal"
          />
          <TokenUsageCard v-if="tokenUsageVisible" period="day" :day="context.day" />
        </template>
      </div>
    </main>
  </div>
</template>

<style scoped>

.day-meta { color: var(--dg-text-muted); font-size: 11px; white-space: nowrap; }

.calendar-anchor { position: relative; }

.calendar-pop-enter-active,
.calendar-pop-leave-active {
  transition: opacity 160ms ease, transform 200ms var(--dg-ease-glide);
  transform-origin: top left;
}

.calendar-pop-enter-from,
.calendar-pop-leave-to {
  opacity: 0;
  transform: scale(0.95) translateY(-6px);
}

.tool-button {
  display: grid;
  width: 28px;
  height: 28px;
  place-items: center;
  border: none;
  border-radius: 7px;
  background: transparent;
  color: var(--dg-text-secondary);
  cursor: pointer;
  transition: background var(--dg-motion-fast) ease, transform var(--dg-motion-base) var(--dg-ease-glide);
}

.tool-button:hover { background: var(--dg-capsule-hover); color: var(--dg-text-primary); }
.tool-button:active { transform: scale(0.96); }
.tool-button:focus-visible { outline: none; box-shadow: 0 0 0 3px var(--dg-focus-ring); }
.tool-button svg { width: 16px; height: 16px; }

.daily-body {
  flex: 1;
  min-height: 0;
  padding: 2px var(--dg-page-padding) var(--dg-page-padding);
}

.daily-content {
  display: flex;
  flex-direction: column;
  gap: 20px;
  width: 100%;
  max-width: var(--dg-daily-content-max);
  margin: 0 auto;
}

.daily-intro {
  display: grid;
  grid-template-columns: minmax(260px, 0.85fr) minmax(300px, 1.15fr);
  align-items: end;
  gap: 32px;
  padding: 4px 2px 2px;
}

.daily-intro span {
  display: inline-block;
  color: var(--dg-accent-text);
  font-size: 10px;
  font-weight: 650;
  letter-spacing: 0.12em;
  text-transform: uppercase;
}

.daily-intro h2 {
  margin-top: 4px;
  color: var(--dg-text-primary);
  font-size: 22px;
  font-weight: 650;
  letter-spacing: -0.015em;
}

.daily-intro p { color: var(--dg-text-tertiary); font-size: 12px; line-height: 1.55; }

@media (max-width: 760px) {
  .day-meta { display: none; }
  .daily-body { padding-right: 16px; padding-left: 16px; }
  .daily-intro { grid-template-columns: minmax(0, 1fr); gap: 8px; }
}
</style>
