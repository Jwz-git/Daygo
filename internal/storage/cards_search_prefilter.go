package storage

import (
	"database/sql/driver"
	"strings"

	"modernc.org/sqlite"
)

// The callback only compares its arguments while SQLite owns the row. Borrowing
// the argument strings avoids copying all searchable columns on sparse scans.
var cardSearchPrefilterRegistrationErr = sqlite.RegisterFunction("daygo_card_search_candidate", &sqlite.FunctionImpl{
	NArgs:         7,
	Deterministic: true,
	VolatileArgs:  true,
	Scalar:        cardSearchCandidate,
})

// A true result is only permission to run LIKE. Raw JSON with escapes must
// pass through because SQLite's JSON parser may expose different bytes.
func cardSearchCandidate(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
	fragments, ok := args[0].(string)
	if !ok || len(fragments) < 3 {
		return true, nil
	}
	width := int(fragments[0])
	fragments = fragments[1:]
	if width < 2 || width > 8 || len(fragments)%width != 0 {
		return true, nil
	}
	for index, value := range args[1:] {
		text, _ := value.(string)
		if index == 5 && strings.Contains(text, `\`) {
			return true, nil
		}
		for offset := 0; offset < len(fragments); offset += width {
			if strings.Contains(text, fragments[offset:offset+width]) {
				return true, nil
			}
		}
	}
	return false, nil
}

// Select a required pair from one term and prepare all ASCII case variants.
// Prefer a pair beginning with a punctuation character or a non-ASCII rune
// when available, so the row check has fewer variants to scan.
func cardSearchPrefilterFragment(terms []string) string {
	var longest string
	for _, term := range terms {
		if len(term) > len(longest) {
			longest = term
		}
	}
	chars := []rune(foldCardSearchASCII(longest))
	if len(chars) < 2 {
		return ""
	}
	start := len(chars) - 2
	for start > 0 && cardSearchASCIILower(chars[start]) {
		start--
	}
	pair := chars[start : start+2]
	variants := []string{string(pair)}
	for i, char := range pair {
		if cardSearchASCIILower(char) {
			for _, variant := range variants {
				upper := []rune(variant)
				upper[i] = char - ('a' - 'A')
				variants = append(variants, string(upper))
			}
		}
	}
	// Every variant has the same byte width. Prefixing it lets the hot
	// callback walk the packed variants without allocating a slice per row.
	return string(byte(len(variants[0]))) + strings.Join(variants, "")
}

func cardSearchASCIILower(char rune) bool {
	return char >= 'a' && char <= 'z'
}
