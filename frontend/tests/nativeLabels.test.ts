import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { createI18n } from 'vue-i18n'
import { SUPPORTED_LOCALES } from '../src/i18n/locales'
import { loadLocale } from '../src/locales'

test('native pause copy keeps a single time placeholder through vue-i18n in every locale', async () => {
  for (const locale of SUPPORTED_LOCALES) {
    const messages = await loadLocale(locale)
    const i18n = createI18n({ legacy: false, locale, messages: { [locale]: messages } })
    const template = i18n.global.t('recording.menuBar.pausedUntil', { time: '{time}' })
    assert.equal(template.split('{time}').length, 2, locale)
    const displayed = template.replace('{time}', '14:30')
    assert.ok(displayed.includes('14:30'), locale)
    assert.ok(!displayed.includes('{time}'), locale)
  }
})

test('native panel templates preserve date, count and duration placeholders in all locales', async () => {
  for (const locale of SUPPORTED_LOCALES) {
    const messages = await loadLocale(locale)
    const i18n = createI18n({ legacy: false, locale, messages: { [locale]: messages } })
    const t = i18n.global.t
    assert.equal(t('recording.menuBar.panelToday', { date: '{date}' }), messages.recording.menuBar.panelToday, locale)
    assert.equal(t('recording.menuBar.panelMorePlans', { count: '{count}' }), messages.recording.menuBar.panelMorePlans, locale)
    assert.equal(t('common.duration.minutes', { count: '{count}' }), messages.common.duration.minutes, locale)
    assert.equal(t('common.duration.hours', { count: '{count}' }), messages.common.duration.hours, locale)
    assert.equal(t('common.duration.hoursMinutes', { hours: '{hours}', minutes: '{minutes}' }), messages.common.duration.hoursMinutes, locale)
  }
})

test('the update window copy is complete in every locale', async () => {
  // The native driver refuses a bundle with an empty entry
  // (internal/platform/darwin/sparkle/updater_user_driver.m).
  const expected = Object.keys((await loadLocale('zh-CN')).native.updater.window)
  const driver = readFileSync('../internal/platform/darwin/sparkle/updater_user_driver.m', 'utf8')
  const keys = /labelKeys \{([\s\S]*?)\];/.exec(driver)?.[1].match(/(?<=@")\w+(?=")/g) ?? []
  assert.deepEqual([...keys].sort(), [...expected].sort())
  for (const locale of SUPPORTED_LOCALES) {
    for (const [key, value] of Object.entries((await loadLocale(locale)).native.updater.window)) {
      assert.ok(value.trim() !== '', `${locale} ${key}`)
    }
  }
})
