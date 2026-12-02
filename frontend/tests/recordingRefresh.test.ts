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
    app.use(createI18n({ legacy: false, locale: 'zh-CN', messages: { 'zh-CN': await loadLocale('zh-CN') } }))
    const html = await renderToString(app)
    assert.ok(html.includes('服务不可用'))
    assert.ok(!html.includes('状态未知'))
    const trigger = html.match(/<button[^>]*recording-control__trigger[^>]*>/)?.[0]
    assert.ok(trigger)
    assert.ok(!trigger.includes('disabled'))
  } finally { globalThis.window = previous }
})
