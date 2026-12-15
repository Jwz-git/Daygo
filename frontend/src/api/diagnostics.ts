import { hasDesktopBridge } from '@/api/desktopBridge'
import { GetDiagnostics } from '../../bindings/github.com/Jwz-git/Daygo/internal/app/backend'
import type * as app from '../../bindings/github.com/Jwz-git/Daygo/internal/app/models'
import type { WireDTO } from '@/api/dto'
import { WINDOW_HOLD_REASONS, type WindowHoldReason } from '@/lib/windowResume'

// Wails generates Go pointers as optional fields, although JSON sends null.
// Normalize those fields once at the boundary so consumers see the real shape.
export type DiagnosticsDTO = Omit<WireDTO<app.DiagnosticsDTO>,
  'lastCaptureAtTs' | 'captureOwnerPid' | 'storageHealth' | 'windowReleaseHold'> & {
  lastCaptureAtTs: number | null
  captureOwnerPid: number | null
  storageHealth: WireDTO<app.StorageHealthDTO> | null
  windowReleaseHold: WindowReleaseHold | null
}

export interface WindowReleaseHold { reason: WindowHoldReason; atTs: number }

// Unknown words from a newer backend are dropped rather than rendered raw.
function parseWindowReleaseHold(value: unknown): WindowReleaseHold | null {
  if (typeof value !== 'object' || value === null) return null
  const { reason, atTs } = value as Record<string, unknown>
  if (typeof reason !== 'string' || typeof atTs !== 'number' || !Number.isSafeInteger(atTs) ||
      !(WINDOW_HOLD_REASONS as readonly string[]).includes(reason)) return null
  return { reason: reason as WindowHoldReason, atTs }
}

export const DIAGNOSTICS_UNAVAILABLE = 'diagnostics_unavailable'
export async function getDiagnostics(): Promise<DiagnosticsDTO> {
  if (!hasDesktopBridge()) {
    throw new Error(DIAGNOSTICS_UNAVAILABLE)
  }
  const result = await GetDiagnostics()
  return {
    ...result,
    lastCaptureAtTs: result.lastCaptureAtTs ?? null,
    captureOwnerPid: result.captureOwnerPid ?? null,
    storageHealth: result.storageHealth ?? null,
    windowReleaseHold: parseWindowReleaseHold(result.windowReleaseHold as unknown),
  }
}
