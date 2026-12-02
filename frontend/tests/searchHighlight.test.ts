import assert from 'node:assert/strict'
import test from 'node:test'

import {
  foldAscii,
  groupSearchHitsByDay,
  highlightSearchText,
  splitSearchTerms,
} from '../src/lib/searchHighlight'

test('foldAscii folds only ASCII letters and leaves non-ASCII characters untouched', () => {
  assert.equal(foldAscii('Hello WORLD 123'), 'hello world 123')
  assert.equal(foldAscii('ÄÖÜ ÉÈÊ Ñ Ç 中文 🚀'), 'ÄÖÜ ÉÈÊ Ñ Ç 中文 🚀')
})

test('splitSearchTerms trims, splits on whitespace, and deduplicates by ASCII fold', () => {
  assert.deepEqual(splitSearchTerms('   \t\n  '), [])
  assert.deepEqual(splitSearchTerms('  API   docs\tAPI  '), ['API', 'docs'])
  assert.deepEqual(splitSearchTerms('Ä ä'), ['Ä', 'ä'])
})

test('highlightSearchText returns empty array for empty text and plain segment for empty query', () => {
  assert.deepEqual(highlightSearchText('', 'api'), [])
  assert.deepEqual(highlightSearchText('Design review', ''), [{ text: 'Design review', match: false }])
  assert.deepEqual(highlightSearchText('Design review', '   '), [{ text: 'Design review', match: false }])
})

test('highlightSearchText matches ASCII case-insensitively while preserving non-ASCII case sensitivity', () => {
  assert.deepEqual(highlightSearchText('Review API and api docs', 'Api'), [
    { text: 'Review ', match: false },
    { text: 'API', match: true },
    { text: ' and ', match: false },
    { text: 'api', match: true },
    { text: ' docs', match: false },
  ])

  // Matches SQLite LIKE semantics: non-ASCII diacritics do not fold.
  assert.deepEqual(highlightSearchText('Änderung und änderung', 'Änderung'), [
    { text: 'Änderung', match: true },
    { text: ' und änderung', match: false },
  ])
  assert.deepEqual(highlightSearchText('Café vs CAFÉ', 'café'), [
    { text: 'Café', match: true },
    { text: ' vs CAFÉ', match: false },
  ])
})

test('highlightSearchText highlights multiple terms and merges overlapping or adjacent spans', () => {
  assert.deepEqual(highlightSearchText('Write Go tests and Vue docs', 'vue go'), [
    { text: 'Write ', match: false },
    { text: 'Go', match: true },
    { text: ' tests and ', match: false },
    { text: 'Vue', match: true },
    { text: ' docs', match: false },
  ])

  assert.deepEqual(highlightSearchText('foobar baz', 'foo oob'), [
    { text: 'foob', match: true },
    { text: 'ar baz', match: false },
  ])

  assert.deepEqual(highlightSearchText('foobar', 'foo bar'), [
    { text: 'foobar', match: true },
  ])
})

test('highlightSearchText escapes regex and SQL LIKE special characters as literals', () => {
  const specialText = 'Cost $100 (100%) [a-z]+ a.b c++ foo_bar a\\b ^start$'
  for (const term of ['$100', '(100%)', '[a-z]+', 'a.b', 'c++', 'foo_bar', 'a\\b', '^start$']) {
    const segments = highlightSearchText(specialText, term)
    assert.equal(segments.map((part) => part.text).join(''), specialText)
    assert.deepEqual(
      segments.filter((part) => part.match).map((part) => part.text),
      [term],
    )
  }
})

test('highlightSearchText handles Chinese and emoji without breaking multi-byte characters', () => {
  const cjk = '上午完成接口设计与需求评审会议'
  assert.deepEqual(highlightSearchText(cjk, '评审 接口'), [
    { text: '上午完成', match: false },
    { text: '接口', match: true },
    { text: '设计与需求', match: false },
    { text: '评审', match: true },
    { text: '会议', match: false },
  ])

  const emoji = '🚀 发布日志 🎉 Release notes'
  const byEmoji = highlightSearchText(emoji, '🚀 release')
  assert.equal(byEmoji.map((part) => part.text).join(''), emoji)
  assert.deepEqual(byEmoji, [
    { text: '🚀', match: true },
    { text: ' 发布日志 🎉 ', match: false },
    { text: 'Release', match: true },
    { text: ' notes', match: false },
  ])

  // A lone surrogate query must never slice a surrogate pair in half.
  const loneHigh = emoji.slice(0, 1)
  const intact = highlightSearchText(emoji, loneHigh)
  assert.deepEqual(intact, [{ text: emoji, match: false }])
})

test('groupSearchHitsByDay preserves input order within and across logical days', () => {
  const groups = groupSearchHitsByDay([
    { cardId: 3, day: '2026-09-11' },
    { cardId: 2, day: '2026-09-11' },
    { cardId: 1, day: '2026-09-10' },
  ])
  assert.deepEqual(groups, [
    { day: '2026-09-11', hits: [{ cardId: 3, day: '2026-09-11' }, { cardId: 2, day: '2026-09-11' }] },
    { day: '2026-09-10', hits: [{ cardId: 1, day: '2026-09-10' }] },
  ])
})
