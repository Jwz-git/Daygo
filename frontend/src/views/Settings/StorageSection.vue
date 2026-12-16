<script setup lang="ts">
import { useSettingsFeedbackStore } from '@/stores/settingsFeedback'
import { computed, onMounted, ref } from 'vue'
import { storeToRefs } from 'pinia'
import { useI18n } from 'vue-i18n'

import { CAPTURE_HEIGHTS, CAPTURE_INTERVAL_SECONDS } from '@/api/dto'
import { useVisibleDiagnostics } from '@/stores/diagnostics'
import { useUIVisibilityStore } from '@/stores/uiVisibility'
import { trackWindowAction, type WindowHoldReason } from '@/lib/windowResume'
import { cancelRecordingDirectoryMove, getRecordingDirectory, getRecordingDirectoryMigration, moveRecordingDirectory, pickRecordingDirectory } from '@/api/recording'
import DgIcon from '@/components/DgIcon.vue'
import DgSelect, { type DgSelectOption } from '@/components/DgSelect.vue'

import SettingGroup from './SettingGroup.vue'
import SettingRow from './SettingRow.vue'
import { useSettingsSection } from './useSettingsSection'

const BYTES_PER_GB = 1024 ** 3

const feedback = useSettingsFeedbackStore()
const { t, locale } = useI18n()
const { state, settings, load, persist, writeFailed } = useSettingsSection()

const intervalSeconds = computed(
  () => settings.value?.capture.intervalSeconds ?? CAPTURE_INTERVAL_SECONDS[2],
)
const captureHeight = computed(() => settings.value?.capture.captureHeight ?? CAPTURE_HEIGHTS[1])

const limitBytes = computed(() => settings.value?.storage.recordingsLimitBytes ?? 0)
const unlimited = computed(() => limitBytes.value === 0)
/** Shown in the GB field when a limit exists; 1 while unlimited. */
const limitGb = computed(() => {
  const bytes = limitBytes.value
  return bytes === 0 ? 1 : bytes / BYTES_PER_GB
})

const recordingDirectory = ref('')
const isWindows = /Windows/i.test(navigator.userAgent)
const moving = ref(false)
const moveFailed = ref(false)
const pendingTarget = ref('')
const cleanupPending = ref(false)
const directoryAvailable = ref(true)
const visibility = useUIVisibilityStore()
const diagnosticsStore = useVisibleDiagnostics(() => visibility.visible)
const { diagnostics, loading: diagnosticsLoading, loadFailed: diagnosticsFailed } = storeToRefs(diagnosticsStore)
const recordingsBytes = computed(() => diagnostics.value?.recordingsBytes ?? 0)
const gbInput = ref('1')
function syncGbInput(): void { gbInput.value = String(limitGb.value) }
const usagePercent = computed(() => {
  const limit = limitBytes.value
  if (limit <= 0) return 0
  return Math.min(100, Math.round((recordingsBytes.value / limit) * 100))
})

/** A diagnostic whose data source does not exist yet is reported in Unavailable. */
function isUnavailable(key: string): boolean {
  return diagnostics.value?.unavailable?.[key] !== undefined
}
const dbStatusLabel = computed(() => {
  switch (diagnostics.value?.dbStatus) {
    case 'read_only': return t('settings.storage.diagnostics.dbStatusReadOnly')
    case 'unavailable': return t('settings.storage.diagnostics.dbStatusUnavailable')
    case 'ok': return t('settings.storage.diagnostics.dbStatusOk')
    default: return t('settings.storage.diagnostics.unavailable')
  }
})
const nativeStateLabel = computed(() => {
  switch (diagnostics.value?.nativeState) {
    case 'restarting': return t('settings.storage.diagnostics.nativeStateRestarting')
    case 'unavailable': return t('settings.storage.diagnostics.nativeStateUnavailable')
    case 'ok': return t('settings.storage.diagnostics.nativeStateOk')
    default: return t('settings.storage.diagnostics.unavailable')
  }
})
const captureOwnerLabel = computed(() => {
  const pid = diagnostics.value?.captureOwnerPid
  return pid != null
    ? t('settings.storage.diagnostics.captureOwnerActive', { pid })
    : t('settings.storage.diagnostics.captureOwnerInactive')
})
const lastCaptureLabel = computed(() => {
  const value = diagnostics.value
  if (!value || isUnavailable('lastCaptureAtTs')) return t('settings.storage.diagnostics.unavailable')
  if (value.lastCaptureAtTs == null) return t('settings.storage.diagnostics.lastCaptureNever')
  return new Date(value.lastCaptureAtTs * 1000).toLocaleString(locale.value)
})
// Static keys keep every reason visible to the i18n reference check.
const windowHoldLabels: Record<WindowHoldReason, () => string> = {
  startup: () => t('settings.storage.diagnostics.windowHold.startup'),
  action: () => t('settings.storage.diagnostics.windowHold.action'),
  route: () => t('settings.storage.diagnostics.windowHold.route'),
  view: () => t('settings.storage.diagnostics.windowHold.view'),
  retained: () => t('settings.storage.diagnostics.windowHold.retained'),
  dialog: () => t('settings.storage.diagnostics.windowHold.dialog'),
  alert: () => t('settings.storage.diagnostics.windowHold.alert'),
  busy: () => t('settings.storage.diagnostics.windowHold.busy'),
  editing: () => t('settings.storage.diagnostics.windowHold.editing'),
}
const windowReleaseLabel = computed(() => {
  const value = diagnostics.value
  if (!value) return t('settings.storage.diagnostics.unavailable')
  const hold = value.windowReleaseHold
  if (!hold) return t('settings.storage.diagnostics.windowReleaseNone')
  return t('settings.storage.diagnostics.windowReleaseHeld', {
    reason: windowHoldLabels[hold.reason](),
    time: new Date(hold.atTs * 1000).toLocaleString(locale.value),
  })
})
const databaseSizeLabel = computed(() => {
  const value = diagnostics.value
  if (!value || value.dbStatus === 'unavailable') return t('settings.storage.diagnostics.unavailable')
  return t('settings.storage.diagnostics.sizeValue', { mb: (value.databaseBytes / (1024 ** 2)).toFixed(1) })
})

onMounted(() => {
  void load()
  void getRecordingDirectory()
    .then((value) => { recordingDirectory.value = value })
    .catch(() => undefined)
  if (isWindows) void getRecordingDirectoryMigration()
    .then((value) => { if (value.phase === 'copying') pendingTarget.value = value.target; cleanupPending.value = value.phase === 'committed'; directoryAvailable.value = value.available })
    .catch(() => undefined)
})

async function performMove(target: string): Promise<void> {
  const done = trackWindowAction()
  moving.value = true
  moveFailed.value = false
  try {
    await moveRecordingDirectory(target)
    recordingDirectory.value = await getRecordingDirectory()
    directoryAvailable.value = true
    pendingTarget.value = ''
    const status = await getRecordingDirectoryMigration()
    cleanupPending.value = status.phase === 'committed'
    feedback.saved()
  } catch {
    moveFailed.value = true
    const pending = await getRecordingDirectoryMigration().catch(() => null)
    pendingTarget.value = pending?.phase === 'copying' ? pending.target : ''
  } finally {
    moving.value = false
    done()
  }
}

// A released page cannot show progress, cancel or retry, so a pick or move
// keeps the hidden window until it settles.
async function chooseDirectory(): Promise<void> {
  const done = trackWindowAction()
  try {
    const target = await pickRecordingDirectory()
    if (!target || target === recordingDirectory.value) return
    if (!window.confirm(t('settings.storage.moveConfirm', { target }))) return
    await performMove(target)
  } catch { moveFailed.value = true } finally { done() }
}

function cancelMove(): void { void cancelRecordingDirectoryMove() }

const intervalOptions = computed<DgSelectOption<number>[]>(() =>
  CAPTURE_INTERVAL_SECONDS.map((seconds) => ({ value: seconds, label: t('settings.storage.intervalOption', { seconds }) })),
)

const heightOptions = computed<DgSelectOption<number>[]>(() =>
  CAPTURE_HEIGHTS.map((height) => ({ value: height, label: t(`settings.storage.heightOption.${height}`) })),
)

function onIntervalChange(seconds: number): void {
  void persist({ intervalSeconds: seconds })
}

function onHeightChange(height: number): void {
  void persist({ captureHeight: height })
}

function onUnlimitedToggle(event: Event): void {
  const checked = (event.target as HTMLInputElement).checked
  if (checked) {
    void persist({ recordingsLimitBytes: 0 })
    return
  }
  const gb = Math.round(parseFloat(gbInput.value))
  void persist({ recordingsLimitBytes: Number.isFinite(gb) && gb >= 1 ? gb * BYTES_PER_GB : BYTES_PER_GB })
}

function onLimitChange(event: Event): void {
  const gb = Math.round(parseFloat((event.target as HTMLInputElement).value))
  if (!Number.isFinite(gb) || gb < 1) {
    // Invalid input reverts to the authoritative value on the next render.
    return
  }
  void persist({ recordingsLimitBytes: gb * BYTES_PER_GB })
}
</script>

<template>
  <SettingGroup
    data-setting-id="recording-quality"
    :title="t('settings.storage.qualityTitle')"
    :hint="t('settings.storage.qualityHint')"
  >
  <SettingRow
    data-setting-id="capture-interval"
    :title="t('settings.storage.interval')"
    :hint="t('settings.storage.intervalHint')"
  >
    <DgSelect
      class="select"
      :model-value="intervalSeconds"
      :options="intervalOptions"
      :disabled="state !== 'ready'"
      :aria-label="t('settings.storage.interval')"
      @update:model-value="onIntervalChange"
    />
  </SettingRow>

  <SettingRow
    data-setting-id="capture-height"
    :title="t('settings.storage.height')"
    :hint="t('settings.storage.heightHint')"
  >
    <DgSelect
      class="select"
      :model-value="captureHeight"
      :options="heightOptions"
      :disabled="state !== 'ready'"
      :aria-label="t('settings.storage.height')"
      @update:model-value="onHeightChange"
    />
  </SettingRow>
  </SettingGroup>

  <SettingGroup data-setting-id="recording-storage" :title="t('settings.nav.storage')">
  <SettingRow data-setting-id="storage-usage" :title="t('settings.storage.usage')">
    <div class="usage">
      <span class="usage__value">
        {{ unlimited
          ? t('settings.storage.usageValueUnlimited', {
            used: (recordingsBytes / BYTES_PER_GB).toFixed(2),
          })
          : t('settings.storage.usageValue', {
            used: (recordingsBytes / BYTES_PER_GB).toFixed(2),
            percent: usagePercent,
          }) }}
      </span>
      <div v-if="!unlimited" class="usage__bar dg-meter" role="presentation">
        <div v-if="usagePercent > 0" class="dg-meter__fill usage__fill" :style="{ width: usagePercent + '%' }" />
      </div>
    </div>
  </SettingRow>
  <SettingRow
    data-setting-id="storage-limit"
    :title="t('settings.storage.limit')"
    :hint="t('settings.storage.limitHint')"
  >
    <div class="limit">
      <label class="limit__unlimited">
        <input
          class="dg-checkbox"
          type="checkbox"
          :checked="unlimited"
          :data-resume-value="String(unlimited)"
          :disabled="state !== 'ready'"
          @change="onUnlimitedToggle"
        >
        {{ t('settings.storage.unlimited') }}
      </label>
      <input
        ref="gbInput"
        class="dg-input limit__value"
        type="number"
        min="1"
        step="1"
        :value="limitGb"
        :data-resume-value="String(limitGb)"
        :disabled="unlimited || state !== 'ready'"
        :aria-label="t('settings.storage.limit')"
        @change="onLimitChange"
      >
      <span class="limit__unit">{{ t('settings.storage.unitGb') }}</span>
    </div>
  </SettingRow>
  </SettingGroup>

  <SettingGroup :title="t('settings.storage.directory')">
    <SettingRow data-setting-id="recording-directory" :title="t('settings.storage.directoryPath')">
      <code class="directory">{{ recordingDirectory || t('settings.storage.directoryUnavailable') }}</code>
    </SettingRow>
    <SettingRow v-if="isWindows" data-setting-id="move-recording-directory" :title="t('settings.storage.moveTitle')" :hint="t('settings.storage.moveHint')">
      <button v-if="!moving" type="button" class="dg-button" :disabled="state !== 'ready'" @click="chooseDirectory">{{ t('settings.storage.moveButton') }}</button>
      <button v-else type="button" class="dg-button" @click="cancelMove">{{ t('settings.storage.moveCancel') }}</button>
    </SettingRow>
    <p v-if="isWindows && moving" role="status">{{ t('settings.storage.moving') }}</p>
    <p v-if="isWindows && !directoryAvailable" role="alert">{{ t('settings.storage.directoryDisconnected') }}</p>
    <p v-if="isWindows && pendingTarget && !moving" role="status">{{ t('settings.storage.moveInterrupted', { target: pendingTarget }) }} <button type="button" class="dg-button dg-button--sm" @click="performMove(pendingTarget)">{{ t('settings.storage.moveRetry') }}</button></p>
    <p v-if="isWindows && cleanupPending && !moving" role="status">{{ t('settings.storage.cleanupPending') }}</p>
    <p v-if="isWindows && moveFailed" role="alert">{{ t('settings.storage.moveFailed') }}</p>
  </SettingGroup>

  <p v-if="diagnostics?.recoveredFromBackup" class="recovered" role="alert">
    <strong>{{ t('settings.storage.diagnostics.recovered') }}</strong>
    {{ t('settings.storage.diagnostics.recoveredDetail', { backup: diagnostics.recoveredFromBackup }) }}
  </p>
  <details class="diagnostics" data-setting-id="diagnostics">
    <summary class="diagnostics__summary">
      <DgIcon class="diagnostics__chevron" name="chevronRight" :size="16" />
      <span class="diagnostics__heading">
        <span class="diagnostics__title">{{ t('settings.storage.diagnostics.title') }}</span>
        <span class="diagnostics__hint">{{ t('settings.storage.diagnostics.hint') }}</span>
      </span>
    </summary>
    <div class="diagnostics__body">
      <div class="diagnostics__actions">
        <button class="dg-button diagnostics__refresh" type="button" :disabled="diagnosticsLoading" @click="diagnosticsStore.load()">
          <DgIcon name="refresh" :size="14" />
          {{ t('settings.storage.diagnostics.refresh') }}
        </button>
      </div>
      <SettingRow data-setting-id="database-status" :title="t('settings.storage.diagnostics.dbStatus')">
        <span class="diag-value">{{ dbStatusLabel }}</span>
      </SettingRow>
      <SettingRow data-setting-id="native-service" :title="t('settings.storage.diagnostics.nativeState')">
        <span class="diag-value">{{ nativeStateLabel }}</span>
      </SettingRow>
      <SettingRow data-setting-id="capture-owner" :title="t('settings.storage.diagnostics.captureOwner')">
        <span class="diag-value">{{ captureOwnerLabel }}</span>
      </SettingRow>
      <SettingRow data-setting-id="last-capture" :title="t('settings.storage.diagnostics.lastCapture')">
        <span class="diag-value">{{ lastCaptureLabel }}</span>
      </SettingRow>
      <SettingRow
        data-setting-id="skipped-cards"
        :title="t('settings.storage.diagnostics.skippedCardsToday')"
        :hint="t('settings.storage.diagnostics.skippedCardsHint')"
      >
        <span class="diag-value" :class="{ 'diag-value--warn': (diagnostics?.skippedCardsToday ?? 0) > 0 }">
          {{ diagnostics ? diagnostics.skippedCardsToday : '—' }}
        </span>
      </SettingRow>
      <SettingRow data-setting-id="pending-batches" :title="t('settings.storage.diagnostics.pendingBatches')">
        <span class="diag-value">{{ isUnavailable('pendingBatches') ? t('settings.storage.diagnostics.unavailable') : (diagnostics?.pendingBatches ?? '—') }}</span>
      </SettingRow>
      <SettingRow data-setting-id="failed-batches" :title="t('settings.storage.diagnostics.failedBatches')">
        <span class="diag-value" :class="{ 'diag-value--warn': !isUnavailable('failedBatches') && (diagnostics?.failedBatches ?? 0) > 0 }">
          {{ isUnavailable('failedBatches') ? t('settings.storage.diagnostics.unavailable') : (diagnostics?.failedBatches ?? '—') }}
        </span>
      </SettingRow>
      <SettingRow data-setting-id="database-size" :title="t('settings.storage.diagnostics.databaseSize')">
        <span class="diag-value">{{ databaseSizeLabel }}</span>
      </SettingRow>
      <SettingRow data-setting-id="slow-queries" :title="t('settings.storage.diagnostics.slowQueries')" :hint="t('settings.storage.diagnostics.counterHint')">
        <span class="diag-value">{{ diagnostics?.storageHealth?.slowQueries ?? t('settings.storage.diagnostics.unavailable') }}</span>
      </SettingRow>
      <SettingRow data-setting-id="query-errors" :title="t('settings.storage.diagnostics.queryErrors')">
        <span class="diag-value">{{ diagnostics?.storageHealth?.queryErrors ?? t('settings.storage.diagnostics.unavailable') }}</span>
      </SettingRow>
      <SettingRow data-setting-id="busy-errors" :title="t('settings.storage.diagnostics.busyErrors')">
        <span class="diag-value">{{ diagnostics?.storageHealth?.busyErrors ?? t('settings.storage.diagnostics.unavailable') }}</span>
      </SettingRow>
      <SettingRow data-setting-id="maintenance-errors" :title="t('settings.storage.diagnostics.maintenanceErrors')">
        <span class="diag-value">{{ diagnostics?.storageHealth?.maintenanceErrors ?? t('settings.storage.diagnostics.unavailable') }}</span>
      </SettingRow>
      <SettingRow
        data-setting-id="window-release"
        :title="t('settings.storage.diagnostics.windowRelease')"
        :hint="t('settings.storage.diagnostics.windowReleaseHint')"
      >
        <span class="diag-value" :class="{ 'diag-value--warn': diagnostics?.windowReleaseHold }">{{ windowReleaseLabel }}</span>
      </SettingRow>
    </div>
  </details>
  <p v-if="diagnosticsFailed" class="write-error" role="alert">{{ t('settings.storage.diagnostics.refreshFailed') }}</p>
  <p v-if="writeFailed" class="write-error" role="alert">{{ t('settings.storage.writeError') }}</p>
</template>

<style scoped>
.select {
  min-width: 128px;
}

.limit {
  display: flex;
  align-items: center;
  gap: 10px;
}

.limit__unlimited {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--dg-text-primary);
  font-size: 13px;
  cursor: pointer;
}

.limit__unlimited:has(input:disabled) {
  cursor: not-allowed;
}

.limit__value {
  width: 88px;
  text-align: right;
}

.limit__unit {
  color: var(--dg-text-secondary);
  font-size: 13px;
}
.usage {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 6px;
  width: 100%;
}

.usage__value {
  color: var(--dg-text-secondary);
  font-size: 12px;
}

.usage__bar {
  width: 180px;
}

.usage__fill {
  --meter-fill: var(--dg-accent);
  transition: width var(--dg-motion-slow) var(--dg-ease-glide);
}

.directory {
  font-family: var(--dg-font-mono);
  font-size: 12px;
  word-break: break-all;
  text-align: right;
}

.diagnostics {
  border-top: 1px solid var(--dg-timeline-grid);
}

.diagnostics__summary {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 14px 2px;
  border-radius: 8px;
  cursor: pointer;
  list-style: none;
}

.diagnostics__summary::-webkit-details-marker {
  display: none;
}

.diagnostics__summary:hover {
  background: var(--dg-input-fill-hover);
}

.diagnostics__summary:focus-visible {
  outline: 2px solid var(--dg-focus-ring);
  outline-offset: 2px;
}

.diagnostics__chevron {
  color: var(--dg-text-secondary);
}

.diagnostics[open] .diagnostics__chevron {
  transform: rotate(90deg);
}

.diagnostics__heading {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.diagnostics__title {
  color: var(--dg-text-primary);
  font-size: 15px;
  font-weight: 650;
}

.diagnostics__hint {
  color: var(--dg-text-secondary);
  font-size: 12px;
}

.diagnostics__actions {
  display: flex;
  justify-content: flex-end;
}

.diagnostics__refresh {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.diagnostics__body :deep(.row:last-child) {
  border-bottom: none;
}

.diag-value {
  color: var(--dg-text-secondary);
  font-size: 13px;
  text-align: right;
  font-variant-numeric: tabular-nums;
}

.diag-value--warn {
  color: var(--dg-danger, #b42318);
  font-weight: 600;
}

.recovered {
  color: var(--dg-danger, #b42318);
  font-size: 13px;
  line-height: 1.5;
}

.recovered strong {
  display: block;
  font-weight: 600;
}

.write-error {
  color: var(--dg-danger, #b42318);
  font-size: 13px;
}

@media (max-width: 620px) {
  .limit {
    justify-content: space-between;
  }
}
</style>
