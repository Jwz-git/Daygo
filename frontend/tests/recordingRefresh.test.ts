import assert from 'node:assert/strict'
import test from 'node:test'
import { createPinia, setActivePinia } from 'pinia'

import { useRecordingStore } from '@/stores/recording'
import { useUIVisibilityStore } from '@/stores/uiVisibility'
import { nativeFixtureWindow } from './nativeFixtureWindow'

test('healthy frames update the timestamp without a binding read and hidden events coalesce', async () => {
  const previous = { window: globalThis.window, document: globalThis.document }
  const listeners = new Map<string, (payload: unknown) => void>()
  let reads = 0
  globalThis.window = nativeFixtureWindow(Object.assign(new EventTarget(), {
    go: { app: { Backend: {
      GetUIVisibility: async () => ({ visible: true }),
      GetRecordingState: async () => {
        reads++
        return { state: 'capturing', permission: 'granted', isCaptureOwner: true, lastFrameAtTs: 10 }
      },
    } } },
    runtime: { EventsOnMultiple: (name: string, handler: (payload: unknown) => void) => {
      listeners.set(name, handler)
      return () => { listeners.delete(name) }
    } },
  }) as unknown as Window & typeof globalThis)
  globalThis.document = Object.assign(new EventTarget(), { visibilityState: 'visible' }) as unknown as Document
  setActivePinia(createPinia())
  const visibility = useUIVisibilityStore()
  const recording = useRecordingStore()
  const flush = () => new Promise<void>((done) => setImmediate(done))
  try {
    visibility.start()
    recording.startListening()
    await flush()
    assert.equal(reads, 1)
    listeners.get('recording:state')?.({ state: 'capturing', lastFrameAtTs: 11 })
    await flush()
    assert.equal(reads, 1)
    assert.equal(recording.snapshot?.lastFrameAtTs, 11)

    listeners.get('ui:visibility-changed')?.({ visible: false })
    listeners.get('recording:state')?.({ state: 'paused' })
    listeners.get('recording:state')?.({ state: 'capturing', lastFrameAtTs: 12 })
    await flush()
    assert.equal(reads, 1)
    listeners.get('ui:visibility-changed')?.({ visible: true })
    await flush()
    assert.equal(reads, 2)

    // The desktop suppresses healthy frame events in the background.
    listeners.get('ui:visibility-changed')?.({ visible: false })
    await flush()
    assert.equal(reads, 2)
    listeners.get('ui:visibility-changed')?.({ visible: true })
    await flush()
    assert.equal(reads, 3)
  } finally {
    recording.stopListening()
    visibility.stop()
    Object.assign(globalThis, previous)
  }
})

test('recording warning refreshes on set, clears on frame while active, ignores hidden events and unknown kinds', async () => {
  const previous = { window: globalThis.window, document: globalThis.document }
  const listeners = new Map<string, (payload: unknown) => void>()
  let reads = 0
  let currentState: {
    state: string
    permission: string
    isCaptureOwner: boolean
    lastFrameAtTs: number
    warning: unknown
  } = {
    state: 'capturing',
    permission: 'granted',
    isCaptureOwner: true,
    lastFrameAtTs: 100,
    warning: null,
  }
  globalThis.window = nativeFixtureWindow(Object.assign(new EventTarget(), {
    go: { app: { Backend: {
      GetUIVisibility: async () => ({ visible: true }),
      GetRecordingState: async () => {
        reads++
        return { ...currentState }
      },
    } } },
    runtime: { EventsOnMultiple: (name: string, handler: (payload: unknown) => void) => {
      listeners.set(name, handler)
      return () => { listeners.delete(name) }
    } },
  }) as unknown as Window & typeof globalThis)
  globalThis.document = Object.assign(new EventTarget(), { visibilityState: 'visible' }) as unknown as Document
  setActivePinia(createPinia())
  const visibility = useUIVisibilityStore()
  const recording = useRecordingStore()
  const flush = () => new Promise<void>((done) => setImmediate(done))
  try {
    visibility.start()
    recording.startListening()
    await flush()
    assert.equal(reads, 1)
    assert.equal(recording.warning, null)

    // Unknown warning event kind is ignored and triggers no binding read.
    listeners.get('recording:warning')?.({ kind: 'invented', sinceTs: 100 })
    await flush()
    assert.equal(reads, 1)
    assert.equal(recording.warning, null)

    // Watchdog warning raises: recording:warning triggers a refresh.
    currentState = { ...currentState, warning: { kind: 'no_frames', sinceTs: 100 } }
    listeners.get('recording:warning')?.({ kind: 'no_frames', sinceTs: 100 })
    await flush()
    assert.equal(reads, 2)
    assert.deepEqual(recording.warning, { kind: 'no_frames', sinceTs: 100 })

    // A frame event while warning is active re-reads GetRecordingState to clear the warning.
    currentState = { ...currentState, lastFrameAtTs: 180, warning: null }
    listeners.get('recording:state')?.({ state: 'capturing', lastFrameAtTs: 180 })
    await flush()
    assert.equal(reads, 3)
    assert.equal(recording.warning, null)
    assert.equal(recording.snapshot?.lastFrameAtTs, 180)

    // While hidden, warning events do not trigger reads; becoming visible refreshes once.
    listeners.get('ui:visibility-changed')?.({ visible: false })
    currentState = { ...currentState, warning: { kind: 'no_frames', sinceTs: 180 } }
    listeners.get('recording:warning')?.({ kind: 'no_frames', sinceTs: 180 })
    await flush()
    assert.equal(reads, 3)
    assert.equal(recording.warning, null)

    listeners.get('ui:visibility-changed')?.({ visible: true })
    await flush()
    assert.equal(reads, 4)
    assert.deepEqual(recording.warning, { kind: 'no_frames', sinceTs: 180 })

    // Unknown warning kind returned by GetRecordingState normalizes to null.
    currentState = { ...currentState, warning: { kind: 'future_kind', sinceTs: 200 } }
    await recording.refresh()
    assert.equal(reads, 5)
    assert.equal(recording.warning, null)
    assert.equal(recording.snapshot?.warning, null)
  } finally {
    recording.stopListening()
    visibility.stop()
    Object.assign(globalThis, previous)
  }
})

test('unavailable capture preserves lifecycle and owner, blocks start, and recovers after refresh', async () => {
  const previous = globalThis.window
  let available = false
  let starts = 0
  globalThis.window = nativeFixtureWindow({ go: { app: { Backend: {
    GetRecordingState: async () => ({ state: 'idle', permission: available ? 'granted' : 'unknown', isCaptureOwner: true, reason: available ? null : 'capture_unsupported' }),
    GetPermissionState: async () => ({ screenRecording: 'granted', notifications: 'denied', canRequest: false }),
    SetRecording: async () => { starts++ },
    SetPermissionRestartArmed: async () => {},
  } } } } as unknown as Window & typeof globalThis)
  setActivePinia(createPinia())
  const store = useRecordingStore()
  try {
    await store.refresh()
    assert.equal(store.lifecycle, 'idle')
    assert.equal(store.canControl, true)
    assert.equal(store.captureUnavailable, true)
    await store.perform('start')
    assert.equal(starts, 0)
    available = true
    await store.refresh()
    assert.equal(store.captureUnavailable, false)
    await store.perform('start')
    assert.equal(starts, 1)
  } finally { globalThis.window = previous }
})

test('unavailable recording button stays actionable and shows the localized service state', async () => {
  const { createSSRApp } = await import('vue')
  const { renderToString } = await import('@vue/server-renderer')
  const { createI18n } = await import('vue-i18n')
  const { createMemoryHistory, createRouter } = await import('vue-router')
  const { loadLocale } = await import('../src/locales')
  const { default: RecordingControl } = await import('../src/layout/RecordingControl.vue')
  const previous = globalThis.window
  globalThis.window = nativeFixtureWindow({ go: { app: { Backend: {
    GetRecordingState: async () => ({ state: 'idle', permission: 'unknown', isCaptureOwner: true, reason: 'capture_unsupported' }),
  } } }, setInterval: () => 1, clearInterval: () => {} } as unknown as Window & typeof globalThis)
  const pinia = createPinia()
  setActivePinia(pinia)
  try {
    await useRecordingStore().refresh()
    const app = createSSRApp(RecordingControl)
    app.use(pinia)
    // The warning menu links to diagnostics, so the control injects the router.
    app.use(createRouter({ history: createMemoryHistory(), routes: [{ path: '/', component: { render: () => null } }] }))
    app.use(createI18n({ legacy: false, locale: 'zh-CN', messages: { 'zh-CN': await loadLocale('zh-CN') } }))
    const html = await renderToString(app)
    assert.ok(html.includes('服务不可用'))
    assert.ok(!html.includes('状态未知'))
    const trigger = html.match(/<button[^>]*recording-control__trigger[^>]*>/)?.[0]
    assert.ok(trigger)
    assert.ok(!trigger.includes('disabled'))
  } finally { globalThis.window = previous }
})

test('unavailable capture supersedes a frame-stall warning on the recording button', async () => {
  const { createSSRApp } = await import('vue')
  const { renderToString } = await import('@vue/server-renderer')
  const { createI18n } = await import('vue-i18n')
  const { createMemoryHistory, createRouter } = await import('vue-router')
  const { loadLocale } = await import('../src/locales')
  const { default: RecordingControl } = await import('../src/layout/RecordingControl.vue')
  const previous = globalThis.window
  let permission = 'unknown'
  globalThis.window = nativeFixtureWindow({ go: { app: { Backend: {
    GetRecordingState: async () => ({
      state: 'capturing',
      permission,
      isCaptureOwner: true,
      reason: permission === 'unknown' ? 'capture_unsupported' : null,
      warning: { kind: 'no_frames', sinceTs: 100 },
    }),
  } } }, setInterval: () => 1, clearInterval: () => {} } as unknown as Window & typeof globalThis)
  const pinia = createPinia()
  setActivePinia(pinia)
  const render = async () => {
    const app = createSSRApp(RecordingControl)
    app.use(pinia)
    app.use(createRouter({ history: createMemoryHistory(), routes: [{ path: '/', component: { render: () => null } }] }))
    app.use(createI18n({ legacy: false, locale: 'zh-CN', messages: { 'zh-CN': await loadLocale('zh-CN') } }))
    const html = await renderToString(app)
    return { html, trigger: html.match(/<button[^>]*recording-control__trigger[^>]*>/)?.[0] ?? '' }
  }
  try {
    const store = useRecordingStore()
    await store.refresh()
    assert.deepEqual(store.warning, { kind: 'no_frames', sinceTs: 100 })
    const unavailable = await render()
    assert.ok(unavailable.html.includes('服务不可用'))
    assert.ok(!unavailable.html.includes('捕获异常'))
    assert.ok(!unavailable.trigger.includes('has-warning'))
    assert.ok(!unavailable.trigger.includes('aria-expanded'))

    // Once capture is available again the stall warning shows as before.
    permission = 'granted'
    await store.refresh()
    const available = await render()
    assert.ok(available.html.includes('捕获异常'))
    assert.ok(available.trigger.includes('has-warning'))
  } finally { globalThis.window = previous }
})
