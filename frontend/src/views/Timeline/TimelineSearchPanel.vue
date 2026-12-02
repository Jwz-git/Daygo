<script setup lang="ts">
import { computed, nextTick, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import type { CardSearchHitDTO } from '@/api/dto'
import DevelopmentBadge from '@/components/DevelopmentBadge.vue'
import DgIcon from '@/components/DgIcon.vue'
import DgSelect, { type DgSelectOption } from '@/components/DgSelect.vue'
import LiquidGlassSurface from '@/components/LiquidGlassSurface.vue'
import { categoryLabel } from '@/lib/categoryLabel'
import { groupSearchHitsByDay, highlightSearchText } from '@/lib/searchHighlight'
import { formatClockTime } from '@/lib/timeFormat'
import { safeCategoryColor } from './layout'
import type {
  TimelineSearchCategoryOption,
  TimelineSearchRange,
  TimelineSearchStatus,
} from './searchTypes'

const props = withDefaults(
  defineProps<{
    query: string
    range: TimelineSearchRange
    category: string
    categories: readonly TimelineSearchCategoryOption[]
    hits: readonly CardSearchHitDTO[]
    status: TimelineSearchStatus
    hasMore: boolean
    loadingMore: boolean
    errorMessage: string | null
    timeZone: string
    isMac?: boolean
    usingDevelopmentFixture?: boolean
  }>(),
  {
    isMac: false,
    usingDevelopmentFixture: false,
  },
)

const emit = defineEmits<{
  'update:query': [value: string]
  'update:range': [value: TimelineSearchRange]
  'update:category': [value: string]
  select: [hit: CardSearchHitDTO]
  loadMore: []
  retry: []
  close: []
}>()

const { locale, t } = useI18n()
const inputEl = ref<HTMLInputElement | null>(null)

const RANGE_OPTIONS: ReadonlyArray<{ value: TimelineSearchRange; labelKey: string }> = [
  { value: 'all', labelKey: 'timeline.search.rangeAll' },
  { value: '7d', labelKey: 'timeline.search.range7d' },
  { value: '30d', labelKey: 'timeline.search.range30d' },
]

const categoryColors = computed(() => {
  const map = new Map<string, string>()
  for (const item of props.categories) {
    map.set(item.name, item.colorHex)
  }
  return map
})

const categoryOptions = computed<DgSelectOption[]>(() => [
  { value: '', label: t('timeline.search.allCategories') },
  ...props.categories.map((item) => ({
    value: item.name,
    label: categoryLabel(item.name, t),
    color: safeCategoryColor(item.colorHex),
  })),
])

const dayGroups = computed(() => groupSearchHitsByDay(props.hits))

const ISO_DAY_PATTERN = /^(\d{4})-(\d{2})-(\d{2})$/

function formatDayHeading(day: string): string {
  const match = ISO_DAY_PATTERN.exec(day)
  if (match === null) return day
  const date = new Date(Date.UTC(Number(match[1]), Number(match[2]) - 1, Number(match[3])))
  if (Number.isNaN(date.getTime())) return day
  return new Intl.DateTimeFormat(locale.value, {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    weekday: 'short',
    timeZone: 'UTC',
  }).format(date)
}

function formatTimeSpan(hit: CardSearchHitDTO): string {
  const start = formatClockTime(hit.startTs, locale.value, props.timeZone)
  const end = formatClockTime(hit.endTs, locale.value, props.timeZone)
  return `${start} – ${end}`
}

function categoryColorFor(name: string): string {
  return safeCategoryColor(categoryColors.value.get(name))
}

function onInput(event: Event): void {
  const input = event.target as HTMLInputElement
  emit('update:query', input.value)
}

function onCategoryUpdate(value: string | number): void {
  emit('update:category', typeof value === 'string' ? value : String(value))
}

function onClearQuery(): void {
  emit('update:query', '')
  inputEl.value?.focus()
}

function onPanelKeydown(event: KeyboardEvent): void {
  if (event.defaultPrevented || event.isComposing || event.keyCode === 229) return
  if (event.key === 'Escape') {
    event.preventDefault()
    event.stopPropagation()
    emit('close')
    return
  }
  if (
    (event.key === 'f' || event.key === 'F') &&
    !event.altKey &&
    !event.shiftKey &&
    (props.isMac ? event.metaKey && !event.ctrlKey : event.ctrlKey && !event.metaKey)
  ) {
    event.preventDefault()
    event.stopPropagation()
    focusInput()
  }
}

function focusInput(): void {
  void nextTick(() => {
    inputEl.value?.focus()
    inputEl.value?.select()
  })
}

onMounted(() => {
  focusInput()
})

defineExpose({ focusInput })
</script>

<template>
  <Teleport to="body">
    <div class="search-backdrop" @click.self="emit('close')">
      <LiquidGlassSurface
        as="section"
        intensity="dense"
        class="search-panel"
        role="dialog"
        aria-modal="true"
        :aria-label="t('timeline.search.title')"
        @keydown="onPanelKeydown"
      >
        <div class="search-panel__header">
          <div class="search-panel__field">
            <DgIcon name="search" :size="15" class="search-panel__icon" />
            <input
              ref="inputEl"
              type="text"
              class="search-panel__input"
              :value="props.query"
              :placeholder="t('timeline.search.placeholder')"
              :aria-label="t('timeline.search.placeholder')"
              autocomplete="off"
              spellcheck="false"
              @input="onInput"
            >
            <button
              v-if="props.query.length > 0"
              type="button"
              class="search-panel__clear"
              :title="t('timeline.search.clear')"
              :aria-label="t('timeline.search.clear')"
              @click="onClearQuery"
            >
              <DgIcon name="close" :size="11" />
            </button>
          </div>
          <button
            type="button"
            class="search-panel__close"
            :title="t('common.action.close')"
            :aria-label="t('common.action.close')"
            @click="emit('close')"
          >
            <DgIcon name="close" :size="14" />
          </button>
        </div>

        <div class="search-panel__filters">
          <div
            class="search-panel__ranges"
            role="radiogroup"
            :aria-label="t('timeline.search.rangeLabel')"
          >
            <button
              v-for="option in RANGE_OPTIONS"
              :key="option.value"
              type="button"
              role="radio"
              class="search-panel__range"
              :class="{ 'is-selected': props.range === option.value }"
              :aria-checked="props.range === option.value"
              @click="emit('update:range', option.value)"
            >
              {{ t(option.labelKey) }}
            </button>
          </div>

          <div class="search-panel__category">
            <DgSelect
              :model-value="props.category"
              :options="categoryOptions"
              :aria-label="t('timeline.search.categoryLabel')"
              size="sm"
              @update:model-value="onCategoryUpdate"
            />
          </div>

          <DevelopmentBadge v-if="props.usingDevelopmentFixture" class="search-panel__dev-badge">
            {{ t('timeline.developmentFixture') }}
          </DevelopmentBadge>
        </div>

        <div class="search-panel__body dg-scroll">
          <div v-if="props.status === 'empty'" class="search-panel__state">
            <p class="search-panel__state-title">{{ t('timeline.search.emptyTitle') }}</p>
            <p class="search-panel__state-hint">{{ t('timeline.search.emptyHint') }}</p>
          </div>

          <div v-else-if="props.status === 'loading'" class="search-panel__state" role="status">
            <p class="search-panel__state-hint">{{ t('timeline.search.loading') }}</p>
          </div>

          <div v-else-if="props.status === 'error'" class="search-panel__error" role="alert">
            <span>{{ props.errorMessage || t('timeline.search.errorFallback') }}</span>
            <button type="button" class="dg-button dg-button--sm" @click="emit('retry')">
              {{ t('common.action.retry') }}
            </button>
          </div>

          <div v-else-if="props.status === 'no-results'" class="search-panel__state" role="status">
            <p class="search-panel__state-title">{{ t('timeline.search.noResultsTitle') }}</p>
            <p class="search-panel__state-hint">{{ t('timeline.search.noResultsHint') }}</p>
          </div>

          <div
            v-else
            class="search-panel__results"
            role="list"
            :aria-label="t('timeline.search.resultsLabel')"
          >
            <section
              v-for="group in dayGroups"
              :key="group.day"
              class="search-group"
            >
              <h3 class="search-group__day">{{ formatDayHeading(group.day) }}</h3>
              <ul class="search-group__list">
                <li v-for="hit in group.hits" :key="hit.cardId" class="search-group__item">
                  <button
                    type="button"
                    class="search-hit"
                    @click="emit('select', hit)"
                  >
                    <div class="search-hit__meta">
                      <span class="search-hit__time">{{ formatTimeSpan(hit) }}</span>
                      <span class="search-hit__category">
                        <i
                          class="search-hit__dot"
                          :style="{ background: categoryColorFor(hit.category) }"
                          aria-hidden="true"
                        />
                        <span class="search-hit__category-name">{{ categoryLabel(hit.category, t) }}</span>
                      </span>
                    </div>

                    <p class="search-hit__title">
                      <template
                        v-for="(part, index) in highlightSearchText(hit.title, props.query)"
                        :key="index"
                      >
                        <mark v-if="part.match" class="search-hit__mark">{{ part.text }}</mark>
                        <template v-else>{{ part.text }}</template>
                      </template>
                    </p>

                    <p v-if="hit.snippet !== ''" class="search-hit__snippet">
                      <template
                        v-for="(part, index) in highlightSearchText(hit.snippet, props.query)"
                        :key="index"
                      >
                        <mark v-if="part.match" class="search-hit__mark">{{ part.text }}</mark>
                        <template v-else>{{ part.text }}</template>
                      </template>
                    </p>
                  </button>
                </li>
              </ul>
            </section>

            <div v-if="props.errorMessage !== null" class="search-panel__error" role="alert">
              <span>{{ props.errorMessage }}</span>
              <button type="button" class="dg-button dg-button--sm" @click="emit('loadMore')">
                {{ t('common.action.retry') }}
              </button>
            </div>

            <div v-if="props.hasMore" class="search-panel__more">
              <button
                type="button"
                class="dg-button dg-button--sm"
                :disabled="props.loadingMore"
                :aria-busy="props.loadingMore"
                @click="emit('loadMore')"
              >
                {{ props.loadingMore ? t('timeline.search.loadingMore') : t('timeline.search.loadMore') }}
              </button>
            </div>
          </div>
        </div>
      </LiquidGlassSurface>
    </div>
  </Teleport>
</template>

<style scoped>
.search-backdrop {
  position: fixed;
  inset: 0;
  z-index: 100;
  display: flex;
  align-items: flex-start;
  justify-content: center;
  padding: clamp(48px, 10vh, 96px) 16px 24px;
  background: rgba(14, 15, 22, 0.34);
  -webkit-backdrop-filter: blur(6px);
  backdrop-filter: blur(6px);
}

.search-panel {
  display: flex;
  flex-direction: column;
  width: min(600px, 100%);
  max-height: min(640px, calc(100vh - 96px));
  overflow: hidden;
  border-radius: var(--lg-radius-dense, 16px);
}

.search-panel__header {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 14px;
  border-bottom: 1px solid var(--dg-divider);
}

.search-panel__field {
  position: relative;
  display: flex;
  flex: 1;
  align-items: center;
  min-width: 0;
  min-height: 36px;
  border-radius: 10px;
  background: var(--dg-input-fill);
  box-shadow: inset 0 0 0 1px var(--dg-input-border);
  transition:
    background-color var(--dg-motion-fast) ease,
    box-shadow var(--dg-motion-base) var(--dg-ease-out);
}

.search-panel__field:hover {
  background: var(--dg-input-fill-hover);
}

.search-panel__field:focus-within {
  background: var(--dg-input-fill-hover);
  box-shadow: inset 0 0 0 1px var(--dg-accent), 0 0 0 3px var(--dg-focus-ring);
}

.search-panel__icon {
  position: absolute;
  left: 11px;
  color: var(--dg-text-muted);
  pointer-events: none;
  transition: color var(--dg-motion-fast) ease;
}

.search-panel__field:focus-within .search-panel__icon {
  color: var(--dg-accent-text);
}

.search-panel__input {
  width: 100%;
  min-width: 0;
  min-height: 36px;
  padding: 7px 32px 7px 34px;
  border: none;
  border-radius: inherit;
  background: transparent;
  color: var(--dg-text-primary);
  font-size: 13.5px;
  line-height: 1.4;
}

.search-panel__input::placeholder {
  color: var(--dg-text-muted);
}

.search-panel__input:focus {
  outline: none;
}

.search-panel__clear {
  position: absolute;
  right: 6px;
  display: inline-grid;
  width: 22px;
  height: 22px;
  padding: 0;
  border: none;
  border-radius: 999px;
  background: transparent;
  color: var(--dg-text-muted);
  cursor: pointer;
  place-items: center;
  transition: background-color var(--dg-motion-fast) ease, color var(--dg-motion-fast) ease;
}

.search-panel__clear:hover {
  background: var(--dg-hover-fill-strong);
  color: var(--dg-text-primary);
}

.search-panel__clear:focus-visible {
  outline: none;
  box-shadow: 0 0 0 2px var(--dg-focus-ring);
}

.search-panel__close {
  display: inline-grid;
  flex: none;
  width: 30px;
  height: 30px;
  padding: 0;
  border: none;
  border-radius: 8px;
  background: transparent;
  color: var(--dg-text-secondary);
  cursor: pointer;
  place-items: center;
  transition: background-color var(--dg-motion-fast) ease, color var(--dg-motion-fast) ease;
}

.search-panel__close:hover {
  background: var(--dg-hover-fill);
  color: var(--dg-text-primary);
}

.search-panel__close:focus-visible {
  outline: none;
  box-shadow: 0 0 0 3px var(--dg-focus-ring);
}

.search-panel__filters {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 10px;
  padding: 10px 14px;
  border-bottom: 1px solid var(--dg-divider);
}

.search-panel__ranges {
  display: inline-flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 2px;
  max-width: 100%;
  padding: 2px;
  border-radius: 999px;
  background: var(--dg-capsule-fill);
}

.search-panel__range {
  min-height: 24px;
  padding: 3px 10px;
  border: none;
  border-radius: 999px;
  background: transparent;
  color: var(--dg-capsule-text);
  font-size: 12px;
  font-weight: 500;
  line-height: 1.2;
  white-space: nowrap;
  cursor: pointer;
  transition: background-color var(--dg-motion-fast) ease, color var(--dg-motion-fast) ease;
}

.search-panel__range:hover {
  background: var(--dg-capsule-hover);
}

.search-panel__range.is-selected {
  background: var(--dg-capsule-selected-fill);
  color: var(--dg-capsule-selected-text);
}

.search-panel__range:focus-visible {
  outline: none;
  box-shadow: 0 0 0 2px var(--dg-focus-ring);
}

.search-panel__category {
  flex: 1 1 160px;
  min-width: 140px;
  max-width: 240px;
}

.search-panel__dev-badge {
  margin-left: auto;
}

.search-panel__body {
  flex: 1;
  min-height: 160px;
  padding: 10px 14px 14px;
  overflow-y: auto;
}

.search-panel__state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 5px;
  min-height: 160px;
  padding: 24px 16px;
  text-align: center;
}

.search-panel__state-title {
  margin: 0;
  color: var(--dg-text-primary);
  font-size: 13.5px;
  font-weight: 600;
}

.search-panel__state-hint {
  max-width: 400px;
  margin: 0;
  color: var(--dg-text-secondary);
  font-size: 12.5px;
  line-height: 1.5;
}

.search-panel__error {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 11px 12px;
  border-radius: 10px;
  background: var(--dg-danger-fill);
  color: var(--dg-danger-text);
  font-size: 12.5px;
  line-height: 1.45;
}

.search-panel__results {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.search-group__day {
  margin: 0 0 6px;
  padding: 0 4px;
  color: var(--dg-text-muted);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.02em;
}

.search-group__list {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.search-hit {
  display: flex;
  flex-direction: column;
  gap: 4px;
  width: 100%;
  padding: 9px 10px;
  border: none;
  border-radius: 10px;
  background: transparent;
  color: inherit;
  text-align: left;
  cursor: pointer;
  transition: background-color var(--dg-motion-fast) ease;
}

.search-hit:hover {
  background: var(--dg-hover-fill);
}

.search-hit:focus-visible {
  outline: none;
  background: var(--dg-hover-fill);
  box-shadow: 0 0 0 2px var(--dg-focus-ring);
}

.search-hit__meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 10px;
  min-width: 0;
  font-size: 11.5px;
}

.search-hit__time {
  color: var(--dg-text-muted);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.search-hit__category {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-width: 0;
  color: var(--dg-text-secondary);
}

.search-hit__dot {
  flex: none;
  width: 7px;
  height: 7px;
  border-radius: 50%;
}

.search-hit__category-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.search-hit__title {
  margin: 0;
  color: var(--dg-text-primary);
  font-size: 13.5px;
  font-weight: 600;
  line-height: 1.38;
  word-break: break-word;
}

.search-hit__snippet {
  margin: 0;
  overflow: hidden;
  color: var(--dg-text-secondary);
  font-size: 12px;
  line-height: 1.48;
  word-break: break-word;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}

.search-hit__mark {
  padding: 0 2px;
  border-radius: 3px;
  background: var(--dg-accent-bg);
  color: var(--dg-accent-text);
  font-weight: 600;
}

.search-panel__more {
  display: flex;
  justify-content: center;
  padding-top: 4px;
}

@media (max-width: 600px) {
  .search-backdrop {
    padding: 20px 10px 14px;
  }

  .search-panel {
    max-height: calc(100vh - 34px);
  }

  .search-panel__category {
    max-width: none;
  }
}

@media (prefers-reduced-motion: reduce) {
  .search-panel__field,
  .search-panel__icon,
  .search-panel__clear,
  .search-panel__close,
  .search-panel__range,
  .search-hit {
    transition: none;
  }
}

@media (forced-colors: active) {
  .search-panel__field {
    border: 1px solid CanvasText;
    background: Field;
    box-shadow: none;
  }

  .search-hit__mark {
    background: Highlight;
    color: HighlightText;
  }
}
</style>
