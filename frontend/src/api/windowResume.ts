import { shallowRef, triggerRef, watchPostEffect } from 'vue'
import { ConfirmWindowRelease, ReportWindowReleaseHold, TakeWindowResumeState, TakeStatusPanelPlanDay } from '../../bindings/github.com/Jwz-git/Daygo/internal/app/backend'
import { desktopRuntime, hasDesktopBridge } from './desktopBridge'
import type { WindowResumeDTO } from '../../bindings/github.com/Jwz-git/Daygo/internal/app/models'
import { restoreWindow, windowSnapshotOrHold, type WindowHoldReason } from '@/lib/windowResume'
import { calendarDayQuery } from '@/lib/calendarDate'

export async function recoverWindow(): Promise<WindowResumeDTO | null> {
  if (!hasDesktopBridge() || new URLSearchParams(location.search).get('resume') !== '1') return null
  const snapshot = await TakeWindowResumeState().catch(() => null)
  history.replaceState(history.state, '', location.pathname + location.hash)
  if (snapshot) restoreWindow(snapshot)
  return snapshot
}

export function onWindowRelease(
  isVisible: () => boolean,
  holdReason: (snapshot: WindowResumeDTO) => WindowHoldReason | null,
): () => void {
  let cancelPending = () => {}
  const unsubscribe = desktopRuntime()?.EventsOnMultiple('ui:prepare-window-release', (token) => {
    if (typeof token !== 'number' || !Number.isSafeInteger(token) || token <= 0) return
    cancelPending()
    // Guards include both Vue state and rendered editor/dialog attributes.
    // Observe them only while this red-close request is pending.
    const domChanged = shallowRef(0)
    const observer = new MutationObserver(() => triggerRef(domChanged))
    observer.observe(document.body, {
      subtree: true, childList: true, attributes: true,
      attributeFilter: ['role', 'aria-busy', 'contenteditable', 'class', 'open',
        'data-journal-field', 'data-retain-window', 'data-resume-value'],
    })
    // Report only changes, so a page that stays busy sends one status word.
    let sequence = 0
    let reported: WindowHoldReason | null = null
    const stopCheck = watchPostEffect(() => {
      void domChanged.value
      if (isVisible()) {
        cancelPending()
        return
      }
      const snapshot = windowSnapshotOrHold()
      const reason = typeof snapshot === 'string' ? snapshot : holdReason(snapshot)
      if (reason === null && typeof snapshot !== 'string') {
        cancelPending()
        void ConfirmWindowRelease(token, snapshot).catch(() => {})
      } else if (reason !== null && reason !== reported) {
        reported = reason
        void ReportWindowReleaseHold(token, reason, ++sequence).catch(() => {})
      }
    })
    cancelPending = () => {
      observer.disconnect()
      stopCheck()
      cancelPending = () => {}
    }
  }, -1)
  return () => { unsubscribe?.(); cancelPending() }
}

// The native action can arrive before a released WebView finishes bootstrapping.
export async function connectStatusPanelPlanNavigation(open: (day: string) => Promise<unknown>): Promise<void> {
  const runtime = desktopRuntime()
  if (!runtime) return
  let pending = Promise.resolve()
  function drain(): Promise<void> {
    pending = pending.then(async () => {
      const day = calendarDayQuery(await TakeStatusPanelPlanDay())
      if (day) await open(day)
    }).catch(() => {})
    return pending
  }
  runtime.EventsOnMultiple('ui:show-status-panel-plans', () => { void drain() }, -1)
  await drain()
}
