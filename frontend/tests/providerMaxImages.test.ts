import assert from 'node:assert/strict'
import test from 'node:test'

import { MAX_PROVIDER_IMAGES, maxImagesError } from '../src/stores/providers'

// The per-request image cap mirrors Go's ai.MaxImages. Zero uses the default.
test('provider image cap accepts 0 through the Go maximum and nothing else', () => {
  assert.equal(MAX_PROVIDER_IMAGES, 15)
  for (const value of [0, 1, 5, 15]) assert.equal(maxImagesError(value), null, `value ${value}`)
  for (const value of [16, 20, -1, 2.5, Number.NaN]) assert.equal(maxImagesError(value), 'range', `value ${value}`)
})
