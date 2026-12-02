package storage

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/Jwz-git/Daygo/internal/timeutil"
)

type searchFixtureCard struct {
	id       int64
	start    time.Time
	category string
	title    string
	summary  string
	detail   string
	sub      string
	metadata string
	deleted  bool
}

func insertSearchFixture(t *testing.T, store *Store, cards []searchFixtureCard) {
	t.Helper()
	err := store.Write(context.Background(), "seed card search", func(ctx context.Context, tx *sql.Tx) error {
		for _, c := range cards {
			_, err := tx.ExecContext(ctx, `INSERT INTO timeline_cards
				(id, day, start, end, start_ts, end_ts, category, title, summary, detailed_summary,
				 subcategory, metadata, is_deleted, created_at, updated_at)
				VALUES (?, ?, '10:00 AM', '10:10 AM', ?, ?, ?, ?, ?, NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''), ?, 0, 0)`,
				c.id, timeutil.LogicalDay(c.start, store.Location()), c.start.Unix(), c.start.Add(10*time.Minute).Unix(),
				c.category, c.title, c.summary, c.detail, c.sub, c.metadata, c.deleted)
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("seed search cards: %v", err)
	}
}

func TestSearchCardsMatchesLiteralSubstringsAcrossFields(t *testing.T) {
	store := openWriterAt(t, newDir(t), "Asia/Shanghai")
	late := time.Date(2026, 9, 13, 2, 30, 0, 0, store.Location())
	nextDay := late.Add(4 * time.Hour)
	insertSearchFixture(t, store, []searchFixtureCard{
		{id: 1, start: late, category: "Writing", title: "审核计划 Plan", summary: "Phase 2", detail: "计划"},
		{id: 2, start: nextDay, category: "Coding", title: "计划归档"},
		{id: 3, start: late, title: `Literal 100% path_name C:\tmp`},
		{id: 4, start: late, title: `Literal 100X pathXname C:/tmp`},
		{id: 5, start: late, title: "Äpfel Café"},
		{id: 6, start: late, title: "äpfel Cafe"},
		{id: 7, start: late, category: "Site.example", metadata: `{"appSites":{"primary":"Site.example","secondary":"文档副站"},"activityPoints":[{"description":"hidden-marker"}]}`},
		{id: 8, start: nextDay, title: "计划 deleted", deleted: true},
		{id: 9, start: nextDay, category: "System", title: "计划 fallback"},
		{id: 10, start: late, title: "Legacy metadata", detail: "Legacy-detail", metadata: `{"appSites":{"primary":"broken-json"`},
		{id: 11, start: late, category: "Design", sub: "Subtask"},
		{id: 12, start: late, metadata: `{"appSites":{"primary":{"label":"mistyped-site"},"secondary":"valid-site"}}`},
		{id: 13, start: late, summary: "Phase 2", detail: "archive Phase", title: "Notes"},
		{id: 14, start: late, metadata: `{"\u0061ppSites":{"primary":"e\u0073caped.example"}}`},
		{id: 15, start: late, title: "stored-before\x00Stored-After", metadata: `{"appSites":{"secondary":"before\u0000after-site"}}`},
		{id: 16, start: late, title: "ends-before"},
	})

	tests := []struct {
		name  string
		req   CardSearchRequest
		ids   []int64
		field string
	}{
		{"two-character Chinese, excludes deleted and System", CardSearchRequest{Query: "计划"}, []int64{2, 1}, "title"},
		{"mixed ASCII case and Chinese prefix", CardSearchRequest{Query: "  审核	pLaN  "}, []int64{1}, "title"},
		{"AND across fields", CardSearchRequest{Query: "phase　计划"}, []int64{1}, "summary"},
		{"AND requires every term", CardSearchRequest{Query: "计划 absent"}, nil, ""},
		{"a term cannot join fields", CardSearchRequest{Query: "PlanPhase"}, nil, ""},
		{"literal percent", CardSearchRequest{Query: "100%"}, []int64{3}, "title"},
		{"literal underscore", CardSearchRequest{Query: "path_name"}, []int64{3}, "title"},
		{"literal backslash", CardSearchRequest{Query: `c:\TMP`}, []int64{3}, "title"},
		{"non-ASCII case preserved", CardSearchRequest{Query: "ÄPFEL"}, []int64{5}, "title"},
		{"accented letter preserved", CardSearchRequest{Query: "café"}, []int64{5}, "title"},
		{"unaccented ASCII", CardSearchRequest{Query: "CAFE"}, []int64{6}, "title"},
		{"metadata primary before category", CardSearchRequest{Query: "site.example"}, []int64{7}, "appSite"},
		{"metadata secondary", CardSearchRequest{Query: "副站"}, []int64{7}, "appSite"},
		{"escaped metadata key and value", CardSearchRequest{Query: "escaped.example"}, []int64{14}, "appSite"},
		{"literal NUL inside a term", CardSearchRequest{Query: "before\x00stored"}, []int64{15}, "title"},
		{"text after a stored NUL", CardSearchRequest{Query: "stored-after"}, []int64{15}, "title"},
		{"app site after a decoded NUL", CardSearchRequest{Query: "after-site"}, []int64{15}, "appSite"},
		{"ignores other metadata", CardSearchRequest{Query: "hidden-marker"}, nil, ""},
		{"ignores malformed metadata", CardSearchRequest{Query: "broken-json"}, nil, ""},
		{"metadata value must be a string", CardSearchRequest{Query: "mistyped-site"}, nil, ""},
		{"one invalid app site does not mask the valid one", CardSearchRequest{Query: "valid-site"}, []int64{12}, "appSite"},
		{"detailed summary despite malformed metadata", CardSearchRequest{Query: "legacy-detail"}, []int64{10}, "detailedSummary"},
		{"summary before detailed summary", CardSearchRequest{Query: "phase"}, []int64{13, 1}, "summary"},
		{"category", CardSearchRequest{Query: "esign"}, []int64{11}, "category"},
		{"subcategory", CardSearchRequest{Query: "task"}, []int64{11}, "subcategory"},
		{"through logical day, includes after midnight", CardSearchRequest{Query: "计划", ToDay: "2026-09-12"}, []int64{1}, "title"},
		{"from logical day inclusive", CardSearchRequest{Query: "计划", FromDay: "2026-09-13"}, []int64{2}, "title"},
		{"inclusive date bounds and exact category", CardSearchRequest{Query: "计划", FromDay: "2026-09-12", ToDay: "2026-09-13", Category: "Writing"}, []int64{1}, "title"},
		{"category storage case is exact", CardSearchRequest{Query: "计划", Category: "writing"}, nil, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			page, err := store.Cards().SearchCards(context.Background(), tc.req)
			if err != nil {
				t.Fatal(err)
			}
			var got []int64
			for _, hit := range page.Items {
				got = append(got, hit.CardID)
				if hit.MatchField != tc.field {
					t.Errorf("card %d: matchField = %q, want %q", hit.CardID, hit.MatchField, tc.field)
				}
			}
			if !reflect.DeepEqual(got, tc.ids) || page.NextCursor != "" {
				t.Fatalf("ids = %v, want %v, cursor = %q", got, tc.ids, page.NextCursor)
			}
		})
	}
}

func TestSearchCardsCursorAndLimit(t *testing.T) {
	store := openWriter(t, newDir(t))
	start := time.Date(2026, 9, 12, 10, 0, 0, 0, store.Location())
	cards := make([]searchFixtureCard, 52)
	for i := range cards {
		cards[i] = searchFixtureCard{id: int64(i + 1), start: start, title: "shared"}
	}
	cards[0].start = start.Add(time.Second)
	cards[51].start = start.Add(-time.Second)
	insertSearchFixture(t, store, cards)
	for _, limit := range []int{0, 1, 50} {
		req := CardSearchRequest{Query: "shared", Limit: limit}
		var hits []int64
		for range 52 {
			page, err := store.Cards().SearchCards(context.Background(), req)
			if err != nil {
				t.Fatal(err)
			}
			wantSize := limit
			if wantSize == 0 {
				wantSize = 20
			}
			if len(page.Items) != min(wantSize, len(cards)-len(hits)) {
				t.Fatalf("limit %d: unexpected page length %d at offset %d", limit, len(page.Items), len(hits))
			}
			for _, hit := range page.Items {
				hits = append(hits, hit.CardID)
			}
			if page.NextCursor == "" {
				break
			}
			req.Cursor = page.NextCursor
		}
		var want []int64
		want = append(want, 1)
		for id := int64(51); id >= 2; id-- {
			want = append(want, id)
		}
		want = append(want, 52)
		if !reflect.DeepEqual(hits, want) {
			t.Fatalf("limit %d: got %v, want %v", limit, hits, want)
		}
	}
}

func TestSearchCardsFindsMatchesOutsideRecentCandidates(t *testing.T) {
	store := openWriter(t, newDir(t))
	start := time.Date(2026, 9, 12, 5, 0, 0, 0, store.Location())
	cards := make([]searchFixtureCard, 300)
	for i := range cards {
		cards[i] = searchFixtureCard{id: int64(i + 1), start: start.Add(time.Duration(i) * time.Second), title: "unrelated"}
	}
	cards[0].summary = "Archived evidence-prefix"
	cards[1].metadata = `{"appSites":{"secondary":"evidence-\u0070refix"}}`
	cards[298].title = "Current Evidence-Prefix"
	cards[299].title = "Unrelated prefix"
	insertSearchFixture(t, store, cards)

	req := CardSearchRequest{Query: "EVIDENCE-PREFIX", Limit: 1}
	for i, want := range []int64{299, 2, 1} {
		page, err := store.Cards().SearchCards(context.Background(), req)
		if err != nil || len(page.Items) != 1 || page.Items[0].CardID != want {
			t.Fatalf("page %d = %+v, err = %v, want card %d", i+1, page, err, want)
		}
		if got, wantMore := page.NextCursor != "", i < 2; got != wantMore {
			t.Fatalf("page %d has continuation %t, want %t", i+1, got, wantMore)
		}
		req.Cursor = page.NextCursor
	}
}

func TestSearchCardsRequestBoundaries(t *testing.T) {
	store := openWriter(t, newDir(t))
	for _, req := range []CardSearchRequest{
		{Query: strings.Repeat("界", 100)},
		{Query: "one two three four five six seven eight"},
		{Query: "example", FromDay: "2024-02-29", ToDay: "2024-02-29", Limit: 50},
	} {
		if _, err := store.Cards().SearchCards(context.Background(), req); err != nil {
			t.Fatalf("valid request %+v: %v", req, err)
		}
	}
	for _, req := range []CardSearchRequest{
		{Query: " 　	"},
		{Query: strings.Repeat("界", 101)},
		{Query: "one two three four five six seven eight nine"},
		{Query: "example", FromDay: "2026-02-29"},
		{Query: "example", ToDay: "2026-2-01"},
		{Query: "example", FromDay: "2026-10-02", ToDay: "2026-10-01"},
		{Query: "example", Limit: -1},
		{Query: "example", Limit: 51},
		{Query: "example", Cursor: "!invalid"},
		{Query: "example", Cursor: "AAAAAAAAAAAAAAAAAAAAAA"},
	} {
		if _, err := store.Cards().SearchCards(context.Background(), req); !errors.Is(err, ErrInvalidCardSearch) {
			t.Fatalf("request %+v: got %v, want invalid card search", req, err)
		}
	}
}

func TestSearchCardsSnippetBoundaries(t *testing.T) {
	store := openWriter(t, newDir(t))
	start := time.Date(2026, 9, 12, 10, 0, 0, 0, store.Location())
	insertSearchFixture(t, store, []searchFixtureCard{
		{id: 1, start: start, title: "leftHit" + strings.Repeat("界", 220)},
		{id: 2, start: start, title: strings.Repeat("界", 220) + "rightHit"},
		{id: 3, start: start, title: strings.Repeat("界", 220) + "middleHit" + strings.Repeat("🙂", 220)},
		{id: 4, start: start, title: "short mixed 界"},
		{id: 5, start: start, title: "firstHit" + strings.Repeat("界", 220) + "firstHit"},
	})
	for _, tc := range []struct {
		query, match string
		left, right  bool
	}{
		{"LEFTHIT", "leftHit", false, true},
		{"righthit", "rightHit", true, false},
		{"middlehit", "middleHit", true, true},
		{"short 界", "short mixed 界", false, false},
		{"firsthit", "firstHit", false, true},
	} {
		req := CardSearchRequest{Query: tc.query}
		page, err := store.Cards().SearchCards(context.Background(), req)
		if err != nil || len(page.Items) != 1 {
			t.Fatalf("search %q = %+v, err %v", req.Query, page, err)
		}
		snippet := page.Items[0].Snippet
		if !utf8.ValidString(snippet) || utf8.RuneCountInString(snippet) > 160 ||
			!strings.Contains(snippet, tc.match) || strings.HasPrefix(snippet, "…") != tc.left || strings.HasSuffix(snippet, "…") != tc.right {
			t.Errorf("search %q: invalid snippet %q", req.Query, snippet)
		}
	}
}
