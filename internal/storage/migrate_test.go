package storage

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

// userVersionOf reads PRAGMA user_version through a raw connection, so the test
// observes on-disk state rather than trusting this package's own accessor.
//
// It takes the already-open store rather than a directory: opening a second
// instance would contend with the one under test and silently take the
// read-only path, which would make the assertion meaningless.
func userVersionOf(t *testing.T, store *Store) int {
	t.Helper()
	var version int
	if err := store.db.QueryRowContext(context.Background(), "PRAGMA user_version").Scan(&version); err != nil {
		t.Fatalf("read user_version: %v", err)
	}
	return version
}

// versionAtLeastOne is a guard on the chain itself: user_version must start at
// 1, not 0 (docs/03 §3.3). Without this, an empty chain would silently produce
// a schema-less database that still reported success.
func TestMigrationChainStartsAtOne(t *testing.T) {
	if len(migrations) == 0 {
		t.Fatal("migration chain is empty; user_version cannot start at 1")
	}
	if migrations[0].version != 1 {
		t.Fatalf("first migration version = %d, want 1", migrations[0].version)
	}
	for i, m := range migrations {
		if m.version != i+1 {
			t.Fatalf("migration %d has version %d; the chain must be contiguous", i, m.version)
		}
		if m.name == "" {
			t.Fatalf("migration %d has no name; names are the only diagnostic label", i)
		}
		if m.apply == nil {
			t.Fatalf("migration %d has no apply function", i)
		}
	}
}

func TestOpenMigratesFreshDatabaseToCurrentVersion(t *testing.T) {
	dir := newDir(t)
	store := openWriter(t, dir)

	if got := userVersionOf(t, store); got != schemaVersion() {
		t.Fatalf("user_version = %d, want %d", got, schemaVersion())
	}
}

// The CLI reports this version through a read-only connection.
func TestSchemaVersionOnBothConnections(t *testing.T) {
	ctx := context.Background()
	writer := openWriter(t, newDir(t))
	reader, err := OpenReadOnly(ctx, writer.Path(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	for name, store := range map[string]*Store{"writer": writer, "read-only": reader} {
		if version, err := store.SchemaVersion(ctx); err != nil || version != schemaVersion() {
			t.Errorf("%s: SchemaVersion = %d, %v; want %d", name, version, err, schemaVersion())
		}
	}
}

// DB-1: migrating an already-migrated database must change nothing. It is the
// property that makes a re-run after a crash safe.
func TestMigrationIsIdempotent(t *testing.T) {
	dir := newDir(t)

	first := openWriter(t, dir)
	before := schemaFingerprint(t, first)
	if err := first.Close(); err != nil {
		t.Fatalf("Close first: %v", err)
	}

	// Reopening runs migrate() again over a database already at the target
	// version. Nothing may change.
	second := openWriter(t, dir)
	after := schemaFingerprint(t, second)

	if before != after {
		t.Fatalf("schema changed on second migration:\nbefore:\n%s\nafter:\n%s", before, after)
	}
	if got := userVersionOf(t, second); got != schemaVersion() {
		t.Fatalf("user_version = %d after re-migration, want %d", got, schemaVersion())
	}
}

// schemaFingerprint renders the schema so two migrations can be compared. It
// uses sqlite_master rather than a per-table query so a table added by a future
// migration is covered without editing this test.
func schemaFingerprint(t *testing.T, store *Store) string {
	t.Helper()
	rows, err := store.db.QueryContext(context.Background(),
		"SELECT type, name, sql FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' ORDER BY type, name")
	if err != nil {
		t.Fatalf("read sqlite_master: %v", err)
	}
	defer func() { _ = rows.Close() }()

	var out string
	for rows.Next() {
		var typ, name string
		var stmt sql.NullString
		if err := rows.Scan(&typ, &name, &stmt); err != nil {
			t.Fatalf("scan sqlite_master: %v", err)
		}
		out += typ + " " + name + " " + stmt.String + "\n"
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate sqlite_master: %v", err)
	}
	return out
}

func TestMigrateCreatesRecordingTables(t *testing.T) {
	store := openWriter(t, newDir(t))
	for _, table := range []string{"pending_captures", "screenshots"} {
		var name string
		if err := store.db.QueryRowContext(context.Background(), "SELECT name FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&name); err != nil {
			t.Fatalf("%s missing after migration: %v", table, err)
		}
	}
}

// A database from a newer build must be refused rather than written to. This
// build cannot know what a future version's schema means (docs/03 §3.3).
func TestMigrateRefusesNewerSchemaVersion(t *testing.T) {
	dir := newDir(t)

	// Write a version far ahead of this build's target.
	store := openWriter(t, dir)
	if err := store.Write(context.Background(), "bump user_version", func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "PRAGMA user_version = 9999")
		return err
	}); err != nil {
		t.Fatalf("set user_version: %v", err)
	}
	_ = store.Close()

	_, err := Open(context.Background(), Options{Dir: dir})
	if err == nil {
		t.Fatal("Open accepted a database from a newer schema version")
	}
	// A newer file is not corrupt; it is merely unreadable by this build. Sending
	// it down the recovery path would destroy a valid database.
	if IsCorrupt(err) {
		t.Fatalf("newer schema version classified as corruption: %v", err)
	}
}

// A database whose version was reset reports 0, the value migrate() treats as
// "apply the whole chain".
func TestUnmigratedDatabaseReportsVersionZero(t *testing.T) {
	dir := newDir(t)

	// Create the file without going through Open, so no migration runs.
	store := openWriter(t, dir)
	if err := store.Write(context.Background(), "reset version", func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "PRAGMA user_version = 0")
		return err
	}); err != nil {
		t.Fatalf("reset: %v", err)
	}
	var version int
	if err := store.db.QueryRowContext(context.Background(), "PRAGMA user_version").Scan(&version); err != nil {
		t.Fatalf("read: %v", err)
	}
	if version != 0 {
		t.Fatalf("user_version = %d, want 0", version)
	}
}

func copyFile(t *testing.T, src, dst string) {
	t.Helper()
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("read fixture %s: %v", src, err)
	}
	if err := os.WriteFile(dst, data, 0o600); err != nil {
		t.Fatalf("write %s: %v", dst, err)
	}
}

// DB-2 for v19: upgrade a v18 database and assert the journal rebuild keeps
// every field except the dropped summary.
//
// v18 is the schema of v0.1.0, the first public release, so the fixtures start
// here. They are binary .db files rather than SQL dumps: a dump would be
// re-executed by this build's own DDL and could not reveal a migration that
// corrupts a database written by a previous binary (docs/05 §5.6.2 rule 3).
// .gitignore keeps testdata/**/*.db trackable for exactly this reason.
func TestMigrateV18FixtureDropsJournalSummary(t *testing.T) {
	fixture := filepath.Join("testdata", "v18-card-ratings.db")
	if _, err := os.Stat(fixture); err != nil {
		t.Fatalf("fixture missing (%v); it is a frozen baseline, restore it from git", err)
	}

	dir := newDir(t)
	dst := filepath.Join(dir, DatabaseFileName)
	copyFile(t, fixture, dst)

	store := openWriter(t, dir)
	if got := userVersionOf(t, store); got != schemaVersion() {
		t.Fatalf("user_version = %d after upgrade, want %d", got, schemaVersion())
	}
	ctx := context.Background()

	// The summary column is gone.
	rows, err := store.db.QueryContext(ctx, "PRAGMA table_info(journal_entries)")
	if err != nil {
		t.Fatalf("table_info: %v", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var cid int
		var name, colType string
		var notNull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			t.Fatal(err)
		}
		if name == "summary" {
			t.Fatal("journal_entries still has a summary column after v19")
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	// The row's other fields survived the table rebuild.
	entry, ok, err := store.Journal().Get(ctx, "2026-09-16")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("journal row lost in the v19 rebuild")
	}
	if entry.Intentions == nil || *entry.Intentions != "fixture intentions" {
		t.Fatalf("intentions = %v after upgrade, want preserved", entry.Intentions)
	}
	if entry.Notes == nil || *entry.Notes != "fixture notes" {
		t.Fatalf("notes = %v after upgrade, want preserved", entry.Notes)
	}
	if entry.Status != JournalStatusIntentionsSet {
		t.Fatalf("status = %q after upgrade, want %q", entry.Status, JournalStatusIntentionsSet)
	}
}

// DB-2 for v20: upgrade a database written by a v19 build. plan_blocks arrives
// empty while every earlier row survives — the card, its rating, the journal
// entry (rebuilt by v19) and the providers — and a block can then be planned
// against an upgraded category.
func TestMigrateV19FixtureCreatesPlanTable(t *testing.T) {
	fixture := filepath.Join("testdata", "v19-journal-no-summary.db")
	if _, err := os.Stat(fixture); err != nil {
		t.Fatalf("fixture missing (%v); regenerate with: go run ./internal/storage/testdata/gen.go", err)
	}

	dir := newDir(t)
	dst := filepath.Join(dir, DatabaseFileName)
	copyFile(t, fixture, dst)

	store := openWriterAt(t, dir, "Asia/Shanghai")
	if got := userVersionOf(t, store); got != schemaVersion() {
		t.Fatalf("user_version = %d after upgrade, want %d", got, schemaVersion())
	}
	ctx := context.Background()

	cards, err := store.Cards().CardsForDay(ctx, "2026-09-16")
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 1 {
		t.Fatalf("cards = %d after upgrade, want 1", len(cards))
	}
	if rating, err := store.Reviews().Rating(ctx, cards[0].ID); err != nil || rating != RatingUp {
		t.Fatalf("rating = %q, %v after upgrade, want %q", rating, err, RatingUp)
	}
	entry, ok, err := store.Journal().Get(ctx, "2026-09-16")
	if err != nil || !ok || entry.Intentions == nil || *entry.Intentions != "fixture intentions" {
		t.Fatalf("journal = %+v, %v, %v after upgrade, want the v19 row intact", entry, ok, err)
	}
	providers, err := store.Providers().List(ctx)
	if err != nil || len(providers) != 2 {
		t.Fatalf("providers = %d, %v after upgrade, want 2", len(providers), err)
	}

	blocks, err := store.Plans().ForDay(ctx, "2026-09-16")
	if err != nil || len(blocks) != 0 {
		t.Fatalf("plan blocks = %v, %v on a freshly upgraded database, want none", blocks, err)
	}
	categories, err := store.Categories().List(ctx)
	if err != nil || len(categories) == 0 {
		t.Fatalf("categories = %v, %v after upgrade", categories, err)
	}
	id, err := store.Plans().Insert(ctx, PlanBlock{
		Day: "2026-09-16", StartTs: cards[0].StartTs, EndTs: cards[0].EndTs, Title: "fixture plan",
		CategoryID: categories[0].ID, Remind: true,
	})
	if err != nil {
		t.Fatalf("plan an upgraded day: %v", err)
	}
	block, err := store.Plans().Get(ctx, id)
	if err != nil || block.CategoryName != categories[0].Name {
		t.Fatalf("planned block = %+v, %v, want it joined to %q", block, err, categories[0].Name)
	}
}

// DB-2 for v21: upgrade a v20 database. providers gains user_agent with the
// empty default, so existing rows keep the Go/SDK default, and the column
// round-trips through the repository.
func TestMigrateV20FixtureAddsProviderUserAgent(t *testing.T) {
	fixture := filepath.Join("testdata", "v20-plan-blocks.db")
	if _, err := os.Stat(fixture); err != nil {
		t.Fatalf("fixture missing (%v); regenerate with: go run ./internal/storage/testdata/gen.go", err)
	}

	dir := newDir(t)
	dst := filepath.Join(dir, DatabaseFileName)
	copyFile(t, fixture, dst)

	store := openWriter(t, dir)
	if got := userVersionOf(t, store); got != schemaVersion() {
		t.Fatalf("user_version = %d after upgrade, want %d", got, schemaVersion())
	}
	ctx := context.Background()

	providers, err := store.Providers().List(ctx)
	if err != nil || len(providers) != 2 {
		t.Fatalf("providers = %d, %v after upgrade, want 2", len(providers), err)
	}
	for _, p := range providers {
		if p.UserAgent != "" {
			t.Fatalf("provider %s user_agent = %q after upgrade, want the empty default", p.ID, p.UserAgent)
		}
	}

	if err := store.Providers().Update(ctx, "fixture-provider-a", Provider{
		DisplayName: "Fixture A", Protocol: "openai", Endpoint: "https://example.invalid/v1",
		Models: []string{"fixture-model-a"}, MaxImages: 0, UserAgent: "Daygo/1.0",
	}); err != nil {
		t.Fatalf("update provider after upgrade: %v", err)
	}
	got, err := store.Providers().Get(ctx, "fixture-provider-a")
	if err != nil || got.UserAgent != "Daygo/1.0" {
		t.Fatalf("user_agent = %q, %v after write, want Daygo/1.0", got.UserAgent, err)
	}
}

func TestMigrateV21FixtureAddsChatMessageErrorCode(t *testing.T) {
	fixture := filepath.Join("testdata", "v21-providers-user-agent.db")
	if _, err := os.Stat(fixture); err != nil {
		t.Fatalf("fixture missing (%v); regenerate with: go run ./internal/storage/testdata/gen.go", err)
	}

	dir := newDir(t)
	dst := filepath.Join(dir, DatabaseFileName)
	copyFile(t, fixture, dst)

	store := openWriter(t, dir)
	if got := userVersionOf(t, store); got != schemaVersion() {
		t.Fatalf("user_version = %d after upgrade, want %d", got, schemaVersion())
	}
	ctx := context.Background()

	// The pre-upgrade rows keep their content, and the failed one gets the
	// empty default rather than a code guessed from its text.
	messages, err := store.Chat().Messages(ctx, "fixture-conversation", 0, 0)
	if err != nil || len(messages) != 2 {
		t.Fatalf("messages = %d, %v after upgrade, want 2", len(messages), err)
	}
	if messages[1].Status != ChatStatusFailed || messages[1].ErrorCode != "" {
		t.Fatalf("failed row = %+v after upgrade, want status failed and empty error_code", messages[1])
	}

	appended, err := store.Chat().AppendMessage(ctx, "fixture-conversation", ChatMessage{
		Role: ChatRoleAssistant, Content: "technical fallback", Status: ChatStatusFailed,
		ErrorCode: "connection",
	})
	if err != nil {
		t.Fatalf("append message after upgrade: %v", err)
	}
	if appended.ErrorCode != "connection" {
		t.Fatalf("appended error_code = %q, want connection", appended.ErrorCode)
	}
	reloaded, err := store.Chat().Messages(ctx, "fixture-conversation", 0, 0)
	if err != nil || len(reloaded) != 3 || reloaded[2].ErrorCode != "connection" {
		t.Fatalf("reread messages = %+v, %v, want error_code connection on the third", reloaded, err)
	}

	providers, err := store.Providers().List(ctx)
	if err != nil || len(providers) != 2 {
		t.Fatalf("providers = %d, %v after upgrade, want 2", len(providers), err)
	}
}
