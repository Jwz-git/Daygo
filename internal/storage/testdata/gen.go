//go:build ignore

// Command gen writes the anonymous binary fixtures used by the storage tests.
//
// Run from the repository root:
//
//	go run ./internal/storage/testdata/gen.go
//
// The generator is committed so the fixtures are reproducible; the .db files it
// writes are committed too, because DB-2 needs a database written by a previous
// version and that cannot be recreated by this build's own DDL.
//
// v18-card-ratings.db is a frozen baseline: v18 is the schema of v0.1.0, the
// first public release, and every later fixture is derived from it. This
// generator reads that file but never writes it; if it is lost, restore it from
// git. Databases older than v18 never left development, so they have no fixture.
//
// Every value here is invented. No fixture may contain real user data, and none
// does: docs/modules/data.md requires isolated, anonymous fixtures.
package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func main() {
	outDir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	// Allow running from the repository root or from this directory.
	if _, err := os.Stat(filepath.Join(outDir, "gen.go")); err != nil {
		outDir = filepath.Join(outDir, "internal", "storage", "testdata")
	}

	if err := writeV19(outDir); err != nil {
		log.Fatalf("v19-journal-no-summary.db: %v", err)
	}
	if err := writeV20(outDir); err != nil {
		log.Fatalf("v20-plan-blocks.db: %v", err)
	}
	if err := writeV21(outDir); err != nil {
		log.Fatalf("v21-providers-user-agent.db: %v", err)
	}
	if err := writeV22(outDir); err != nil {
		log.Fatalf("v22-human-card-source.db: %v", err)
	}
	if err := writeV23(outDir); err != nil {
		log.Fatalf("v23-category-archetype-source.db: %v", err)
	}
	if err := writeV24(outDir); err != nil {
		log.Fatalf("v24-onboarding-source.db: %v", err)
	}
	if err := writeV25(outDir); err != nil {
		log.Fatalf("v25-token-usage-source.db: %v", err)
	}
	if err := writeV26(outDir); err != nil {
		log.Fatalf("v26-transcription-source.db: %v", err)
	}
	if err := writeV27(outDir); err != nil {
		log.Fatalf("v27-card-repair-source.db: %v", err)
	}
	if err := writeTruncated(filepath.Join(outDir, "truncated.db")); err != nil {
		log.Fatalf("truncated.db: %v", err)
	}
	if err := writeNotADatabase(filepath.Join(outDir, "notadb.db")); err != nil {
		log.Fatalf("notadb.db: %v", err)
	}
	fmt.Println("fixtures written to", outDir)
}

// writeTruncated builds a small database holding one invented table, then cuts
// it short so opening or reading it fails as corruption.
func writeTruncated(path string) error {
	if err := writeMarkerDatabase(path); err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	// Keep the header so the file is still recognizably a database, but drop
	// enough that the page tree cannot be read.
	if err := os.Truncate(path, info.Size()/3); err != nil {
		return err
	}
	return nil
}

func writeMarkerDatabase(path string) error {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	stmts := []string{
		`CREATE TABLE legacy_marker (
			id   INTEGER PRIMARY KEY,
			note TEXT NOT NULL
		)`,
		`INSERT INTO legacy_marker (id, note) VALUES
			(1, 'anonymous-fixture-alpha'),
			(2, 'anonymous-fixture-beta')`,
		// user_version stays 0: this database predates the migration chain.
		`PRAGMA user_version = 0`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("exec %q: %w", stmt, err)
		}
	}
	return nil
}

// writeNotADatabase writes a file with no SQLite header at all.
func writeNotADatabase(path string) error {
	return os.WriteFile(path, []byte("this is not a sqlite database\n"), 0o600)
}

// writeV19 builds a version-19 database from the v18 fixture by applying the
// v19 journal rebuild (summary column dropped). The v20 migration test
// upgrades this file and proves plan_blocks arrives while every prior row —
// the card, its rating, the journal entry, the providers — survives.
func writeV19(outDir string) error {
	v18Path := filepath.Join(outDir, "v18-card-ratings.db")
	v19Path := filepath.Join(outDir, "v19-journal-no-summary.db")
	data, err := os.ReadFile(v18Path)
	if err != nil {
		return err
	}
	if err := os.WriteFile(v19Path, data, 0o600); err != nil {
		return err
	}
	db, err := sql.Open("sqlite", "file:"+v19Path)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	stmts := []string{
		`CREATE TABLE journal_entries_v19 (
			day         TEXT PRIMARY KEY,
			intentions  TEXT,
			notes       TEXT,
			goals       TEXT,
			reflections TEXT,
			status      TEXT    NOT NULL,
			updated_at  INTEGER NOT NULL
		)`,
		`INSERT INTO journal_entries_v19 (day, intentions, notes, goals, reflections, status, updated_at)
		 SELECT day, intentions, notes, goals, reflections, status, updated_at FROM journal_entries`,
		`DROP TABLE journal_entries`,
		`ALTER TABLE journal_entries_v19 RENAME TO journal_entries`,
		`PRAGMA user_version = 19`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

// writeV20 builds a version-20 database from the v19 fixture by adding the
// plan_blocks table, exactly as the v20 migration does. The v21 migration test
// upgrades this file and proves the providers table gains the user_agent column
// with its default while every existing provider row survives untouched.
func writeV20(outDir string) error {
	v19Path := filepath.Join(outDir, "v19-journal-no-summary.db")
	v20Path := filepath.Join(outDir, "v20-plan-blocks.db")
	data, err := os.ReadFile(v19Path)
	if err != nil {
		return err
	}
	if err := os.WriteFile(v20Path, data, 0o600); err != nil {
		return err
	}
	db, err := sql.Open("sqlite", "file:"+v20Path)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	stmts := []string{
		`CREATE TABLE plan_blocks (
			id           INTEGER PRIMARY KEY AUTOINCREMENT,
			day          TEXT    NOT NULL,
			start_ts     INTEGER NOT NULL,
			end_ts       INTEGER NOT NULL CHECK (end_ts > start_ts),
			title        TEXT    NOT NULL,
			notes        TEXT,
			category_id  TEXT    REFERENCES categories(id) ON DELETE SET NULL,
			status       TEXT    NOT NULL DEFAULT 'planned'
			                     CHECK (status IN ('planned', 'done', 'skipped')),
			completed_at INTEGER,
			remind       INTEGER NOT NULL DEFAULT 1,
			created_at   INTEGER NOT NULL,
			updated_at   INTEGER NOT NULL
		)`,
		`CREATE INDEX plan_blocks_day ON plan_blocks (day, start_ts)`,
		`PRAGMA user_version = 20`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

// writeV21 builds a version-21 database from the v20 fixture by adding the
// providers.user_agent column, exactly as the v21 migration does. It also seeds
// a chat conversation with a user message and a failed assistant message: the
// fixtures from v8 on are built from scratch, so without them the v22 migration
// test would upgrade an empty chat_messages table and prove nothing about the
// error_code default reaching existing rows.
func writeV21(outDir string) error {
	v20Path := filepath.Join(outDir, "v20-plan-blocks.db")
	v21Path := filepath.Join(outDir, "v21-providers-user-agent.db")
	data, err := os.ReadFile(v20Path)
	if err != nil {
		return err
	}
	if err := os.WriteFile(v21Path, data, 0o600); err != nil {
		return err
	}
	db, err := sql.Open("sqlite", "file:"+v21Path)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	stmts := []string{
		`ALTER TABLE providers ADD COLUMN user_agent TEXT NOT NULL DEFAULT ''`,
		`INSERT INTO chat_conversations (id, title, provider_id, model, created_at, updated_at)
			VALUES ('fixture-conversation', 'fixture title', 'fixture-provider-a', '', 1700000001, 1700000004)`,
		`INSERT INTO chat_messages (id, conversation_id, role, content, status, created_at, tool_name, tool_arguments)
			VALUES (1, 'fixture-conversation', 'user', 'fixture question', NULL, 1700000002, NULL, NULL)`,
		// A failed turn written before error_code existed: the upgrade must give
		// it the empty default, not a guessed code.
		`INSERT INTO chat_messages (id, conversation_id, role, content, status, created_at, tool_name, tool_arguments)
			VALUES (2, 'fixture-conversation', 'assistant', 'unavailable: provider request failed', 'failed', 1700000003, NULL, NULL)`,
		`PRAGMA user_version = 21`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

// writeV22 records the schema before human-card protection, including live
// and deleted cards plus feedback, so v23 must preserve real old-row shapes.
func writeV22(outDir string) error {
	data, err := os.ReadFile(filepath.Join(outDir, "v21-providers-user-agent.db"))
	if err != nil {
		return err
	}
	fixture := filepath.Join(outDir, "v22-human-card-source.db")
	if err := os.WriteFile(fixture, data, 0o600); err != nil {
		return err
	}
	db, err := sql.Open("sqlite", "file:"+fixture)
	if err != nil {
		return err
	}
	defer db.Close()
	for _, stmt := range []string{
		`ALTER TABLE chat_messages ADD COLUMN error_code TEXT NOT NULL DEFAULT ''`,
		`INSERT INTO timeline_cards(id,day,start,end,start_ts,end_ts,category,title,summary,is_deleted,created_at,updated_at)
		 VALUES (900,'2026-09-12','10:00 AM','10:15 AM',1789178400,1789179300,'Work','anonymous live','anonymous summary',0,100,100),
		 (901,'2026-09-12','10:15 AM','10:30 AM',1789179300,1789180200,'Work','anonymous rated','anonymous summary',0,100,100),
		 (902,'2026-09-12','10:00 AM','10:15 AM',1789178400,1789179300,'Work','anonymous retired','anonymous summary',1,100,101)`,
		`INSERT INTO card_reviews(card_id,day,verdict,minutes,created_at,updated_at) VALUES (900,'2026-09-12','focus',15,100,100)`,
		`INSERT INTO card_ratings(card_id,rating,created_at,updated_at) VALUES (901,'up',100,100)`,
		`PRAGMA user_version = 22`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

// writeV23 builds a version-23 database from the v22 fixture by adding the
// card edit marker exactly as the v23 migration does, plus anonymous user
// categories whose names exercise every branch of the v24 archetype backfill:
// case and outer spaces are ignored, and an unknown name keeps the default.
func writeV23(outDir string) error {
	data, err := os.ReadFile(filepath.Join(outDir, "v22-human-card-source.db"))
	if err != nil {
		return err
	}
	fixture := filepath.Join(outDir, "v23-category-archetype-source.db")
	if err := os.WriteFile(fixture, data, 0o600); err != nil {
		return err
	}
	db, err := sql.Open("sqlite", "file:"+fixture)
	if err != nil {
		return err
	}
	defer db.Close()
	for _, stmt := range []string{
		`ALTER TABLE timeline_cards ADD COLUMN is_user_edited INTEGER NOT NULL DEFAULT 0 CHECK (is_user_edited IN (0,1))`,
		`UPDATE timeline_cards SET is_user_edited=1 WHERE is_deleted=0`,
		`INSERT INTO categories (id, name, color_hex, details, sort_order, is_system, is_idle, created_at, updated_at) VALUES
		 ('00000000-0000-4000-8000-000000000101', 'Coding', '#111111', 'anonymous', 3, 0, 0, 100, 100),
		 ('00000000-0000-4000-8000-000000000102', ' reading ', '#222222', 'anonymous', 4, 0, 0, 100, 100),
		 ('00000000-0000-4000-8000-000000000103', 'MEETINGS', '#333333', 'anonymous', 5, 0, 0, 100, 100),
		 ('00000000-0000-4000-8000-000000000104', 'Break', '#444444', 'anonymous', 6, 0, 0, 100, 100),
		 ('00000000-0000-4000-8000-000000000105', 'Admin', '#555555', 'anonymous', 7, 0, 0, 100, 100),
		 ('00000000-0000-4000-8000-000000000106', 'Side Project', '#666666', 'anonymous', 8, 0, 0, 100, 100)`,
		`PRAGMA user_version = 23`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

// writeV24 builds a version-24 database from the v23 fixture by adding the
// category archetype column and its backfill result, exactly as the v24
// migration leaves it. The fixture holds providers and cards but no
// app_settings row, so the v25 migration must mark onboarding done from the
// data alone rather than from a setting someone already wrote.
func writeV24(outDir string) error {
	data, err := os.ReadFile(filepath.Join(outDir, "v23-category-archetype-source.db"))
	if err != nil {
		return err
	}
	fixture := filepath.Join(outDir, "v24-onboarding-source.db")
	if err := os.WriteFile(fixture, data, 0o600); err != nil {
		return err
	}
	db, err := sql.Open("sqlite", "file:"+fixture)
	if err != nil {
		return err
	}
	defer db.Close()
	for _, stmt := range []string{
		`ALTER TABLE categories ADD COLUMN archetype TEXT NOT NULL DEFAULT 'forge'
			CHECK (archetype IN ('forge', 'sanctum', 'nexus', 'camp', 'order'))`,
		`UPDATE categories SET archetype = 'order' WHERE name IN ('System', 'Admin')`,
		`UPDATE categories SET archetype = 'camp' WHERE name IN ('Idle', 'Break')`,
		`UPDATE categories SET archetype = 'sanctum' WHERE name = ' reading '`,
		`UPDATE categories SET archetype = 'nexus' WHERE name = 'MEETINGS'`,
		`PRAGMA user_version = 24`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

// writeV25 hands v26 an anonymous usage row in a complete pre-index database.
func writeV25(outDir string) error {
	data, err := os.ReadFile(filepath.Join(outDir, "v24-onboarding-source.db"))
	if err != nil {
		return err
	}
	fixture := filepath.Join(outDir, "v25-token-usage-source.db")
	if err := os.WriteFile(fixture, data, 0600); err != nil {
		return err
	}
	db, err := sql.Open("sqlite", "file:"+fixture)
	if err != nil {
		return err
	}
	defer db.Close()
	for _, stmt := range []string{
		`INSERT INTO app_settings (key, value, updated_at) VALUES ('system.onboardingCompleted', 'true', 0)`,
		`INSERT INTO llm_calls
			(provider_id, protocol, requested_model, purpose, attempt_no, started_at, finished_at, latency_ms, outcome, input_tokens, output_tokens)
			VALUES ('anonymous', 'openai', 'fixture', 'cards', 1, 100, 101, 1000, 'success', 42, 7)`,
		`PRAGMA user_version = 25`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

// writeV26 makes an old completed transcription whose generation is unknown.
func writeV26(outDir string) error {
	data, err := os.ReadFile(filepath.Join(outDir, "v25-token-usage-source.db"))
	if err != nil {
		return err
	}
	path := filepath.Join(outDir, "v26-transcription-source.db")
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		return err
	}
	defer db.Close()
	for _, stmt := range []string{
		`CREATE INDEX idx_llm_calls_started_at ON llm_calls (started_at)`,
		`INSERT INTO analysis_batches (id, start_ts, end_ts, status, created_at, updated_at)
		  VALUES (1000, 100, 120, 'failed', 100, 120)`,
		`INSERT INTO observations (batch_id, start_ts, end_ts, observation, created_at)
		  VALUES (1000, 100, 120, 'anonymous legacy transcription', 120)`,
		`PRAGMA user_version = 26`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

func writeV27(outDir string) error {
	data, err := os.ReadFile(filepath.Join(outDir, "v26-transcription-source.db"))
	if err != nil {
		return err
	}
	path := filepath.Join(outDir, "v27-card-repair-source.db")
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		return err
	}
	defer db.Close()
	for _, stmt := range []string{
		`ALTER TABLE analysis_batches ADD COLUMN transcription_ready INTEGER NOT NULL DEFAULT 0 CHECK (transcription_ready IN (0, 1))`,
		`INSERT INTO timeline_cards (id, day, start, end, start_ts, end_ts, category, title, summary, created_at, updated_at)
		  VALUES (2001, '2026-09-12', '10:00', '11:00', 36000, 39600, 'Work', 'Anonymous valid card', '', 0, 0),
		         (2002, '2026-09-12', '10:00', '08:00', 36000, 28800, 'Work', 'Anonymous inverted time', '', 0, 0),
		         (2003, '2026-09-12', '10:00', '15:00', 36000, 54000, 'Work', 'Anonymous duration too long', '', 0, 0)`,
		`PRAGMA user_version = 27`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}
