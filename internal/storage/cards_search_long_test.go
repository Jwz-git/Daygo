//go:build long

package storage

import (
	"context"
	"database/sql"
	"slices"
	"testing"
	"time"
)

// Run with CGO_ENABLED=0 go test -tags long ./internal/storage -run '^TestSearchCardsPerformance$' -count=1 -v.
func TestSearchCardsPerformance(t *testing.T) {
	const totalCards = 200_000
	store := openWriterAt(t, newDir(t), "UTC")
	ctx := context.Background()
	if err := store.Write(ctx, "seed search performance", func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `WITH RECURSIVE numbers(n) AS (
				SELECT 1 UNION ALL SELECT n + 1 FROM numbers WHERE n < ?
			)
			INSERT INTO timeline_cards
				(day, start, end, start_ts, end_ts, category, subcategory, title,
				 summary, detailed_summary, metadata, is_deleted, created_at, updated_at)
			SELECT date(1577836800 + n * 1200, 'unixepoch'), '10:00 AM', '10:20 AM',
				1577851200 + n * 1200, 1577851200 + n * 1200 + 1200,
				CASE n % 3 WHEN 0 THEN 'Coding' WHEN 1 THEN 'Writing' ELSE 'Planning' END,
				CASE n % 3 WHEN 0 THEN 'Frontend' WHEN 1 THEN 'Draft' ELSE 'Review' END,
				CASE WHEN n <= 25 THEN 'Archive-fixture-evidence' ELSE printf('Anonymous activity %06d', n) END,
				'Reviewed a draft, organized the notes and recorded the next steps for a mixed-language fixture.',
				'Reviewed anonymous project notes, consolidated duplicate headings and checked placeholder URLs before saving.',
				CASE WHEN n % 3 = 0 THEN '{"appSites":{"primary":"编辑器","secondary":"fixture.example"},"activityPoints":[{"time":"10:10 AM","description":"Reviewed an anonymous outline"}]}'
					ELSE '{"appSites":{"primary":"Reader","secondary":"notes.example"},"distractions":[]}' END,
				0, 0, 0
			FROM numbers`, totalCards)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if got := rowCount(t, store, "timeline_cards"); got != totalCards {
		t.Fatalf("seeded %d cards, want %d", got, totalCards)
	}

	for _, tc := range []struct {
		name  string
		query string
	}{
		{"recent-metadata-and-text", "编辑器 frontend"},
		{"rare-oldest-page", "archive-fixture-evidence"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := CardSearchRequest{Query: tc.query}
			readPage := func() {
				t.Helper()
				page, err := store.Cards().SearchCards(ctx, req)
				if err != nil || len(page.Items) != 20 || page.NextCursor == "" {
					t.Fatalf("want a full first page and continuation, got %d hits, cursor %t, error %v",
						len(page.Items), page.NextCursor != "", err)
				}
			}
			readPage()
			samples := make([]time.Duration, 9)
			for i := range samples {
				start := time.Now()
				readPage()
				samples[i] = time.Since(start)
			}
			slices.Sort(samples)
			median := samples[len(samples)/2]
			t.Logf("%d cards, %d warm samples, min %s, median %s, max %s", totalCards, len(samples), samples[0], median, samples[len(samples)-1])
			if median > 150*time.Millisecond {
				t.Errorf("median %s exceeds 150 ms", median)
			}
		})
	}
}
