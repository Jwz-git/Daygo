import assert from 'node:assert/strict'
import test from 'node:test'

import { lifecycleOf } from '../src/stores/recording'

test('recording lifecycle accepts only contract states', () => {
  assert.equal(lifecycleOf('idle'), 'idle')
  assert.equal(lifecycleOf('starting'), 'starting')
  assert.equal(lifecycleOf('capturing'), 'capturing')
  assert.equal(lifecycleOf('paused'), 'paused')
  assert.equal(lifecycleOf('succeeded'), null)
  assert.equal(lifecycleOf(undefined), null)
})

test('recording state labels include unavailable in all languages', async () => {
  const { SUPPORTED_LOCALES } = await import('../src/i18n/locales')
  const { loadLocale } = await import('../src/locales')
  for (const locale of SUPPORTED_LOCALES) {
    const messages = (await loadLocale(locale)).recording
    for (const state of ['loading', 'unknown', 'unavailable', 'idle', 'starting', 'capturing', 'paused'] as const) {
      assert.ok(messages.state[state].length > 0, `${locale}: ${state}`)
    }
  }
})
