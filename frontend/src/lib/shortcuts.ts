import type { DesktopPlatform } from '@/lib/desktopPlatform'

export interface ShortcutTargetLike {
  tagName?: string
  isContentEditable?: boolean
  getAttribute?: (name: string) => string | null
  closest?: (selector: string) => unknown
}

export interface ShortcutEventLike {
  key: string
  keyCode?: number
  defaultPrevented?: boolean
  isComposing?: boolean
  repeat?: boolean
  altKey?: boolean
  ctrlKey?: boolean
  metaKey?: boolean
  shiftKey?: boolean
  target?: unknown
}

export interface ShortcutModifiers {
  alt?: boolean
  ctrl?: boolean
  meta?: boolean
  shift?: boolean
}

export interface ShortcutGuardOptions {
  hasOpenOverlay?: boolean
  activeElement?: unknown
  modifiers?: ShortcutModifiers
  allowRepeat?: boolean
  /** Allow Shift when a layout requires Shift to produce a punctuation key. */
  ignoreShift?: boolean
}

export type ShortcutPage = 'timeline' | 'daily' | 'weekly'
export type PeriodShortcutAction = 'previous' | 'next' | 'current'
export type TimelineShortcutAction = PeriodShortcutAction | 'clearSelection' | 'focusSearch'

export interface PeriodShortcutContext {
  canBackward: boolean
  canForward: boolean
  canCurrent?: boolean
  hasOpenOverlay?: boolean
  activeElement?: unknown
}

export interface TimelineShortcutContext extends PeriodShortcutContext {
  hasSelection: boolean
  isMac?: boolean
}

const EDITABLE_SELECTOR =
  'input, textarea, select, [contenteditable=""], [contenteditable="true"], [contenteditable="plaintext-only"]'

export const ACTIVE_OVERLAY_SELECTOR =
  '[role="dialog"], [role="alertdialog"], [role="menu"], [role="listbox"], .modal-backdrop, .pp.is-menu'

export function isEditableElement(target: unknown): boolean {
  if (typeof target !== 'object' || target === null) return false
  const el = target as ShortcutTargetLike
  const tag = typeof el.tagName === 'string' ? el.tagName.toUpperCase() : ''
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return true
  if (el.isContentEditable === true) return true
  if (typeof el.getAttribute === 'function') {
    const attr = el.getAttribute('contenteditable')
    if (attr !== null) {
      const normalized = attr.trim().toLowerCase()
      if (normalized === '' || normalized === 'true' || normalized === 'plaintext-only') return true
      if (normalized === 'false') return false
    }
  }
  if (el.isContentEditable === false) return false
  if (typeof el.closest === 'function') {
    return el.closest(EDITABLE_SELECTOR) !== null
  }
  return false
}

export function hasActiveDomOverlay(
  root?: { querySelector?: (selector: string) => unknown } | null,
): boolean {
  if (root === null || root === undefined || typeof root.querySelector !== 'function') return false
  return root.querySelector(ACTIVE_OVERLAY_SELECTOR) !== null
}

export function isMacDesktopPlatform(
  platform: DesktopPlatform,
  fallbackNavigatorPlatform = '',
): boolean {
  if (platform === 'darwin') return true
  if (platform === 'windows' || platform === 'linux') return false
  return /mac/i.test(fallbackNavigatorPlatform)
}

export function shouldHandleShortcut(
  event: ShortcutEventLike,
  options: ShortcutGuardOptions = {},
): boolean {
  if (event.defaultPrevented === true) return false
  if (event.isComposing === true || event.keyCode === 229) return false
  if (options.hasOpenOverlay === true) return false
  if (isEditableElement(event.target) || isEditableElement(options.activeElement)) return false
  if (options.allowRepeat === false && event.repeat === true) return false

  const expected = options.modifiers ?? {}
  if (Boolean(event.altKey) !== Boolean(expected.alt)) return false
  if (Boolean(event.ctrlKey) !== Boolean(expected.ctrl)) return false
  if (Boolean(event.metaKey) !== Boolean(expected.meta)) return false
  if (!options.ignoreShift && Boolean(event.shiftKey) !== Boolean(expected.shift)) return false

  return true
}

export function resolvePeriodShortcut(
  event: ShortcutEventLike,
  context: PeriodShortcutContext,
): PeriodShortcutAction | null {
  if (event.key === 'ArrowLeft') {
    if (!context.canBackward) return null
    return shouldHandleShortcut(event, {
      hasOpenOverlay: context.hasOpenOverlay,
      activeElement: context.activeElement,
    })
      ? 'previous'
      : null
  }
  if (event.key === 'ArrowRight') {
    if (!context.canForward) return null
    return shouldHandleShortcut(event, {
      hasOpenOverlay: context.hasOpenOverlay,
      activeElement: context.activeElement,
    })
      ? 'next'
      : null
  }
  if (event.key === 't' || event.key === 'T') {
    if (context.canCurrent === false) return null
    return shouldHandleShortcut(event, {
      hasOpenOverlay: context.hasOpenOverlay,
      activeElement: context.activeElement,
      allowRepeat: false,
    })
      ? 'current'
      : null
  }
  return null
}

export function resolvePageShortcut(
  page: 'timeline',
  event: ShortcutEventLike,
  context: TimelineShortcutContext,
): TimelineShortcutAction | null
export function resolvePageShortcut(
  page: 'daily' | 'weekly',
  event: ShortcutEventLike,
  context: PeriodShortcutContext,
): PeriodShortcutAction | null
export function resolvePageShortcut(
  page: ShortcutPage,
  event: ShortcutEventLike,
  context: PeriodShortcutContext | TimelineShortcutContext,
): TimelineShortcutAction | null {
  if (page === 'timeline') {
    const timelineContext = context as TimelineShortcutContext
    if (event.key === 'Escape') {
      if (!timelineContext.hasSelection) return null
      return shouldHandleShortcut(event, {
        hasOpenOverlay: context.hasOpenOverlay,
        activeElement: context.activeElement,
      })
        ? 'clearSelection'
        : null
    }
    if (event.key === '/') {
      return shouldHandleShortcut(event, {
        hasOpenOverlay: context.hasOpenOverlay,
        activeElement: context.activeElement,
        allowRepeat: false,
        ignoreShift: true,
      })
        ? 'focusSearch'
        : null
    }
    if (event.key === 'f' || event.key === 'F') {
      const modifiers = timelineContext.isMac === true ? { meta: true } : { ctrl: true }
      return shouldHandleShortcut(event, {
        hasOpenOverlay: context.hasOpenOverlay,
        activeElement: context.activeElement,
        modifiers,
        allowRepeat: false,
      })
        ? 'focusSearch'
        : null
    }
  }
  return resolvePeriodShortcut(event, context)
}
