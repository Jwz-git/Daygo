<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useVisibleInterval } from '@/lib/visibleInterval'
import { storeToRefs } from 'pinia'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import { stallWarningMinutes, useRecordingStore, type RecordingAction } from '@/stores/recording'
import { useUIVisibilityStore } from '@/stores/uiVisibility'

const store = useRecordingStore()
const visibility = useUIVisibilityStore()
const router = useRouter()
const { lifecycle, loading, permissionRequired, snapshot, warning, captureUnavailable } = storeToRefs(store)
const { t, locale } = useI18n()

const stateKey = computed(() => loading.value ? 'loading' : captureUnavailable.value ? 'unavailable' : lifecycle.value ?? 'unknown')

const action = computed<RecordingAction | null>(() => {
  if (loading.value) return null
  if (lifecycle.value === 'idle') return 'start'
  if (lifecycle.value === 'capturing') return 'pause'
  if (lifecycle.value === 'paused') return 'resume'
  return null
})

// A pause offers a duration; 0 means indefinite. The backend accepts exactly
// this set (internal/app/recording_binding.go PauseRecording). Labels are shared
// with the native menu bar so both surfaces read identically.
const PAUSE_OPTIONS: readonly { minutes: number; labelKey: string }[] = [
  { minutes: 15, labelKey: 'recording.menuBar.pause15' },
  { minutes: 30, labelKey: 'recording.menuBar.pause30' },
  { minutes: 60, labelKey: 'recording.menuBar.pause60' },
  { minutes: 0, labelKey: 'recording.menuBar.pauseIndefinite' },
]
const menuOpen = ref(false)
const unavailableOpen = ref(false)
const checkingCapture = ref(false)

async function retryCapture(): Promise<void> {
  if (checkingCapture.value) return
  checkingCapture.value = true
  try {
    await store.refresh()
    if (!captureUnavailable.value) unavailableOpen.value = false
  } finally {
    checkingCapture.value = false
  }
}
const now = ref(Date.now())
useVisibleInterval(() => { now.value = Date.now() }, 30_000)
// A lifecycle change (including the backend's own auto-resume) dismisses the menu.
watch(lifecycle, () => { menuOpen.value = false })
watch(warning, () => { now.value = Date.now() })

// Unavailable capture is the root cause of any frame stall, so its dialog
// replaces the stall warning until capture is available again.
const hasWarning = computed(() => warning.value !== null && !captureUnavailable.value)
const canOpenMenu = computed(() => !captureUnavailable.value && (action.value === 'pause' || hasWarning.value))

const warningText = computed<string | null>(() => {
  const active = warning.value
  if (active === null || !hasWarning.value) return null
  return t('recording.warning.noFrames', {
    minutes: stallWarningMinutes(active.sinceTs, now.value),
  })
})

const displayLabel = computed(() => {
  if (hasWarning.value) return t('recording.warning.railLabel')
  const ends = snapshot.value?.pauseEndsAtTs
  if (!captureUnavailable.value && lifecycle.value === 'paused' && ends != null && ends * 1000 > now.value) {
    const time = new Date(ends * 1000).toLocaleTimeString(locale.value, { hour: '2-digit', minute: '2-digit' })
    return t('recording.menuBar.pausedUntil', { time })
  }
  return t(`recording.state.${stateKey.value}`)
})

const triggerTitle = computed(() => warningText.value ?? displayLabel.value)

function onSelectPause(minutes: number): void {
  menuOpen.value = false
  void store.perform('pause', minutes)
}

function onViewDiagnostics(): void {
  menuOpen.value = false
  void router.push({ name: 'settings', query: { section: 'storage' } })
}

function closeMenu(): void { menuOpen.value = false }

function onTriggerClick(): void {
  if (captureUnavailable.value) { unavailableOpen.value = true; return }
  // Pausing or an active warning opens the menu; the other transitions are immediate.
  if (canOpenMenu.value) { menuOpen.value = !menuOpen.value; return }
  menuOpen.value = false
  const a = action.value
  if (a !== null) void store.perform(a)
}

function onOpenSettings(): void {
  void store.openScreenRecordingSettings()
}

function onRelaunch(): void {
  void store.relaunchForPermission()
}

function onDismiss(): void {
  store.dismissPermissionPrompt()
}
</script>

<template>
  <div class="recording-control" :class="{ 'is-window-hidden': !visibility.visible }">
    <button
      type="button"
      class="recording-control__trigger"
      :class="[`is-${stateKey}`, { 'has-warning': hasWarning }]"
      :title="triggerTitle"
      :disabled="loading || (action === null && !hasWarning && !captureUnavailable)"
      :aria-expanded="canOpenMenu ? menuOpen : undefined"
      @click="onTriggerClick"
    >
      <span class="recording-control__glyph" aria-hidden="true">
        <span class="recording-control__dot" />
      </span>
      <span class="recording-control__label">{{ displayLabel }}</span>
    </button>

    <div v-if="menuOpen" class="pause-menu__backdrop" @click="closeMenu" />
    <Transition name="pause-menu">
      <div v-if="menuOpen" class="pause-menu dg-popover" role="menu" :aria-label="t('recording.menuBar.pauseMenu')">
        <div v-if="warningText !== null" class="pause-menu__warning" role="status">
          <p class="pause-menu__warning-text">{{ warningText }}</p>
          <button
            type="button"
            role="menuitem"
            class="dg-button dg-button--sm pause-menu__diagnostics"
            @click="onViewDiagnostics"
          >
            {{ t('recording.warning.viewDiagnostics') }}
          </button>
        </div>
        <div v-if="warningText !== null && action === 'pause'" class="pause-menu__divider" aria-hidden="true" />
        <template v-if="action === 'pause'">
          <button
            v-for="opt in PAUSE_OPTIONS"
            :key="opt.minutes"
            type="button"
            role="menuitem"
            class="pause-menu__item"
            @click="onSelectPause(opt.minutes)"
          >
            {{ t(opt.labelKey) }}
          </button>
        </template>
      </div>
    </Transition>

    <Teleport to="body">
      <div v-if="unavailableOpen" class="recording-permission" role="dialog" aria-modal="true" :aria-label="t('recording.unavailable.title')">
        <div class="recording-permission__backdrop" @click="unavailableOpen = false" />
        <div class="recording-permission__panel">
          <h2 class="recording-permission__title">{{ t('recording.unavailable.title') }}</h2>
          <p class="recording-permission__body">{{ t('recording.unavailable.body') }}</p>
          <p v-if="snapshot?.reason === 'capture_unsupported'" class="recording-permission__body">{{ t('recording.unavailable.gnome') }}</p>
          <div class="recording-permission__actions">
            <button type="button" class="dg-button" @click="unavailableOpen = false">{{ t('recording.permission.dismiss') }}</button>
            <button type="button" class="dg-button dg-button--primary" :disabled="checkingCapture" @click="retryCapture">{{ t('recording.unavailable.retry') }}</button>
          </div>
        </div>
      </div>
      <div
        v-if="permissionRequired"
        class="recording-permission"
        role="dialog"
        aria-modal="true"
        :aria-label="t('recording.permission.title')"
      >
        <div class="recording-permission__backdrop" @click="onDismiss" />
        <div class="recording-permission__panel">
          <h2 class="recording-permission__title">{{ t('recording.permission.title') }}</h2>
          <p class="recording-permission__body">{{ t('recording.permission.body') }}</p>
          <ol class="recording-permission__steps">
            <li>{{ t('recording.permission.step1') }}</li>
            <li>{{ t('recording.permission.step2') }}</li>
            <li>{{ t('recording.permission.step3') }}</li>
          </ol>
          <div class="recording-permission__actions">
            <button type="button" class="dg-button" @click="onDismiss">
              {{ t('recording.permission.dismiss') }}
            </button>
            <button type="button" class="dg-button" @click="onOpenSettings">
              {{ t('recording.permission.openSettings') }}
            </button>
            <button type="button" class="dg-button dg-button--primary" @click="onRelaunch">
              {{ t('recording.permission.relaunch') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.recording-control { position: relative; width: 100%; }

.recording-control__trigger {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 6px;
  width: 100%;
  height: var(--dg-rail-item-size);
  padding: 0 4px;
  border: none;
  background: none;
  color: var(--dg-text-secondary);
  cursor: pointer;
  transition: color var(--dg-motion-fast) ease;
}

.recording-control__glyph {
  display: grid;
  place-items: center;
  width: var(--dg-rail-selection-size);
  height: var(--dg-rail-selection-size);
  border-radius: var(--dg-rail-selection-radius);
  transition:
    background var(--dg-motion-base) var(--dg-ease-out),
    box-shadow var(--dg-motion-base) var(--dg-ease-out);
}

.recording-control__label {
  max-width: 100%;
  overflow: hidden;
  font-size: var(--dg-rail-label-size);
  font-weight: 520;
  line-height: 1.1;
  letter-spacing: 0.01em;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.recording-control__trigger:hover:not(:disabled) { color: var(--dg-text-primary); }
.recording-control__trigger:hover:not(:disabled) .recording-control__glyph { background: var(--dg-hover-fill); }

.recording-control__trigger:focus-visible { outline: none; }

.recording-control__trigger:focus-visible .recording-control__glyph {
  box-shadow: 0 0 0 3px var(--dg-focus-ring);
}

.recording-control__trigger:disabled { opacity: 0.4; cursor: default; }

.recording-control__dot {
  position: relative;
  width: 10px;
  height: 10px;
  border: 2px solid var(--dg-text-muted);
  border-radius: 50%;
  background: transparent;
  transition: border-color var(--dg-motion-base) ease, background var(--dg-motion-base) ease;
}

.is-capturing .recording-control__dot {
  border-color: var(--dg-success);
  background: var(--dg-success);
}

.is-capturing .recording-control__dot::after {
  position: absolute;
  inset: -4px;
  border-radius: 50%;
  border: 1.5px solid var(--dg-success);
  content: '';
  opacity: 0;
  animation: rec-pulse 2.4s cubic-bezier(0.22, 1, 0.36, 1) infinite;
}

.is-window-hidden .is-capturing .recording-control__dot::after {
  animation-play-state: paused;
}

@keyframes rec-pulse {
  0% { transform: scale(0.8); opacity: 0.65; }
  75%, 100% { transform: scale(1.9); opacity: 0; }
}

@media (prefers-reduced-motion: reduce) {
  .is-capturing .recording-control__dot::after { animation: none; display: none; }
}

.is-starting .recording-control__dot,
.is-loading .recording-control__dot { border-color: var(--dg-accent); background: var(--dg-accent); }
.is-paused .recording-control__dot { border-color: var(--dg-warning); background: var(--dg-warning); }

.has-warning .recording-control__dot {
  border-color: var(--dg-warning);
  background: var(--dg-warning);
}

.has-warning .recording-control__dot::after {
  border-color: var(--dg-warning);
}

.has-warning .recording-control__label {
  color: var(--dg-warning);
}

.pause-menu__warning {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-width: 220px;
  padding: 8px 10px;
  border: 1px solid color-mix(in srgb, var(--dg-warning) 35%, transparent);
  border-radius: 8px;
  background: color-mix(in srgb, var(--dg-warning) 13%, transparent);
}

.pause-menu__warning-text {
  margin: 0;
  color: var(--dg-text-primary);
  font-size: 12px;
  line-height: 1.45;
}

.pause-menu__diagnostics {
  align-self: flex-start;
}

.pause-menu__divider {
  height: 1px;
  margin: 6px 4px;
  background: var(--dg-divider);
}

.pause-menu__backdrop {
  position: fixed;
  inset: 0;
  z-index: 30;
}

.pause-menu {
  position: absolute;
  left: calc(100% + 8px);
  bottom: 0;
  z-index: 40;
  display: flex;
  flex-direction: column;
  min-width: 148px;
  padding: 6px;
  border-radius: 12px;
  /* Surface, border and shadow come from .dg-popover, defined for both
     appearances (the old --dg-surface-raised was never defined, so the menu
     fell back to near-black and its dark light-mode text vanished). The
     Transition below owns the entrance, so the popover's own is off. */
  animation: none;
}

.pause-menu__item {
  padding: 8px 12px;
  border: none;
  border-radius: 8px;
  background: none;
  color: var(--dg-text-primary);
  font-size: 13px;
  text-align: left;
  white-space: nowrap;
  cursor: pointer;
  transition: background var(--dg-motion-base) ease;
}

.pause-menu__item:hover { background: var(--dg-hover-fill); }

.pause-menu-enter-active,
.pause-menu-leave-active { transition: opacity var(--dg-motion-base) ease, transform var(--dg-motion-base) ease; }

.pause-menu-enter-from,
.pause-menu-leave-to { opacity: 0; transform: translateX(-6px); }

.recording-permission {
  position: fixed;
  inset: 0;
  z-index: 100;
  display: flex;
  align-items: center;
  justify-content: center;
}

.recording-permission__backdrop {
  position: absolute;
  inset: 0;
  background: rgba(0, 0, 0, 0.4);
}

.recording-permission__panel {
  position: relative;
  width: min(420px, calc(100vw - 48px));
  padding: 24px;
  border-radius: 14px;
  border: 1px solid var(--lg-border-dense);
  background: var(--dg-surface);
  color: var(--dg-text-primary);
  box-shadow: var(--lg-shadow-dense);
  text-align: left;
}

.recording-permission__title {
  margin: 0 0 8px;
  font-size: 16px;
  font-weight: 600;
}

.recording-permission__body {
  margin: 0 0 12px;
  font-size: 13px;
  line-height: 1.5;
  color: var(--dg-text-secondary);
}

.recording-permission__steps {
  margin: 0 0 20px;
  padding-left: 20px;
  font-size: 13px;
  line-height: 1.6;
  color: var(--dg-text-secondary);
}

.recording-permission__actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 8px;
}




</style>
