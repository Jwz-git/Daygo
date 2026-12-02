import assert from 'node:assert/strict'
import test from 'node:test'

import {
  hasActiveDomOverlay,
  isEditableElement,
  isMacDesktopPlatform,
  resolvePageShortcut,
  shouldHandleShortcut,
  type ShortcutEventLike,
} from '../src/lib/shortcuts'

function keyEvent(overrides: Partial<ShortcutEventLike> & { key: string }): ShortcutEventLike {
  return {
    keyCode: 0,
    defaultPrevented: false,
    isComposing: false,
    repeat: false,
    altKey: false,
    ctrlKey: false,
    metaKey: false,
    shiftKey: false,
    target: { tagName: 'DIV', isContentEditable: false },
    ...overrides,
  }
}

test('shouldHandleShortcut rejects prevented events and IME composition', () => {
  assert.equal(shouldHandleShortcut(keyEvent({ key: 'ArrowLeft' })), true)
  assert.equal(shouldHandleShortcut(keyEvent({ key: 'ArrowLeft', defaultPrevented: true })), false)
  assert.equal(shouldHandleShortcut(keyEvent({ key: 'ArrowLeft', isComposing: true })), false)
  assert.equal(shouldHandleShortcut(keyEvent({ key: 'Process', keyCode: 229 })), false)
  assert.equal(shouldHandleShortcut(keyEvent({ key: 't', keyCode: 229 })), false)
})

test('shouldHandleShortcut rejects editable targets and active elements', () => {
  const editableTargets = [
    { tagName: 'INPUT' },
    { tagName: 'textarea' },
    { tagName: 'SELECT' },
    { tagName: 'DIV', isContentEditable: true },
    { tagName: 'DIV', getAttribute: (name: string) => (name === 'contenteditable' ? '' : null) },
    { tagName: 'DIV', getAttribute: (name: string) => (name === 'contenteditable' ? 'true' : null) },
    { tagName: 'DIV', getAttribute: (name: string) => (name === 'contenteditable' ? 'plaintext-only' : null) },
    { tagName: 'SPAN', closest: () => ({ tagName: 'DIV' }) },
  ]
  for (const target of editableTargets) {
    assert.equal(isEditableElement(target), true)
    assert.equal(shouldHandleShortcut(keyEvent({ key: 'ArrowLeft', target })), false)
    assert.equal(shouldHandleShortcut(keyEvent({ key: 'ArrowLeft' }), { activeElement: target }), false)
  }

  const nonEditableTargets = [
    null,
    undefined,
    { tagName: 'BUTTON', isContentEditable: false },
    { tagName: 'DIV', getAttribute: (name: string) => (name === 'contenteditable' ? 'false' : null) },
    { tagName: 'SPAN', isContentEditable: false, closest: () => ({ tagName: 'DIV' }) },
  ]
  for (const target of nonEditableTargets) {
    assert.equal(isEditableElement(target), false)
    assert.equal(shouldHandleShortcut(keyEvent({ key: 'ArrowLeft', target })), true)
  }
})

test('shouldHandleShortcut rejects open overlays and detects DOM overlays', () => {
  assert.equal(shouldHandleShortcut(keyEvent({ key: 'ArrowLeft' }), { hasOpenOverlay: true }), false)
  assert.equal(hasActiveDomOverlay({ querySelector: () => null }), false)
  assert.equal(hasActiveDomOverlay({ querySelector: (sel) => (sel.includes('[role="dialog"]') ? {} : null) }), true)
  assert.equal(hasActiveDomOverlay(null), false)
})

test('shouldHandleShortcut enforces declared modifiers and repeat policy', () => {
  assert.equal(shouldHandleShortcut(keyEvent({ key: 'ArrowLeft', metaKey: true })), false)
  assert.equal(shouldHandleShortcut(keyEvent({ key: 'ArrowLeft', ctrlKey: true })), false)
  assert.equal(shouldHandleShortcut(keyEvent({ key: 'ArrowLeft', altKey: true })), false)
  assert.equal(shouldHandleShortcut(keyEvent({ key: 'ArrowLeft', shiftKey: true })), false)

  assert.equal(
    shouldHandleShortcut(keyEvent({ key: 'f', metaKey: true }), { modifiers: { meta: true } }),
    true,
  )
  assert.equal(
    shouldHandleShortcut(keyEvent({ key: 'f', metaKey: true, shiftKey: true }), { modifiers: { meta: true } }),
    false,
  )

  assert.equal(shouldHandleShortcut(keyEvent({ key: 't', repeat: true }), { allowRepeat: false }), false)
  assert.equal(shouldHandleShortcut(keyEvent({ key: 'ArrowLeft', repeat: true })), true)
})

test('timeline page maps arrows, T, Escape and respects disabled states and guards', () => {
  const base = {
    canBackward: true,
    canForward: true,
    canCurrent: true,
    hasSelection: true,
    hasOpenOverlay: false,
  }

  assert.equal(resolvePageShortcut('timeline', keyEvent({ key: 'ArrowLeft' }), base), 'previous')
  assert.equal(resolvePageShortcut('timeline', keyEvent({ key: 'ArrowRight' }), base), 'next')
  assert.equal(resolvePageShortcut('timeline', keyEvent({ key: 't' }), base), 'current')
  assert.equal(resolvePageShortcut('timeline', keyEvent({ key: 'T' }), base), 'current')
  assert.equal(resolvePageShortcut('timeline', keyEvent({ key: 'Escape' }), base), 'clearSelection')

  // Disabled period actions and missing selection do nothing.
  assert.equal(resolvePageShortcut('timeline', keyEvent({ key: 'ArrowLeft' }), { ...base, canBackward: false }), null)
  assert.equal(resolvePageShortcut('timeline', keyEvent({ key: 'ArrowRight' }), { ...base, canForward: false }), null)
  assert.equal(resolvePageShortcut('timeline', keyEvent({ key: 't' }), { ...base, canCurrent: false }), null)
  assert.equal(resolvePageShortcut('timeline', keyEvent({ key: 'Escape' }), { ...base, hasSelection: false }), null)

  // Repeat on T, modifiers, editable focus, and open overlays are ignored.
  assert.equal(resolvePageShortcut('timeline', keyEvent({ key: 't', repeat: true }), base), null)
  assert.equal(resolvePageShortcut('timeline', keyEvent({ key: 'ArrowLeft', metaKey: true }), base), null)
  assert.equal(resolvePageShortcut('timeline', keyEvent({ key: 'Escape' }), { ...base, hasOpenOverlay: true }), null)
  assert.equal(
    resolvePageShortcut('timeline', keyEvent({ key: 'Escape', target: { tagName: 'INPUT' } }), base),
    null,
  )

  // W3 timeline search shortcuts: Cmd+F on macOS, Ctrl+F on Windows/Linux, and '/'.
  assert.equal(resolvePageShortcut('timeline', keyEvent({ key: '/' }), base), 'focusSearch')
  assert.equal(resolvePageShortcut('timeline', keyEvent({ key: '/', shiftKey: true }), base), 'focusSearch')
  assert.equal(resolvePageShortcut('timeline', keyEvent({ key: '/', metaKey: true }), base), null)
  assert.equal(resolvePageShortcut('timeline', keyEvent({ key: '/', repeat: true }), base), null)
  assert.equal(
    resolvePageShortcut('timeline', keyEvent({ key: '/', target: { tagName: 'INPUT' } }), base),
    null,
  )
  assert.equal(
    resolvePageShortcut('timeline', keyEvent({ key: '/' }), { ...base, hasOpenOverlay: true }),
    null,
  )

  assert.equal(
    resolvePageShortcut('timeline', keyEvent({ key: 'f', metaKey: true }), { ...base, isMac: true }),
    'focusSearch',
  )
  assert.equal(
    resolvePageShortcut('timeline', keyEvent({ key: 'F', metaKey: true }), { ...base, isMac: true }),
    'focusSearch',
  )
  assert.equal(
    resolvePageShortcut('timeline', keyEvent({ key: 'f', ctrlKey: true }), { ...base, isMac: true }),
    null,
  )
  assert.equal(
    resolvePageShortcut('timeline', keyEvent({ key: 'f', ctrlKey: true }), { ...base, isMac: false }),
    'focusSearch',
  )
  assert.equal(
    resolvePageShortcut('timeline', keyEvent({ key: 'f', metaKey: true }), { ...base, isMac: false }),
    null,
  )
  assert.equal(
    resolvePageShortcut('timeline', keyEvent({ key: 'f', metaKey: true, shiftKey: true }), { ...base, isMac: true }),
    null,
  )
  assert.equal(
    resolvePageShortcut('timeline', keyEvent({ key: 'f', metaKey: true }), {
      ...base,
      isMac: true,
      hasOpenOverlay: true,
    }),
    null,
  )
})

test('daily and weekly pages map period shortcuts and ignore Escape', () => {
  for (const page of ['daily', 'weekly'] as const) {
    const base = {
      canBackward: true,
      canForward: false,
      canCurrent: true,
      hasOpenOverlay: false,
    }
    assert.equal(resolvePageShortcut(page, keyEvent({ key: 'ArrowLeft' }), base), 'previous')
    assert.equal(resolvePageShortcut(page, keyEvent({ key: 'ArrowRight' }), base), null)
    assert.equal(resolvePageShortcut(page, keyEvent({ key: 'ArrowRight' }), { ...base, canForward: true }), 'next')
    assert.equal(resolvePageShortcut(page, keyEvent({ key: 't' }), base), 'current')
    assert.equal(resolvePageShortcut(page, keyEvent({ key: 't', repeat: true }), base), null)
    assert.equal(resolvePageShortcut(page, keyEvent({ key: 'Escape' }), base), null)
    assert.equal(resolvePageShortcut(page, keyEvent({ key: 'ArrowLeft' }), { ...base, hasOpenOverlay: true }), null)
  }
})

test('isMacDesktopPlatform resolves explicit desktop platforms and browser fallback', () => {
  assert.equal(isMacDesktopPlatform('darwin'), true)
  assert.equal(isMacDesktopPlatform('windows'), false)
  assert.equal(isMacDesktopPlatform('linux'), false)
  assert.equal(isMacDesktopPlatform('browser', 'MacIntel'), true)
  assert.equal(isMacDesktopPlatform('browser', 'Win32'), false)
  assert.equal(isMacDesktopPlatform('unknown', 'Linux x86_64'), false)
})
