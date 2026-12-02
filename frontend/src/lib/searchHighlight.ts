export interface HighlightSegment {
  text: string
  match: boolean
}

export interface SearchHitDayGroup<T extends { day: string }> {
  day: string
  hits: T[]
}

const ASCII_UPPER_A = 0x41
const ASCII_UPPER_Z = 0x5a
const ASCII_CASE_DELTA = 0x20
const HIGH_SURROGATE_START = 0xd800
const HIGH_SURROGATE_END = 0xdbff
const LOW_SURROGATE_START = 0xdc00
const LOW_SURROGATE_END = 0xdfff

function isHighSurrogate(code: number): boolean {
  return code >= HIGH_SURROGATE_START && code <= HIGH_SURROGATE_END
}

function isLowSurrogate(code: number): boolean {
  return code >= LOW_SURROGATE_START && code <= LOW_SURROGATE_END
}

/**
 * Fold only ASCII A-Z to a-z so highlighting matches SQLite LIKE semantics
 * (non-ASCII diacritics and case remain distinct, and UTF-16 length never shifts).
 */
export function foldAscii(value: string): string {
  let out = ''
  for (let i = 0; i < value.length; i += 1) {
    const code = value.charCodeAt(i)
    if (code >= ASCII_UPPER_A && code <= ASCII_UPPER_Z) {
      out += String.fromCharCode(code + ASCII_CASE_DELTA)
    } else {
      out += value[i]
    }
  }
  return out
}

export function splitSearchTerms(query: string): string[] {
  const raw = query.trim()
  if (raw === '') return []
  const seen = new Set<string>()
  const terms: string[] = []
  for (const part of raw.split(/\s+/)) {
    if (part === '') continue
    const folded = foldAscii(part)
    if (seen.has(folded)) continue
    seen.add(folded)
    terms.push(part)
  }
  return terms
}

function splitsSurrogatePair(text: string, start: number, end: number): boolean {
  if (start > 0 && isLowSurrogate(text.charCodeAt(start)) && isHighSurrogate(text.charCodeAt(start - 1))) {
    return true
  }
  if (end < text.length && isHighSurrogate(text.charCodeAt(end - 1)) && isLowSurrogate(text.charCodeAt(end))) {
    return true
  }
  return false
}

/**
 * Split `text` into plain / highlighted segments for safe template rendering
 * without `v-html`. Matches all whitespace-separated query terms literally with
 * ASCII-only case folding and preserves multi-byte UTF-16 surrogate pairs.
 */
export function highlightSearchText(text: string, query: string): HighlightSegment[] {
  if (text === '') return []
  const terms = splitSearchTerms(query)
  if (terms.length === 0) return [{ text, match: false }]

  const haystack = foldAscii(text)
  const ranges: Array<[number, number]> = []

  for (const term of terms) {
    const needle = foldAscii(term)
    if (needle.length === 0) continue
    let from = 0
    while (from <= haystack.length - needle.length) {
      const index = haystack.indexOf(needle, from)
      if (index === -1) break
      const end = index + needle.length
      if (!splitsSurrogatePair(text, index, end)) {
        ranges.push([index, end])
      }
      from = index + 1
    }
  }

  if (ranges.length === 0) return [{ text, match: false }]

  ranges.sort((a, b) => a[0] - b[0] || b[1] - a[1])

  const merged: Array<[number, number]> = []
  for (const range of ranges) {
    const last = merged[merged.length - 1]
    if (last !== undefined && range[0] <= last[1]) {
      if (range[1] > last[1]) last[1] = range[1]
    } else {
      merged.push([range[0], range[1]])
    }
  }

  const segments: HighlightSegment[] = []
  let cursor = 0
  for (const [start, end] of merged) {
    if (start > cursor) {
      segments.push({ text: text.slice(cursor, start), match: false })
    }
    segments.push({ text: text.slice(start, end), match: true })
    cursor = end
  }
  if (cursor < text.length) {
    segments.push({ text: text.slice(cursor), match: false })
  }
  return segments
}

/** Group already-ordered search hits by their backend-owned logical day. */
export function groupSearchHitsByDay<T extends { day: string }>(
  hits: readonly T[],
): SearchHitDayGroup<T>[] {
  const groups: SearchHitDayGroup<T>[] = []
  for (const hit of hits) {
    const current = groups[groups.length - 1]
    if (current !== undefined && current.day === hit.day) {
      current.hits.push(hit)
    } else {
      groups.push({ day: hit.day, hits: [hit] })
    }
  }
  return groups
}
