package app

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/Jwz-git/Daygo/internal/app/apperr"
	"github.com/Jwz-git/Daygo/internal/domain"
	"github.com/Jwz-git/Daygo/internal/storage"
)

func TestSearchCardsBindingReadsFromReadOnlyInstance(t *testing.T) {
	dir := t.TempDir()
	writer, _ := writerBackendWithStore(t, dir)
	seedTimelineDay(t, writer, []domain.CardShell{{
		Start: "10:00 AM", End: "10:20 AM", Category: "Writing",
		Title: "匿名计划", Summary: "Draft outline",
	}})
	readStore := openTestStore(t, dir, false)
	if readStore.Mode() != storage.ModeReadOnly {
		t.Fatalf("mode = %s, want read-only", readStore.Mode())
	}
	reader := NewBackend(nil, readStore)
	emitter := &recordingEmitter{}
	reader.setEventEmitter(emitter)
	got, err := reader.SearchCards(CardSearchRequestDTO{Query: "draft 计划", FromDay: "2026-09-12", ToDay: "2026-09-12"})
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 9, 12, 10, 0, 0, 0, readStore.Location())
	wantJSON := fmt.Sprintf(`{"items":[{"cardId":1,"day":"2026-09-12","startTs":%d,"endTs":%d,"category":"Writing","title":"匿名计划","matchField":"summary","snippet":"Draft outline"}],"nextCursor":""}`,
		start.Unix(), start.Add(20*time.Minute).Unix())
	wire, err := json.Marshal(got)
	if err != nil || string(wire) != wantJSON {
		t.Fatalf("result = %s, error = %v, want %s", wire, err, wantJSON)
	}
	empty, err := reader.SearchCards(CardSearchRequestDTO{Query: "missing"})
	if err != nil {
		t.Fatal(err)
	}
	wire, err = json.Marshal(empty)
	if err != nil || string(wire) != `{"items":[],"nextCursor":""}` {
		t.Fatalf("empty result = %s, error = %v", wire, err)
	}
	if len(emitter.events) != 0 {
		t.Fatalf("read emitted events: %+v", emitter.events)
	}
}

func TestSearchCardsBindingMapsErrors(t *testing.T) {
	b, _ := backendWithStore(t)
	for _, req := range []CardSearchRequestDTO{
		{}, {Query: "sample", Cursor: "bad-cursor"},
		{Query: "sample", FromDay: "2026-02-30"}, {Query: "sample", Limit: 51},
	} {
		_, err := b.SearchCards(req)
		assertAppCode(t, err, apperr.InvalidArgument)
	}
	b = NewBackend(nil, nil)
	_, err := b.SearchCards(CardSearchRequestDTO{Query: "sample"})
	assertAppCode(t, err, apperr.DatabaseError)
}
