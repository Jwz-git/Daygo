import { defineStore } from 'pinia'
import { computed, ref, watch } from 'vue'
import { useUIVisibilityStore } from '@/stores/uiVisibility'

import {
  getRecordingState,
  onRecordingState,
  onRecordingWarning,
  pauseRecording,
  resumeRecording,
  setRecording,
  type RecordingState,
  type RecordingWarning,
} from '@/api/recording'
import {
  getPermissionState,
  openSystemSettings,
  type PermissionState,
  relaunchForPermission as requestPermissionRelaunch,
  requestScreenRecordingPermission,
  setPermissionRestartArmed,
} from '@/api/system'

export type RecordingLifecycle = 'idle' | 'starting' | 'capturing' | 'paused'
export type RecordingAction = 'start' | 'pause' | 'resume' | 'stop'

const LIFECYCLES: readonly RecordingLifecycle[] = ['idle', 'starting', 'capturing', 'paused']

export function lifecycleOf(value: string | undefined): RecordingLifecycle | null {
  return LIFECYCLES.includes(value as RecordingLifecycle) ? value as RecordingLifecycle : null
}

/** Elapsed minutes since a watchdog warning began; clamped to at least 1 minute. */
export function stallWarningMinutes(sinceTs: number, nowMs: number): number {
  const elapsedSeconds = Math.max(0, nowMs / 1000 - sinceTs)
  return Math.max(1, Math.floor(elapsedSeconds / 60))
}

export const useRecordingStore = defineStore('recording', () => {
  const visibility = useUIVisibilityStore()
  const snapshot = ref<RecordingState | null>(null)
  const loading = ref(false)
  const pendingAction = ref<RecordingAction | null>(null)
  const error = ref<string | null>(null)
  const lifecycle = computed(() => lifecycleOf(snapshot.value?.state))
  const warning = computed<RecordingWarning | null>(() => snapshot.value?.warning ?? null)
  const canControl = computed(() => snapshot.value?.isCaptureOwner === true)
  const captureUnavailable = computed(() => snapshot.value?.permission === 'unknown')
  // Set when a start was blocked because screen recording is not authorized.
  // The UI shows the grant-and-restart guidance while this is true.
  const permissionRequired = ref(false)

  let stopEvents: (() => void) | null = null
  let requestVersion = 0

  /*
   * Show or hide the grant-and-restart guidance, keeping the native
   * permission-restart intent in sync. Arming while the guidance is up makes
   * the next quit — Cmd+Q, Dock, or macOS's own "Quit & Reopen" prompt after
   * the user flips the grant — a terminate-and-relaunch. The flag resets on
   * relaunch, so a failed sync when the shell is absent is safe to ignore.
   */
  function setPermissionGuidance(required: boolean): void {
    permissionRequired.value = required
    setPermissionRestartArmed(required).catch(() => {})
  }

  /*
   * Gate a start on screen-recording authorization. Granted lets the start
   * through. Not granted fires the system prompt (a first-use dialog, or a
   * no-op once denied) and raises permissionRequired so the UI can point the
   * user at System Settings — the grant only applies after a relaunch, so
   * there is no in-session success to wait for. A platform without the query
   * (Windows, or a plain browser) is not gated: the backend already reports
   * whether it can control capture.
   */
  async function ensureScreenRecordingPermission(): Promise<boolean> {
    let permission: PermissionState
    try {
      permission = await getPermissionState()
    } catch {
      return true
    }
    if (permission.screenRecording === 'granted') {
      setPermissionGuidance(false)
      return true
    }
    // Only fire the OS prompt when the platform can still show it. Once the user
    // has denied it, macOS silently ignores the request and the grant can only
    // come from System Settings, so a request call would be a dead end.
    if (permission.canRequest) {
      try {
        await requestScreenRecordingPermission()
      } catch {
        // The prompt could not be shown; the guidance dialog still explains the
        // manual path through System Settings.
      }
    }
    setPermissionGuidance(true)
    return false
  }

  async function openScreenRecordingSettings(): Promise<void> {
    try {
      await openSystemSettings('screen_recording')
    } catch {
      // Best effort: outside a Wails host there is no System Settings to open.
    }
  }

  /*
   * Fully quit and relaunch to apply a newly granted permission. On success the
   * process exits and a fresh instance starts, so there is nothing to refresh;
   * a failure (no desktop shell) surfaces through error.
   */
  async function relaunchForPermission(): Promise<void> {
    try {
      await requestPermissionRelaunch()
    } catch (cause: unknown) {
      error.value = cause instanceof Error ? cause.message : String(cause)
    }
  }

  function dismissPermissionPrompt(): void {
    setPermissionGuidance(false)
  }

  async function refresh(): Promise<void> {
    const version = ++requestVersion
    loading.value = snapshot.value === null
    try {
      const next = await getRecordingState()
      if (version !== requestVersion) return
      snapshot.value = next
      error.value = null
    } catch (cause: unknown) {
      if (version !== requestVersion) return
      error.value = cause instanceof Error ? cause.message : String(cause)
    } finally {
      if (version === requestVersion) loading.value = false
    }
  }

  function startListening(): void {
    if (stopEvents !== null) return
    const stopRecording = onRecordingState((state, lastFrameAtTs) => {
      if (!visibility.visible) return
      if (
        lastFrameAtTs !== undefined &&
        snapshot.value?.state === state &&
        snapshot.value.warning === null
      ) {
        snapshot.value = { ...snapshot.value, lastFrameAtTs }
      } else {
        void refresh()
      }
    })
    const stopWarning = onRecordingWarning(() => {
      if (!visibility.visible) return
      void refresh()
    })
    const stopVisibility = watch(() => visibility.visible, (visible) => {
      if (visible) void refresh()
    })
    stopEvents = () => { stopRecording(); stopWarning(); stopVisibility() }
    if (visibility.visible) void refresh()
  }

  function stopListening(): void {
    stopEvents?.()
    stopEvents = null
  }

  async function perform(action: RecordingAction, minutes = 0): Promise<void> {
    if (pendingAction.value !== null || !canControl.value) return
    if ((action === 'start' || action === 'resume') && captureUnavailable.value) return
    if (action === 'start' && !(await ensureScreenRecordingPermission())) return
    pendingAction.value = action
    error.value = null
    try {
      if (action === 'start') await setRecording(true)
      if (action === 'pause') await pauseRecording(minutes)
      if (action === 'resume') await resumeRecording()
      if (action === 'stop') await setRecording(false)
      await refresh()
    } catch (cause: unknown) {
      const actionError = cause instanceof Error ? cause.message : String(cause)
      await refresh()
      error.value = actionError
    } finally {
      pendingAction.value = null
    }
  }

  return {
    snapshot,
    lifecycle,
    warning,
    loading,
    pendingAction,
    error,
    canControl,
    captureUnavailable,
    permissionRequired,
    refresh,
    startListening,
    stopListening,
    perform,
    openScreenRecordingSettings,
    relaunchForPermission,
    dismissPermissionPrompt,
  }
})
