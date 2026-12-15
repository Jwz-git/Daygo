<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'

import type { SettingsSearchItemDTO } from '@/api/dto'
import { getSettingsSearchCatalog, searchSettings } from '@/api/settings'
import DgIcon from '@/components/DgIcon.vue'

import { SETTINGS_SECTION_ICONS } from './navigation'
import { createSettingsSearchController } from './settingsSearch'

const emit = defineEmits<{
  select: [item: SettingsSearchItemDTO]
}>()

const { t, te, locale } = useI18n()

const rootEl = ref<HTMLElement | null>(null)
const inputEl = ref<HTMLInputElement | null>(null)
const listId = useId()

const controller = createSettingsSearchController({
  locale,
  translate: (key) => (te(key) ? t(key) : ''),
  loadCatalog: getSettingsSearchCatalog,
  search: searchSettings,
})

const { query, open, status, results, activeIndex, composing } = controller

const trimmedQuery = computed(() => query.value.trim())
const showPopover = computed(() => open.value && !composing.value && trimmedQuery.value !== '')

function optionId(index: number): string {
  return `${listId}-opt-${index}`
}

const activeOptionId = computed(() =>
  showPopover.value && activeIndex.value >= 0 && activeIndex.value < results.value.length
    ? optionId(activeIndex.value)
    : undefined,
)

function choose(item: SettingsSearchItemDTO): void {
  if (!controller.canChoose(item)) return
  controller.close()
  emit('select', item)
}

function onInput(event: Event): void {
  const input = event.target as HTMLInputElement
  const inputComposing = 'isComposing' in event && Boolean((event as InputEvent).isComposing)
  controller.setQuery(input.value, inputComposing)
}

function onCompositionStart(): void {
  controller.onCompositionStart()
}

function onCompositionEnd(event: CompositionEvent): void {
  const input = event.target as HTMLInputElement | null
  controller.onCompositionEnd(input?.value ?? query.value)
}

function openResults(): void {
  controller.focus()
}

function onClear(): void {
  controller.clear()
  inputEl.value?.focus()
}

function onRetry(): void {
  // The retry button disappears while loading, so return focus before retrying.
  inputEl.value?.focus()
  void controller.retry()
}

function onKeydown(event: KeyboardEvent): void {
  if (composing.value || event.isComposing || event.key === 'Process') return
  switch (event.key) {
    case 'ArrowDown':
      if (trimmedQuery.value === '') return
      event.preventDefault()
      controller.moveActive(1)
      return
    case 'ArrowUp':
      if (trimmedQuery.value === '') return
      event.preventDefault()
      controller.moveActive(-1)
      return
    case 'Enter': {
      const selected = controller.activeResult()
      if (selected === null) return
      event.preventDefault()
      choose(selected)
      return
    }
  }
}

function onEscape(event: KeyboardEvent): void {
  if (composing.value || event.isComposing || query.value === '') return
  event.preventDefault()
  event.stopPropagation()
  if (showPopover.value) {
    inputEl.value?.focus()
    controller.close()
  } else {
    onClear()
  }
}

function onFocusOut(event: FocusEvent): void {
  if (event.relatedTarget instanceof Node && rootEl.value?.contains(event.relatedTarget)) return
  controller.close()
}

function onPointerDownOutside(event: PointerEvent): void {
  const target = event.target as Node | null
  if (target === null || rootEl.value === null) return
  if (!rootEl.value.contains(target)) controller.close()
}

watch(showPopover, (visible) => {
  if (visible) document.addEventListener('pointerdown', onPointerDownOutside, true)
  else document.removeEventListener('pointerdown', onPointerDownOutside, true)
})

watch(activeIndex, (index) => {
  if (!showPopover.value || index < 0) return
  void nextTick(() => {
    document.getElementById(optionId(index))?.scrollIntoView({ block: 'nearest' })
  })
})

onMounted(() => {
  void controller.preload()
})

onBeforeUnmount(() => {
  document.removeEventListener('pointerdown', onPointerDownOutside, true)
  controller.dispose()
})
</script>

<template>
  <div ref="rootEl" class="settings-search" @focusout="onFocusOut" @keydown.esc="onEscape">
    <div class="settings-search__field">
      <DgIcon name="search" :size="14" class="settings-search__icon" />
      <input
        ref="inputEl"
        class="settings-search__input"
        type="text"
        :data-resume-value="!composing && query === '' ? '' : undefined"
        :value="query"
        role="combobox"
        aria-autocomplete="list"
        aria-haspopup="listbox"
        :aria-expanded="showPopover"
        :aria-controls="showPopover && results.length > 0 ? listId : undefined"
        :aria-activedescendant="activeOptionId"
        :placeholder="t('settings.search.placeholder')"
        :aria-label="t('settings.search.placeholder')"
        autocomplete="off"
        spellcheck="false"
        @input="onInput"
        @compositionstart="onCompositionStart"
        @compositionend="onCompositionEnd"
        @focus="openResults"
        @click="openResults"
        @keydown="onKeydown"
      >
      <button
        v-if="query.length > 0"
        type="button"
        class="settings-search__clear"
        :aria-label="t('settings.search.clear')"
        :title="t('settings.search.clear')"
        @pointerdown.prevent
        @click="onClear"
      >
        <DgIcon name="close" :size="11" />
      </button>
    </div>

    <div
      v-if="showPopover"
      class="settings-search__popover dg-popover"
    >
      <div v-if="status === 'error'" class="settings-search__error" role="alert">
        <span>{{ t('settings.search.error') }}</span>
        <button type="button" class="dg-button dg-button--sm" @mousedown.prevent @click="onRetry">
          {{ t('common.action.retry') }}
        </button>
      </div>

      <ul
        v-else-if="results.length > 0"
        :id="listId"
        class="settings-search__list dg-scroll"
        role="listbox"
        :aria-label="t('settings.search.resultsLabel')"
      >
        <li
          v-for="(item, index) in results"
          :id="optionId(index)"
          :key="item.id"
          role="option"
          class="settings-search__option"
          :class="{ 'is-active': index === activeIndex }"
          :aria-selected="index === activeIndex"
          @pointermove="controller.setActiveIndex(index)"
          @mousedown.prevent
          @click="choose(item)"
        >
          <div class="settings-search__option-head">
            <span class="settings-search__option-title">{{ t(item.titleKey) }}</span>
            <span class="settings-search__section-badge">
              <DgIcon :name="SETTINGS_SECTION_ICONS[item.section]" :size="11" class="settings-search__section-icon" />
              <span>{{ t(`settings.nav.${item.section}`) }}</span>
            </span>
          </div>
          <p v-if="item.hintKey !== ''" class="settings-search__option-hint">
            {{ t(item.hintKey) }}
          </p>
        </li>
      </ul>

      <p v-else-if="status === 'loading'" class="settings-search__state" role="status">
        {{ t('settings.search.searching') }}
      </p>

      <div v-else class="settings-search__empty" role="status">
        <p class="settings-search__empty-title">{{ t('settings.search.empty') }}</p>
        <p class="settings-search__empty-hint">{{ t('settings.search.emptyHint') }}</p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.settings-search {
  position: relative;
  width: 100%;
  min-width: 0;
}

.settings-search__field {
  position: relative;
  display: flex;
  align-items: center;
  min-height: 36px;
  border-radius: 9px;
  background-color: var(--dg-input-fill);
  box-shadow: inset 0 0 0 1px var(--dg-input-border);
  transition:
    background-color var(--dg-motion-fast) ease,
    box-shadow var(--dg-motion-base) var(--dg-ease-out);
}

.settings-search__field:hover {
  background-color: var(--dg-input-fill-hover);
}

.settings-search__field:focus-within {
  background-color: var(--dg-input-fill-hover);
  box-shadow: inset 0 0 0 1px var(--dg-accent), 0 0 0 3px var(--dg-focus-ring);
}

.settings-search__icon {
  position: absolute;
  left: 11px;
  color: var(--dg-text-muted);
  pointer-events: none;
  transition: color var(--dg-motion-fast) ease;
}

.settings-search__field:focus-within .settings-search__icon {
  color: var(--dg-accent-text);
}

.settings-search__input {
  width: 100%;
  min-width: 0;
  min-height: 36px;
  padding: 7px 32px 7px 32px;
  border: none;
  border-radius: inherit;
  background: transparent;
  color: var(--dg-text-primary);
  font-size: 13px;
  line-height: 1.4;
}

.settings-search__input::placeholder {
  color: var(--dg-text-muted);
}

.settings-search__input:focus {
  outline: none;
}

.settings-search__clear {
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
  transition:
    background-color var(--dg-motion-fast) ease,
    color var(--dg-motion-fast) ease;
}

.settings-search__clear:hover {
  background: var(--dg-hover-fill-strong);
  color: var(--dg-text-primary);
}

.settings-search__clear:focus-visible {
  outline: none;
  box-shadow: 0 0 0 2px var(--dg-focus-ring);
}

.settings-search__popover {
  position: absolute;
  top: calc(100% + 6px);
  left: 0;
  z-index: 60;
  width: max(100%, min(400px, calc(100vw - var(--dg-rail-width) - 2 * var(--dg-page-padding) - var(--dg-window-padding))));
  max-width: calc(100vw - var(--dg-rail-width) - 2 * var(--dg-page-padding) - var(--dg-window-padding));
  padding: 6px;
  border-radius: 12px;
  --dg-popover-origin: 0 0;
}

@media (max-width: 860px) {
  .settings-search__popover {
    width: min(100%, 400px);
    max-width: 100%;
  }
}

.settings-search__list {
  display: flex;
  flex-direction: column;
  gap: 2px;
  max-height: min(380px, calc(100vh - 140px));
  margin: 0;
  padding: 0;
  list-style: none;
}

.settings-search__option {
  display: flex;
  flex-direction: column;
  gap: 3px;
  padding: 9px 10px;
  border-radius: 8px;
  cursor: pointer;
  user-select: none;
  transition: background-color var(--dg-motion-fast) ease;
}

.settings-search__option.is-active {
  background: var(--dg-accent-bg);
}

.settings-search__option-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  min-width: 0;
}

.settings-search__option-title {
  min-width: 0;
  overflow: hidden;
  color: var(--dg-text-primary);
  font-size: 13px;
  font-weight: 600;
  line-height: 1.35;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.settings-search__section-badge {
  display: inline-flex;
  flex: none;
  align-items: center;
  gap: 4px;
  padding: 2px 7px;
  border: 1px solid var(--dg-chip-border);
  border-radius: 999px;
  background: var(--dg-chip-fill);
  color: var(--dg-text-secondary);
  font-size: 11px;
  font-weight: 500;
  line-height: 1.25;
  white-space: nowrap;
}

.settings-search__section-icon {
  opacity: 0.78;
}

.settings-search__option.is-active .settings-search__section-badge {
  border-color: color-mix(in srgb, var(--dg-accent) 36%, var(--dg-chip-border));
  color: var(--dg-text-primary);
}

.settings-search__option.is-active .settings-search__section-icon {
  color: var(--dg-accent-text);
  opacity: 1;
}

.settings-search__option-hint {
  margin: 0;
  overflow: hidden;
  color: var(--dg-text-secondary);
  font-size: 12px;
  line-height: 1.4;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}

.settings-search__state {
  margin: 0;
  padding: 14px 12px;
  color: var(--dg-text-secondary);
  font-size: 12.5px;
  text-align: center;
}

.settings-search__empty {
  display: flex;
  flex-direction: column;
  gap: 3px;
  padding: 16px 12px;
  text-align: center;
}

.settings-search__empty-title {
  margin: 0;
  color: var(--dg-text-primary);
  font-size: 13px;
  font-weight: 600;
}

.settings-search__empty-hint {
  margin: 0;
  color: var(--dg-text-secondary);
  font-size: 12px;
}

.settings-search__error {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 10px 10px;
  border-radius: 8px;
  background: var(--dg-danger-fill);
  color: var(--dg-danger-text);
  font-size: 12.5px;
}

@media (max-width: 760px) {
  .settings-search__popover {
    left: 0;
    right: 0;
    width: 100%;
    max-width: 100%;
    --dg-popover-origin: 50% 0;
  }
}

@media (prefers-reduced-motion: reduce) {
  .settings-search__field,
  .settings-search__icon,
  .settings-search__clear,
  .settings-search__option {
    transition: none;
  }
}

@media (forced-colors: active) {
  .settings-search__field {
    border: 1px solid CanvasText;
    background: Field;
    box-shadow: none;
  }

  .settings-search__option.is-active {
    background: Highlight;
    color: HighlightText;
  }

  .settings-search__option.is-active .settings-search__option-title,
  .settings-search__option.is-active .settings-search__option-hint {
    color: HighlightText;
  }
}
</style>
