import { desktopRuntime } from '@/api/desktopBridge'
import { CancelRecordingDirectoryMove, GetRecordingDirectory, GetRecordingDirectoryMigration, GetRecordingState, MoveRecordingDirectory, PauseRecording, PickRecordingDirectory, ResumeRecording, SetRecording, SetStatusItemLabels } from '../../bindings/github.com/Jwz-git/Daygo/internal/app/backend'
import type * as app from '../../bindings/github.com/Jwz-git/Daygo/internal/app/models'

export type RecordingWarningKind = 'no_frames'

export interface RecordingWarning {
  kind: RecordingWarningKind
  sinceTs: number
}

export type RecordingState = Omit<app.RecordingStateDTO, 'warning'> & {
  warning: RecordingWarning | null
}
export type StatusItemLabels = app.StatusItemLabelsDTO

export function parseRecordingWarning(value: unknown): RecordingWarning | null {
  if (typeof value !== 'object' || value === null) return null
  const candidate = value as { kind?: unknown; sinceTs?: unknown }
  if (candidate.kind !== 'no_frames') return null
  if (typeof candidate.sinceTs !== 'number' || !Number.isFinite(candidate.sinceTs)) return null
  return { kind: 'no_frames', sinceTs: candidate.sinceTs }
}

export async function getRecordingState(): Promise<RecordingState> {
  const raw = await GetRecordingState()
  return {
    ...raw,
    warning: parseRecordingWarning((raw as { warning?: unknown }).warning),
  }
}
export async function setRecording(enabled: boolean): Promise<void> { return SetRecording(enabled) }
export async function pauseRecording(minutes = 0): Promise<void> { return PauseRecording(minutes) }
export async function resumeRecording(): Promise<void> { return ResumeRecording() }
export async function getRecordingDirectory(): Promise<string> { return GetRecordingDirectory() }
export interface RecordingDirectoryMigration { source: string; target: string; phase: string; available: boolean }
export async function getRecordingDirectoryMigration(): Promise<RecordingDirectoryMigration> { return GetRecordingDirectoryMigration() }
export async function pickRecordingDirectory(): Promise<string> { return PickRecordingDirectory() }
export async function moveRecordingDirectory(path: string): Promise<void> { return MoveRecordingDirectory(path) }
export async function cancelRecordingDirectoryMove(): Promise<void> { return CancelRecordingDirectoryMove() }

// setStatusItemLabels pushes the localized menu-bar strings to the backend,
// which forwards them to the native status item. The item lives outside the
// webview, so vue-i18n cannot reach it directly. Best-effort: outside a Wails
// host (standalone preview) the generated binding is absent, so the failure is
// swallowed rather than surfaced.
export async function setStatusItemLabels(labels: StatusItemLabels): Promise<void> {
  try {
    await SetStatusItemLabels(labels)
  } catch {
    // No native host, or the status item is unavailable on this platform.
  }
}
interface RecordingEventPayload { state?: unknown; lastFrameAtTs?: unknown }
export function onRecordingState(callback: (state: string, lastFrameAtTs?: number) => void): () => void {
  const runtime = desktopRuntime()
  if (typeof runtime?.EventsOnMultiple !== 'function') return () => undefined
  return runtime.EventsOnMultiple('recording:state', (...data: unknown[]) => {
    const value = data[0]
    if (typeof value !== 'object' || value === null || !('state' in value)) return
    const { state, lastFrameAtTs } = value as RecordingEventPayload
    if (typeof state === 'string') {
      callback(state, typeof lastFrameAtTs === 'number' && Number.isFinite(lastFrameAtTs) ? lastFrameAtTs : undefined)
    }
  }, -1) ?? (() => undefined)
}

export function onRecordingWarning(callback: (warning: RecordingWarning) => void): () => void {
  const runtime = desktopRuntime()
  if (typeof runtime?.EventsOnMultiple !== 'function') return () => undefined
  return runtime.EventsOnMultiple('recording:warning', (...data: unknown[]) => {
    const parsed = parseRecordingWarning(data[0])
    if (parsed !== null) callback(parsed)
  }, -1) ?? (() => undefined)
}
