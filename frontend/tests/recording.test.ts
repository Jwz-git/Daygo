import assert from 'node:assert/strict'
import test from 'node:test'

import { parseRecordingWarning } from '../src/api/recording'
import { lifecycleOf, stallWarningMinutes } from '../src/stores/recording'

test('recording lifecycle accepts only contract states', () => {
  assert.equal(lifecycleOf('idle'), 'idle')
  assert.equal(lifecycleOf('starting'), 'starting')
  assert.equal(lifecycleOf('capturing'), 'capturing')
  assert.equal(lifecycleOf('paused'), 'paused')
  assert.equal(lifecycleOf('succeeded'), null)
  assert.equal(lifecycleOf(undefined), null)
})

test('parseRecordingWarning accepts no_frames and turns unknown or malformed values into null', () => {
  assert.deepEqual(parseRecordingWarning({ kind: 'no_frames', sinceTs: 1700000000 }), {
    kind: 'no_frames',
    sinceTs: 1700000000,
  })
  assert.equal(parseRecordingWarning(null), null)
  assert.equal(parseRecordingWarning(undefined), null)
  assert.equal(parseRecordingWarning('no_frames'), null)
  assert.equal(parseRecordingWarning({ kind: 'unknown_kind', sinceTs: 1700000000 }), null)
  assert.equal(parseRecordingWarning({ kind: 'no_frames', sinceTs: Number.NaN }), null)
  assert.equal(parseRecordingWarning({ kind: 'no_frames', sinceTs: Number.POSITIVE_INFINITY }), null)
  assert.equal(parseRecordingWarning({ kind: 'no_frames', sinceTs: '1700000000' }), null)
})

test('stallWarningMinutes computes positive elapsed minutes from sinceTs', () => {
  assert.equal(stallWarningMinutes(1000, 1051 * 1000), 1)
  assert.equal(stallWarningMinutes(1000, 1125 * 1000), 2)
  assert.equal(stallWarningMinutes(1000, 1600 * 1000), 10)
  assert.equal(stallWarningMinutes(1000, 900 * 1000), 1)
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
