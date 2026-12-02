package storage

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Jwz-git/Daygo/internal/timeutil"
)

// ErrInvalidCardSearch identifies invalid filters, query text or page options.
var ErrInvalidCardSearch = errors.New("invalid card search")

type CardSearchRequest struct {
	Query    string
	FromDay  string
	ToDay    string
	Category string
	Limit    int
	Cursor   string
}

type CardSearchResult struct {
	Items      []CardSearchHit
	NextCursor string
}

type CardSearchHit struct {
	CardID     int64
	Day        string
	StartTs    int64
	EndTs      int64
	Category   string
	Title      string
	MatchField string
	Snippet    string
}

const (
	cardSearchDefaultLimit = 20
	cardSearchMaxLimit     = 50
	cardSearchMaxQuery     = 100
	cardSearchMaxTerms     = 8
	cardSearchSnippetLimit = 160
	cardSearchRecentRows   = 256

	cardSearchPrimary   = `CASE json_type(metadata, '$.appSites.primary') WHEN 'text' THEN json_extract(metadata, '$.appSites.primary') END`
	cardSearchSecondary = `CASE json_type(metadata, '$.appSites.secondary') WHEN 'text' THEN json_extract(metadata, '$.appSites.secondary') END`
	cardSearchOrder     = " ORDER BY start_ts DESC, id DESC"
)

var cardSearchLikeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// SearchCards reads one page from the existing card table. Each term matches
// independently across the searchable fields, then the terms are ANDed.
func (r *CardRepo) SearchCards(ctx context.Context, req CardSearchRequest) (CardSearchResult, error) {
	terms, err := req.terms(r.store.Location())
	if err != nil {
		return CardSearchResult{}, err
	}
	limit := req.Limit
	if limit == 0 {
		limit = cardSearchDefaultLimit
	}

	var query strings.Builder
	query.WriteString(`SELECT id, day, start_ts, end_ts, category, title, summary,
		COALESCE(detailed_summary, ''), COALESCE(subcategory, ''),
		COALESCE(CASE WHEN json_valid(metadata) THEN ` + cardSearchPrimary + ` END, ''),
		COALESCE(CASE WHEN json_valid(metadata) THEN ` + cardSearchSecondary + ` END, '')
		FROM timeline_cards WHERE is_deleted = 0 AND category <> 'System'`)
	args := make([]any, 0, 2*len(terms)+7)
	if req.FromDay != "" {
		query.WriteString(" AND day >= ?")
		args = append(args, req.FromDay)
	}
	if req.ToDay != "" {
		query.WriteString(" AND day <= ?")
		args = append(args, req.ToDay)
	}
	if req.Category != "" {
		query.WriteString(" AND category = ?")
		args = append(args, req.Category)
	}
	var seek string
	if req.Cursor != "" {
		start, id, err := decodeCardSearchCursor(req.Cursor)
		if err != nil {
			return CardSearchResult{}, err
		}
		seek = fmt.Sprintf("(start_ts, id) < (?%d, ?%d)", len(args)+1, len(args)+2)
		query.WriteString(" AND " + seek)
		args = append(args, start, id)
	}
	var matches strings.Builder
	for _, term := range terms {
		var pattern string
		if !strings.ContainsRune(term, 0) {
			args = append(args, "%"+cardSearchLikeEscaper.Replace(term)+"%")
			pattern = "?" + strconv.Itoa(len(args))
		}
		args = append(args, foldCardSearchASCII(term))
		appendCardSearchTerm(&matches, pattern, "?"+strconv.Itoa(len(args)))
	}

	var result CardSearchResult
	firstTerm := foldCardSearchASCII(terms[0])
	orderAndLimit := cardSearchOrder + " LIMIT ?"
	err = r.store.Read(ctx, "search timeline cards", func(ctx context.Context, tx *sql.Tx) error {
		if req.FromDay == "" && req.ToDay == "" {
			// Probe a bounded window in the existing time index. Only a
			// complete page with a known successor can skip the full scan.
			recent := " AND id IN (SELECT id FROM timeline_cards INDEXED BY idx_cards_span"
			if seek != "" {
				recent += " WHERE " + seek
			}
			recent += cardSearchOrder + " LIMIT " + strconv.Itoa(cardSearchRecentRows) + ")"
			items, err := readCardSearchHits(ctx, tx, query.String()+recent+matches.String()+orderAndLimit, append(args, limit+1), firstTerm, limit)
			if err != nil {
				return err
			}
			if len(items) > limit {
				result.Items = items
				return nil
			}
		}
		// A sparse page needs the unrestricted ordered query in this same
		// snapshot. The byte prefilter only rejects impossible matches.
		if fragment := cardSearchPrefilterFragment(terms); fragment != "" {
			if cardSearchPrefilterRegistrationErr != nil {
				return fmt.Errorf("register card search prefilter: %w", cardSearchPrefilterRegistrationErr)
			}
			args = append(args, fragment)
			query.WriteString(" AND daygo_card_search_candidate(?" + strconv.Itoa(len(args)) +
				", title, summary, detailed_summary, category, subcategory, metadata)")
		}
		items, err := readCardSearchHits(ctx, tx, query.String()+matches.String()+orderAndLimit, append(args, limit+1), firstTerm, limit)
		result.Items = items
		return err
	})
	if err != nil {
		return CardSearchResult{}, err
	}
	if len(result.Items) > limit {
		last := result.Items[limit-1]
		result.NextCursor = encodeCardSearchCursor(last.StartTs, last.CardID)
		result.Items = result.Items[:limit]
	}
	return result, nil
}

func readCardSearchHits(ctx context.Context, tx *sql.Tx, statement string, args []any, firstTerm string, limit int) ([]CardSearchHit, error) {
	rows, err := tx.QueryContext(ctx, statement, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items := make([]CardSearchHit, 0, limit+1)
	for rows.Next() {
		hit, err := scanCardSearchHit(rows, firstTerm)
		if err != nil {
			return nil, err
		}
		items = append(items, hit)
	}
	return items, rows.Err()
}

func (req CardSearchRequest) terms(loc *time.Location) ([]string, error) {
	query := strings.TrimSpace(req.Query)
	if query == "" || utf8.RuneCountInString(query) > cardSearchMaxQuery {
		return nil, fmt.Errorf("search cards: %w: query must contain 1–100 characters", ErrInvalidCardSearch)
	}
	terms := strings.Fields(query)
	if len(terms) > cardSearchMaxTerms {
		return nil, fmt.Errorf("search cards: %w: query must contain at most 8 words", ErrInvalidCardSearch)
	}
	for _, day := range []string{req.FromDay, req.ToDay} {
		if day != "" {
			if _, err := timeutil.ParseDay(day, loc); err != nil {
				return nil, fmt.Errorf("search cards: %w: dates must use yyyy-MM-dd", ErrInvalidCardSearch)
			}
		}
	}
	if req.FromDay != "" && req.ToDay != "" && req.FromDay > req.ToDay {
		return nil, fmt.Errorf("search cards: %w: fromDay must not follow toDay", ErrInvalidCardSearch)
	}
	if req.Limit < 0 || req.Limit > cardSearchMaxLimit {
		return nil, fmt.Errorf("search cards: %w: limit must be 0 or 1–50", ErrInvalidCardSearch)
	}
	return terms, nil
}

func appendCardSearchTerm(query *strings.Builder, pattern, literal string) {
	match := func(field string) string {
		// LIKE treats a zero byte as the end of a string. SQLite's lower and
		// instr preserve it and fold the same ASCII case pairs.
		literalMatch := "instr(lower(" + field + "), " + literal + ") > 0"
		if pattern == "" {
			return literalMatch
		}
		return "(" + field + " LIKE " + pattern + ` ESCAPE '\'` +
			" OR (instr(" + field + ", char(0)) > 0 AND " + literalMatch + "))"
	}
	query.WriteString(" AND (" + match("title") + " OR " + match("summary") + " OR " + match("detailed_summary"))
	query.WriteString(" OR " + match("category") + " OR " + match("subcategory"))
	// Unescaped JSON must contain a matching string verbatim. Escaped JSON
	// always goes through the parser so encoded keys and values can match too.
	query.WriteString(" OR CASE WHEN " + match("metadata") + ` OR instr(metadata, '\') > 0
		THEN CASE WHEN json_valid(metadata) THEN (` + match(cardSearchPrimary) + " OR " + match(cardSearchSecondary) +
		") END END)")
}

const cardSearchCursorBytes = 16

func encodeCardSearchCursor(start, id int64) string {
	var cursor [cardSearchCursorBytes]byte
	binary.BigEndian.PutUint64(cursor[:8], uint64(start))
	binary.BigEndian.PutUint64(cursor[8:], uint64(id))
	return base64.RawURLEncoding.EncodeToString(cursor[:])
}

func decodeCardSearchCursor(cursor string) (start, id int64, err error) {
	if len(cursor) == base64.RawURLEncoding.EncodedLen(cardSearchCursorBytes) {
		var decoded [cardSearchCursorBytes]byte
		n, err := base64.RawURLEncoding.Strict().Decode(decoded[:], []byte(cursor))
		if err == nil && n == len(decoded) {
			start = int64(binary.BigEndian.Uint64(decoded[:8]))
			id = int64(binary.BigEndian.Uint64(decoded[8:]))
			if id > 0 {
				return start, id, nil
			}
		}
	}
	return 0, 0, fmt.Errorf("search cards: %w: invalid cursor", ErrInvalidCardSearch)
}

func scanCardSearchHit(rows *sql.Rows, firstTerm string) (CardSearchHit, error) {
	var hit CardSearchHit
	var summary, detail, subcategory, primary, secondary string
	if err := rows.Scan(&hit.CardID, &hit.Day, &hit.StartTs, &hit.EndTs, &hit.Category, &hit.Title,
		&summary, &detail, &subcategory, &primary, &secondary); err != nil {
		return CardSearchHit{}, err
	}
	fields := [...]struct{ name, text string }{
		{"title", hit.Title},
		{"summary", summary},
		{"detailedSummary", detail},
		{"appSite", primary},
		{"appSite", secondary},
		{"category", hit.Category},
		{"subcategory", subcategory},
	}
	for _, field := range fields {
		if idx := strings.Index(foldCardSearchASCII(field.text), firstTerm); idx >= 0 {
			hit.MatchField = field.name
			hit.Snippet = cardSearchSnippet(field.text, utf8.RuneCountInString(field.text[:idx]), utf8.RuneCountInString(firstTerm))
			return hit, nil
		}
	}
	return CardSearchHit{}, errors.New("search cards: matched row has no matching field")
}

func foldCardSearchASCII(text string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}, text)
}

func cardSearchSnippet(text string, start, termLen int) string {
	chars := []rune(text)
	if len(chars) <= cardSearchSnippetLimit {
		return string(chars)
	}
	// Center on the first match, then use available context when it is near
	// either edge. Reserve a rune for each ellipsis that actually occurs.
	contextRunes := (cardSearchSnippetLimit - 2 - termLen) / 2
	left := min(max(0, start-contextRunes), len(chars)-(cardSearchSnippetLimit-1))
	right := left + cardSearchSnippetLimit
	var prefix, suffix string
	if left > 0 {
		prefix = "…"
		right--
	}
	if right < len(chars) {
		suffix = "…"
		right--
	}
	return prefix + string(chars[left:right]) + suffix
}
