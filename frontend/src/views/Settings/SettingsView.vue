<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import type { SettingsSearchItemDTO } from '@/api/dto'
import DgIcon from '@/components/DgIcon.vue'
import LiquidGlassSurface from '@/components/LiquidGlassSurface.vue'
import PageHeader from '@/components/PageHeader.vue'
import { registerWindowView, settingsSnapshot } from '@/lib/windowResume'
import { useSettingsFeedbackStore } from '@/stores/settingsFeedback'
import { useProvidersStore } from '@/stores/providers'

import AgentAccessSection from './AgentAccessSection.vue'
import AppearanceSection from './AppearanceSection.vue'
import PrivacySection from './PrivacySection.vue'
import ProvidersSection from './ProvidersSection.vue'
import SettingsSearch from './SettingsSearch.vue'
import StorageSection from './StorageSection.vue'
import SupportSection from './SupportSection.vue'
import UpdateSection from './UpdateSection.vue'
import {
  SETTINGS_SECTION_ICONS,
  SETTINGS_SECTIONS,
  settingsSectionFromQuery,
  type SettingsSection,
} from './navigation'
import { expandAncestorDetails, findSettingAnchor } from './settingsSearch'

const { t } = useI18n()
const feedback = useSettingsFeedbackStore()
const showSaved = ref(false)
let savedTimer: ReturnType<typeof setTimeout> | null = null
watch(() => feedback.revision, () => {
  showSaved.value = true
  if (savedTimer !== null) clearTimeout(savedTimer)
  savedTimer = setTimeout(() => {
    showSaved.value = false
    savedTimer = null
  }, 2500)
})
onBeforeUnmount(() => {
  if (savedTimer !== null) clearTimeout(savedTimer)
})

/*
 * Every section is routed explicitly in the template. There is no account
 * section: v1 has no account system by design.
 *
 * storage / privacy / agentAccess consume the real GetSettings /
 * UpdateSettings bindings. Each section reads the committed setting after a
 * write; the agent socket checks its gate again for every external request.
 */
const sections = SETTINGS_SECTIONS

const route = useRoute()
const router = useRouter()
const providers = useProvidersStore()

const active = ref<SettingsSection>(settingsSectionFromQuery(route.query.section))
watch(() => route.query.section, (value) => {
  const section = settingsSectionFromQuery(value)
  if (section === active.value) return
  cancelLocate()
  active.value = section
})

const contentEl = ref<HTMLElement | null>(null)
const paneEl = ref<HTMLElement | null>(null)
const unregisterWindow = registerWindowView(() => {
  if (paneEl.value?.dataset.settingsSection !== active.value) return null
  return settingsSnapshot(document.documentElement.dataset.dgPlatform, route, active.value)
})
onBeforeUnmount(unregisterWindow)

const HIGHLIGHT_DURATION_MS = 1800

let locateToken = 0
let pendingLocate: { id: string; section: SettingsSection; token: number } | null = null
let highlightedEl: HTMLElement | null = null
let highlightTimer: ReturnType<typeof setTimeout> | null = null

function prefersReducedMotion(): boolean {
  return typeof window !== 'undefined' &&
    typeof window.matchMedia === 'function' &&
    window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

function scrollBehavior(): ScrollBehavior {
  return prefersReducedMotion() ? 'auto' : 'smooth'
}

function nextFrame(): Promise<void> {
  return new Promise((resolve) => {
    if (typeof requestAnimationFrame === 'function') requestAnimationFrame(() => resolve())
    else resolve()
  })
}

function clearHighlight(): void {
  if (highlightTimer !== null) {
    clearTimeout(highlightTimer)
    highlightTimer = null
  }
  if (highlightedEl !== null) {
    highlightedEl.removeAttribute('data-search-highlight')
    highlightedEl = null
  }
}

function cancelLocate(): void {
  locateToken += 1
  pendingLocate = null
  clearHighlight()
}

function highlightElement(element: HTMLElement, token: number): void {
  clearHighlight()
  if (token !== locateToken || !element.isConnected) return
  // Restart the pulse animation cleanly if the user selects the same item again.
  element.removeAttribute('data-search-highlight')
  void element.offsetWidth
  element.setAttribute('data-search-highlight', 'true')
  highlightedEl = element
  highlightTimer = setTimeout(() => {
    if (highlightedEl === element) clearHighlight()
  }, HIGHLIGHT_DURATION_MS)
}

async function focusResolvedAnchor(element: Element, token: number): Promise<void> {
  if (!(element instanceof HTMLElement)) return
  const expanded = expandAncestorDetails(element)
  if (expanded) {
    await nextTick()
    await nextFrame()
  }
  if (token !== locateToken || !element.isConnected) return
  element.scrollIntoView({ behavior: scrollBehavior(), block: 'center', inline: 'nearest' })
  highlightElement(element, token)
}

async function locateInPane(pane: HTMLElement, id: string, token: number): Promise<void> {
  if (id === 'model-order') await providers.hydrate()
  await nextTick()
  if (token !== locateToken || !pane.isConnected) return
  const resolved = findSettingAnchor(pane, id)
  if (resolved !== null) {
    await focusResolvedAnchor(resolved.element, token)
    return
  }
  clearHighlight()
  contentEl.value?.scrollTo({ top: 0, behavior: scrollBehavior() })
}

function navigateToSection(section: SettingsSection): void {
  active.value = section
  void router.replace({ query: { ...route.query, section } })
}

function selectSection(section: SettingsSection): void {
  cancelLocate()
  navigateToSection(section)
}

function onSelectSearchResult(item: SettingsSearchItemDTO): void {
  cancelLocate()
  const token = locateToken
  const alreadyMounted = active.value === item.section && paneEl.value?.dataset.settingsSection === item.section
  navigateToSection(item.section)
  if (alreadyMounted && paneEl.value !== null) {
    void locateInPane(paneEl.value, item.id, token)
    return
  }
  pendingLocate = { id: item.id, section: item.section, token }
}

function onPaneEnter(el: Element): void {
  if (pendingLocate === null) return
  const target = pendingLocate
  if (target.section !== active.value || target.token !== locateToken) return
  pendingLocate = null
  if (el instanceof HTMLElement) {
    void locateInPane(el, target.id, target.token)
  }
}

/*
 * The selection highlight is one absolutely positioned pill that slides to the
 * active item, instead of each item toggling its own background. The pill
 * measures the active button's offset inside the (positioned) list, which
 * covers both the vertical desktop nav and the horizontal narrow one; the
 * first measurement skips its transition so it does not slide in from 0,0.
 */
const navListEl = ref<HTMLElement | null>(null)
const itemEls = new Map<SettingsSection, HTMLElement>()
const pill = ref({ x: 0, y: 0, w: 0, h: 0 })
// Transitions arm one frame after the pill's position is first committed;
// before that every position change applies instantly, so the pill never
// slides in from (0,0) on page open — the ResizeObserver's initial callback
// fires after the first paint, which is exactly what made it animate.
const pillArmed = ref(false)
let pillArmPending = false
let navObserver: ResizeObserver | null = null

function measurePill(): void {
  const item = itemEls.get(active.value)
  if (!item || !navListEl.value) return
  pill.value = {
    x: item.offsetLeft, y: item.offsetTop,
    w: item.offsetWidth, h: item.offsetHeight,
  }
  if (!pillArmed.value && !pillArmPending) {
    pillArmPending = true
    requestAnimationFrame(() =>
      requestAnimationFrame(() => { pillArmed.value = true; pillArmPending = false }))
  }
}

function setItemRef(section: SettingsSection, el: unknown): void {
  if (el instanceof HTMLElement) itemEls.set(section, el)
  else itemEls.delete(section)
}

onMounted(() => {
  measurePill()
  // The narrow layout reflows the nav from vertical to horizontal; re-measure
  // whenever the list box changes size.
  navObserver = new ResizeObserver(() => measurePill())
  if (navListEl.value) navObserver.observe(navListEl.value)
})
onBeforeUnmount(() => {
  navObserver?.disconnect()
  navObserver = null
  cancelLocate()
})
watch(active, () => void nextTick(measurePill))
</script>

<template>
  <div class="page">
    <PageHeader :title="t('settings.title')" />
    <Teleport to="body">
      <div class="settings-feedback" role="status" aria-live="polite" aria-atomic="true">
        <Transition name="saved">
          <div v-if="showSaved" class="settings-feedback__message">
            {{ t('settings.saved') }}
          </div>
        </Transition>
      </div>
    </Teleport>

    <div class="body">
      <div class="section-nav">
        <SettingsSearch @select="onSelectSearchResult" />
        <LiquidGlassSurface intensity="glass" as="nav" class="nav" :aria-label="t('settings.title')">
          <ul ref="navListEl">
            <span
              class="nav__pill"
              aria-hidden="true"
              :class="{ 'nav__pill--armed': pillArmed }"
              :style="{
                transform: `translate(${pill.x}px, ${pill.y}px)`,
                width: `${pill.w}px`,
                height: `${pill.h}px`,
              }"
            />
            <li v-for="section in sections" :key="section">
              <button
                :ref="(el) => setItemRef(section, el)"
                type="button"
                class="nav__item"
                :class="{ 'is-active': active === section }"
                :aria-current="active === section ? 'page' : undefined"
                @click="selectSection(section)"
              >
                <DgIcon :name="SETTINGS_SECTION_ICONS[section]" :size="15" class="nav__icon" />
                <span>{{ t(`settings.nav.${section}`) }}</span>
              </button>
            </li>
          </ul>
        </LiquidGlassSurface>
      </div>

      <div ref="contentEl" class="content dg-scroll">
        <div class="content__inner">
          <Transition name="pane" mode="out-in" @enter="onPaneEnter">
            <div ref="paneEl" class="pane" :key="active" :data-settings-section="active">
              <template v-if="active === 'general'">
                <div class="pane__group" data-setting-id="general-settings">
                  <AppearanceSection />
                </div>
                <UpdateSection />
                <SupportSection />
              </template>
              <template v-else-if="active === 'recording'">
                <PrivacySection />
              </template>
              <template v-else-if="active === 'providers'">
                <ProvidersSection />
              </template>
              <template v-else-if="active === 'storage'">
                <StorageSection />
              </template>
              <AgentAccessSection v-else-if="active === 'agentAccess'" />
            </div>
          </Transition>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.settings-feedback {
  position: fixed;
  bottom: 32px;
  left: 50%;
  transform: translateX(-50%);
  z-index: 1000;
  max-width: calc(100vw - 32px);
  pointer-events: none;
}

.settings-feedback__message {
  padding: 12px 20px;
  border: 1px solid var(--dg-success);
  border-radius: 12px;
  background: var(--dg-surface);
  color: var(--dg-text-primary);
  box-shadow: 0 6px 24px rgb(0 0 0 / 14%);
  font-size: 13px;
}

.saved-enter-active,
.saved-leave-active {
  transition: opacity 150ms ease;
}

.saved-enter-from,
.saved-leave-to {
  opacity: 0;
}

@media (prefers-reduced-motion: reduce) {
  .saved-enter-active,
  .saved-leave-active {
    transition: none;
  }
}

.body {
  display: grid;
  grid-template-columns: var(--dg-settings-nav-width) minmax(0, 1fr);
  gap: 24px;
  flex: 1;
  min-height: 0;
  padding: 0 var(--dg-page-padding) var(--dg-page-padding);
}

.section-nav {
  position: relative;
  z-index: 1;
  display: grid;
  align-self: start;
  min-width: 0;
  grid-template-columns: minmax(0, 1fr);
  gap: 8px;
}

.nav {
  /* The glass level's 24px radius reads bulbous on a tall narrow nav; keep
     the panel radius this view was designed with. */
  border-radius: var(--dg-panel-radius);
  padding: 7px;
}

.nav ul {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.nav__pill {
  position: absolute;
  top: 0;
  left: 0;
  z-index: 0;
  border-radius: 7px;
  background: var(--dg-nav-active-fill);
  /* Same specular top edge as every raised glass surface. */
  box-shadow: var(--dg-nav-active-shadow);
  pointer-events: none;
}

.nav__pill--armed {
  transition:
    transform var(--dg-motion-base) var(--dg-ease-glide),
    width var(--dg-motion-base) var(--dg-ease-glide),
    height var(--dg-motion-base) var(--dg-ease-glide);
}

.nav__item {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  gap: 9px;
  width: 100%;
  min-height: 40px;
  padding: 8px 11px;
  border-radius: 7px;
  color: var(--dg-text-secondary);
  font-size: 13px;
  font-weight: 500;
  text-align: left;
  transition:
    color var(--dg-motion-fast) ease,
    transform var(--dg-motion-fast) var(--dg-ease-out);
}

.nav__icon {
  flex: none;
  opacity: 0.72;
  transition: opacity var(--dg-motion-fast) ease, color var(--dg-motion-fast) ease;
}

.nav__item:hover .nav__icon,
.nav__item.is-active .nav__icon {
  opacity: 1;
}

.nav__item.is-active .nav__icon {
  color: var(--dg-accent-text);
}

/* No hover box: the sliding pill is the only highlight in this nav, and text
   colour alone carries hover feedback. Pressing scales the item down slightly
   for a physical feel. */
.nav__item:hover {
  color: var(--dg-text-primary);
}

.nav__item:active:not(:disabled) {
  transform: scale(0.97);
}

.nav__item.is-active {
  color: var(--dg-nav-active-text);
  font-weight: 620;
}

.nav__item:focus-visible {
  outline: none;
  box-shadow: 0 0 0 3px var(--dg-focus-ring);
}

/*
 * Section switch: the outgoing pane fades, the incoming one fades in with a
 * small upward settle. mode="out-in" keeps both from sharing the layout, which
 * would otherwise stack two full panes for a frame.
 */
.pane {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.pane__group {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

/* Brief accent wash on the setting targeted by global search. The outward
   box-shadow cushions flush rows and groups without shifting layout; buttons
   keep their own fill and show a crisp outer ring instead. */
.pane :deep([data-search-highlight='true']:not(.dg-button)) {
  border-radius: 10px;
  background-color: var(--dg-accent-bg);
  box-shadow:
    0 0 0 6px var(--dg-accent-bg),
    0 0 0 7.5px color-mix(in srgb, var(--dg-accent) 42%, transparent);
  animation: settings-target-wash 1.8s var(--dg-ease-out) both;
}

.pane :deep(.dg-button[data-search-highlight='true']) {
  box-shadow:
    0 0 0 2.5px var(--dg-surface),
    0 0 0 5px var(--dg-accent);
  animation: settings-target-ring 1.8s var(--dg-ease-out) both;
}

@keyframes settings-target-wash {
  0% {
    background-color: var(--dg-accent-bg);
    box-shadow:
      0 0 0 6px var(--dg-accent-bg),
      0 0 0 7.5px color-mix(in srgb, var(--dg-accent) 62%, transparent);
  }
  25% {
    background-color: var(--dg-accent-bg);
    box-shadow:
      0 0 0 6px var(--dg-accent-bg),
      0 0 0 7.5px color-mix(in srgb, var(--dg-accent) 48%, transparent);
  }
  100% {
    background-color: transparent;
    box-shadow:
      0 0 0 6px transparent,
      0 0 0 7.5px transparent;
  }
}

@keyframes settings-target-ring {
  0%,
  30% {
    box-shadow:
      0 0 0 2.5px var(--dg-surface),
      0 0 0 5px var(--dg-accent);
  }
  100% {
    box-shadow:
      0 0 0 2.5px transparent,
      0 0 0 5px transparent;
  }
}

.pane-enter-active,
.pane-leave-active {
  transition:
    opacity var(--dg-motion-base) ease,
    transform var(--dg-motion-base) var(--dg-ease-glide);
}

.pane-enter-from {
  opacity: 0;
  transform: translateY(4px);
}

.pane-leave-to {
  opacity: 0;
}

.content {
  min-width: 0;
}

.content__inner {
  max-width: var(--dg-settings-content-max);
  padding: 6px 8px 16px 8px;
}

@media (max-width: 860px) {
  .body {
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: auto minmax(0, 1fr);
    gap: 14px;
  }

  .nav {
    padding: 6px;
    overflow-x: auto;
  }

  .nav ul {
    flex-direction: row;
    flex-wrap: nowrap;
  }

  .nav__item {
    width: auto;
    white-space: nowrap;
  }

}

@media (prefers-reduced-motion: reduce) {
  .nav__item {
    transition: none;
  }

  .nav__pill--armed {
    transition: none;
  }

  .pane-enter-active,
  .pane-leave-active {
    transition: none;
  }

  .pane :deep([data-search-highlight='true']:not(.dg-button)),
  .pane :deep(.dg-button[data-search-highlight='true']) {
    animation: none;
  }
}

@media (forced-colors: active) {
  .pane :deep([data-search-highlight='true']) {
    outline: 2px solid Highlight;
    outline-offset: 4px;
    background-color: transparent;
    box-shadow: none;
    animation: none;
  }

  .nav {
    border-color: CanvasText;
    background: Canvas;
    box-shadow: none;
  }

  .nav__pill {
    display: none;
  }

  .nav__item {
    color: ButtonText;
  }

  .nav__item.is-active {
    border: 1px solid Highlight;
    background: Highlight;
    color: HighlightText;
  }

  .nav__item:focus-visible {
    outline: 2px solid Highlight;
    outline-offset: 2px;
    box-shadow: none;
  }
}
</style>
