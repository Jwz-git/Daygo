import assert from 'node:assert/strict'
import test from 'node:test'
import { pageHoldReason, registerWindowView, registerWindowPlayer, restoreWindow, trackWindowAction,
  takeRestoredCardID, takeRestoredPlayer, windowSnapshotOrHold } from '../src/lib/windowResume'

// A hold reason means the page has no restorable snapshot yet.
function windowSnapshot() {
  const result = windowSnapshotOrHold()
  return typeof result === 'string' ? null : result
}

test('only a ready timeline with a matching player supplies a bounded resume snapshot', () => {
  assert.equal(windowSnapshot(), null)
  let id = 7
  const page = registerWindowView(() => ({route: 'timeline', day: '2026-11-23', cardId: id}))
  const state = { progress: 31, rate: 60, expanded: true, playing: true, started: true }
  const player = registerWindowPlayer(() => ({cardId: 7, state}))
  const snapshot = windowSnapshot()
  assert.ok(snapshot)
  assert.deepEqual(snapshot.player, state)
  id = 8
  assert.equal(windowSnapshot(), null)
  restoreWindow(snapshot)
  assert.equal(takeRestoredCardID(), 7)
  assert.equal(takeRestoredCardID(), 0)
  assert.equal(takeRestoredPlayer(8), null)
  assert.deepEqual(takeRestoredPlayer(7), state)
  assert.equal(takeRestoredPlayer(7), null)
  player()
  assert.deepEqual(windowSnapshot(), { route: 'timeline', day: '2026-11-23', cardId: 8, player: null })
  const done = trackWindowAction()
  assert.equal(windowSnapshot(), null)
  done()
  assert.ok(windowSnapshot())
  page()
  assert.equal(windowSnapshot(), null)
})

test('a hidden window retries the same request when busy state clears and cancels it on reopen', async () => {
  const { nextTick, ref } = await import('vue')
  const { onWindowRelease } = await import('../src/api/windowResume')
  let receive: ((token: number) => void) | undefined
  let notifyDOM: (() => void) | undefined
  const confirmations: number[] = []
  const holds: string[] = []
  const visible = ref(false)
  let editorOpen = true
  const originals = Object.getOwnPropertyDescriptors(globalThis)
  const page = registerWindowView(() => ({ route: 'daily', day: '', cardId: 0 }))
  let unsubscribe = () => {}
  let disconnects = 0
  try {
    Object.assign(globalThis, {
      window: { _wails: { environment: { OS: 'darwin' } },
        runtime: { EventsOnMultiple: (_name: string, cb: (token: number) => void) => { receive = cb; return () => {} } },
        go: { app: { Backend: {
          ConfirmWindowRelease: (token: number) => { confirmations.push(token) },
          ReportWindowReleaseHold: (token: number, reason: string, sequence: number) => { holds.push(`${token}:${sequence}:${reason}`) },
        } } },
      },
      document: { body: {} },
      MutationObserver: class {
        constructor(callback: () => void) { notifyDOM = callback }
        observe() {}
        disconnect() { disconnects++ }
      },
    })
    unsubscribe = onWindowRelease(() => visible.value, () => editorOpen ? 'editing' : null)
    receive!(1)
    await nextTick()
    assert.deepEqual(confirmations, [])
    const finishSave = trackWindowAction()
    editorOpen = false
    notifyDOM?.()
    await nextTick()
    assert.deepEqual(confirmations, [])
    const finishSecondSave = trackWindowAction()
    finishSave()
    await nextTick()
    assert.deepEqual(confirmations, [])
    finishSecondSave()
    await nextTick()
    assert.deepEqual(confirmations, [1])
    // One status word per change while the request stays pending.
    assert.deepEqual(holds, ['1:1:editing', '1:2:action'])

    editorOpen = true
    receive!(2)
    await nextTick()
    assert.equal(holds.at(-1), '2:1:editing')
    visible.value = true
    await nextTick()
    visible.value = false
    editorOpen = false
    notifyDOM?.()
    await nextTick()
    assert.deepEqual(confirmations, [1])
    receive!(3)
    await nextTick()
    assert.deepEqual(confirmations, [1, 3])
    assert.equal(disconnects, 3)
  } finally {
    unsubscribe()
    page()
    for (const key of ['window', 'document', 'MutationObserver'] as const) {
      if (originals[key]) Object.defineProperty(globalThis, key, originals[key])
      else Reflect.deleteProperty(globalThis, key)
    }
  }
})

test('native plan navigation handles startup handoff and later events', async () => {
  const { connectStatusPanelPlanNavigation } = await import('../src/api/windowResume')
  const original = Object.getOwnPropertyDescriptor(globalThis, 'window')
  const destinations: string[] = []
  let pending = '2026-12-01'
  let notify: (() => void) | undefined
  let navigated: (() => void) | undefined
  try {
    Object.assign(globalThis, {
      window: {
        _wails: { environment: { OS: 'darwin' } },
        runtime: { EventsOnMultiple: (name: string, callback: () => void) => {
          assert.equal(name, 'ui:show-status-panel-plans')
          notify = callback
          return () => {}
        } },
        go: { app: { Backend: { TakeStatusPanelPlanDay: () => {
          const day = pending
          pending = ''
          return day
        } } } },
      },
    })
    await connectStatusPanelPlanNavigation(async (day) => {
      destinations.push(day)
      navigated?.()
    })
    assert.deepEqual(destinations, ['2026-12-01'])
    pending = '2026-12-02'
    const live = new Promise<void>((resolve) => { navigated = resolve })
    assert.ok(notify)
    notify()
    await live
    assert.deepEqual(destinations, ['2026-12-01', '2026-12-02'])
  } finally {
    if (original) Object.defineProperty(globalThis, 'window', original)
    else Reflect.deleteProperty(globalThis, 'window')
  }
})

test('macOS and Windows settings restore only the section and refuse incomplete navigation', async () => {
  const { SETTINGS_SECTIONS } = await import('../src/api/dto')
  const { settingsSnapshot, resumeLocation } = await import('../src/lib/windowResume')
  for (const section of SETTINGS_SECTIONS) {
    const route = { name: 'settings', hash: '', query: { section } }
    const unregister = registerWindowView(() => settingsSnapshot('darwin', route, section))
    try {
      const snapshot = windowSnapshot()
      assert.deepEqual(snapshot, { route: 'settings', settingsSection: section, day: '', cardId: 0, player: null })
      assert.deepEqual(resumeLocation(snapshot), { name: 'settings', query: { section } })
      assert.deepEqual(settingsSnapshot('windows', route, section), settingsSnapshot('darwin', route, section))
      assert.equal(settingsSnapshot('linux', route, section), null)
      assert.equal(settingsSnapshot('windows', { ...route, hash: '#editing' }, section), null)
      assert.equal(settingsSnapshot('darwin', { ...route, hash: '#editing' }, section), null)
      assert.equal(settingsSnapshot('darwin', { ...route, query: { section, extra: 'x' } }, section), null)
    } finally { unregister() }
  }
  const root = { name: 'settings', hash: '', query: {} }
  assert.equal(settingsSnapshot('darwin', root, 'general')?.settingsSection, 'general')
  assert.equal(settingsSnapshot('darwin', root, 'providers'), null)
  assert.equal(settingsSnapshot('darwin', { ...root, name: 'chat' }, 'general'), null)
  assert.equal(settingsSnapshot('darwin', { ...root, query: { section: 'unknown' } }, 'general'), null)
  assert.deepEqual(resumeLocation({ route: 'daily', day: '2026-12-01', cardId: 0, player: null }),
    { name: 'daily', query: { day: '2026-12-01' } })
  assert.deepEqual(resumeLocation({ route: 'weekly', day: '2026-12-01', cardId: 0, player: null }),
    { name: 'weekly', query: {} })
})

test('only marked settings inputs matching their committed values can be discarded', async () => {
  const { savedSettingsInput } = await import('../src/lib/windowResume')
  const field = { type: 'text', value: '', checked: false, dataset: { resumeValue: '' }, validity: { valid: true } }
  assert.equal(savedSettingsInput(field), true)
  assert.equal(savedSettingsInput({ ...field, dataset: {} }), false)
  assert.equal(savedSettingsInput({ ...field, type: 'password' }), false)
  assert.equal(savedSettingsInput({ ...field, value: ' ' }), false)
  assert.equal(savedSettingsInput({ ...field, type: 'search', value: 'filter' }), false)
  for (const [type, value] of [['number', '5'], ['time', '18:00']]) {
    const saved = { ...field, type, value, dataset: { resumeValue: value } }
    assert.equal(savedSettingsInput(saved), true)
    assert.equal(savedSettingsInput({ ...saved, value: '' }), false)
    assert.equal(savedSettingsInput({ ...saved, value: '2' }), false)
    assert.equal(savedSettingsInput({ ...saved, validity: { valid: false } }), false)
  }
  const toggle = { ...field, type: 'checkbox', dataset: { resumeValue: 'false' } }
  assert.equal(savedSettingsInput(toggle), true)
  assert.equal(savedSettingsInput({ ...toggle, checked: true }), false)
})

test('direct settings writes block release until completion even after navigating', async () => {
  const { createPinia, setActivePinia } = await import('pinia')
  const { useSettingsSection } = await import('../src/views/Settings/useSettingsSection')
  setActivePinia(createPinia())
  const section = useSettingsSection()
  const write = section.persist({ launchAtLogin: true })
  const unregister = registerWindowView(() => ({ route: 'daily', day: '', cardId: 0 }))
  try {
    assert.equal(windowSnapshot(), null)
    await write
    assert.equal(section.writeFailed.value, true)
    assert.ok(windowSnapshot())
  } finally { unregister() }
})

test('hold reasons name why a snapshot is missing', () => {
  assert.equal(windowSnapshotOrHold(), 'route')
  let ready = false
  const page = registerWindowView(() => ready ? { route: 'timeline', day: '', cardId: 3 } : null)
  assert.equal(windowSnapshotOrHold(), 'view')
  ready = true
  const player = registerWindowPlayer(() => ({ cardId: 4, state: { progress: 0, rate: 20, expanded: false, playing: false, started: false } }))
  assert.equal(windowSnapshotOrHold(), 'view')
  player()
  const done = trackWindowAction()
  assert.equal(windowSnapshotOrHold(), 'action')
  done()
  assert.deepEqual(windowSnapshotOrHold(), { route: 'timeline', day: '', cardId: 3, player: null })
  page()
})

test('page hold reasons partition the original release guards exactly', () => {
  // The guard set before this classifier: any match kept the window.
  const general = ['textarea:not([data-journal-field]), select, [contenteditable="true"]', '[data-retain-window]',
    '[role="alert"]', '[aria-busy="true"]', '[role="dialog"]:not(.lightbox__panel)']
  const expected: Record<string, string> = {
    [general[0]]: 'editing', [general[1]]: 'retained', [general[2]]: 'alert', [general[3]]: 'busy', [general[4]]: 'dialog',
  }
  const present = (selectors: string[]) => (selector: string) => selectors.includes(selector)
  for (const route of ['timeline', 'settings']) {
    assert.equal(pageHoldReason(route, false, present([]), () => true), 'startup')
    assert.equal(pageHoldReason(route, true, present([]), () => true), null)
    for (const selector of general) {
      assert.equal(pageHoldReason(route, true, present([selector]), () => true), expected[selector], `${route} ${selector}`)
    }
  }
  assert.equal(pageHoldReason('timeline', true, present(['input']), () => true), 'editing')
  assert.equal(pageHoldReason('timeline', true, present([]), () => false), null)
  assert.equal(pageHoldReason('settings', true, present(['input']), () => true), null)
  assert.equal(pageHoldReason('settings', true, present([]), () => false), 'editing')
  assert.equal(pageHoldReason('settings', true, present(['form, details[open], [role="listbox"]']), () => true), 'editing')
  assert.equal(pageHoldReason('settings', true, present(['[role="alertdialog"]']), () => true), 'dialog')
  assert.equal(pageHoldReason('timeline', true, present(['[role="alertdialog"]']), () => true), null)
})
