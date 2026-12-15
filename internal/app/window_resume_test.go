package app

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/Jwz-git/Daygo/internal/platform"
	"github.com/Jwz-git/Daygo/internal/platform/fake"
	"github.com/Jwz-git/Daygo/internal/recorder"
)

func TestWindowsReleaseRequiresHiddenWindowAndWorkingTray(t *testing.T) {
	b := NewBackend(fake.NewSystem(), nil)
	b.setWindowHidden(true)
	if b.canReleaseWindow("windows") {
		t.Fatal("released without a tray")
	}
	b.setStatusUpdater(func(platform.StatusItemState) error { return errors.New("unavailable") })
	b.updateStatus(recorder.StateIdle)
	if b.canReleaseWindow("windows") {
		t.Fatal("failed tray is not a recovery path")
	}
	b.setStatusUpdater(func(platform.StatusItemState) error { return nil })
	b.updateStatus(recorder.StateIdle)
	if !b.canReleaseWindow("windows") || b.canReleaseWindow("linux") {
		t.Fatal("hidden release on wrong host")
	}
	b.setWindowHidden(false)
	if b.canReleaseWindow("windows") {
		t.Fatal("released visible window")
	}
}

func TestResidentReleaseRequiresCurrentRequestAndRestorableState(t *testing.T) {
	var release windowRelease
	snapshot := WindowResumeDTO{Route: "timeline", Day: "2026-11-23", CardID: 7,
		Player: &WindowPlayerDTO{Progress: 32.5, Rate: 60, Started: true, Playing: true, Expanded: true}}
	first := release.begin()
	if release.accept(first, snapshot) {
		t.Fatal("accepted before requesting snapshot")
	}
	release.cancel()
	if release.request(first) {
		t.Fatal("timer survived reopen")
	}
	second := release.begin()
	if second == first || !release.request(second) {
		t.Fatal("missing fresh request")
	}
	if release.accept(first, snapshot) {
		t.Fatal("accepted stale reply")
	}
	bad := snapshot
	bad.Day = "2026-02-31"
	if release.accept(second, bad) {
		t.Fatal("accepted malformed reply")
	}
	if !release.accept(second, snapshot) || release.accept(second, snapshot) {
		t.Fatal("reply must be accepted once")
	}
	third := release.begin()
	release.request(third)
	release.cancel()
	if release.accept(third, snapshot) {
		t.Fatal("late reply closed a reopened window")
	}
}

func TestSettingsWindowResumeOnlyAllowsMacSection(t *testing.T) {
	for _, section := range []string{"general", "recording", "providers", "storage", "agentAccess"} {
		s := WindowResumeDTO{Route: "settings", SettingsSection: section}
		if !s.valid("darwin") || s.valid("windows") || s.valid("linux") {
			t.Fatalf("unexpected host for settings section %q", section)
		}
	}
	for _, s := range []WindowResumeDTO{
		{Route: "settings"},
		{Route: "settings", SettingsSection: "providers?extra=1"},
		{Route: "settings", SettingsSection: "storage", Day: "2026-12-01"},
		{Route: "settings", SettingsSection: "general", CardID: 1},
		{Route: "settings", SettingsSection: "general", Player: &WindowPlayerDTO{Rate: 20}},
		{Route: "timeline", SettingsSection: "recording"},
		{Route: "weekly", SettingsSection: "storage"},
		{Route: "unknown", SettingsSection: "general"},
	} {
		if s.valid("darwin") {
			t.Fatalf("accepted unsupported snapshot %+v", s)
		}
	}
}

func TestWindowReleaseHoldAcceptsOnlyClosedReasonsForThePendingRequest(t *testing.T) {
	var r windowRelease
	token := r.begin()
	if r.holding(token) {
		t.Fatal("a hold was accepted before the page was asked")
	}
	if !r.request(token) || !r.holding(token) || r.holding(token+1) || r.holding(0) {
		t.Fatal("hold must match exactly the requested token")
	}
	r.cancel()
	if r.holding(token) {
		t.Fatal("hold accepted after the window reopened")
	}

	b := &Backend{clock: fixedClock{now: time.Unix(1_765_000_000, 0)}}
	var got []string
	b.holdWindowRelease = func(token int, reason string) {
		got = append(got, reason)
		b.setWindowReleaseHold(reason)
	}
	for _, reason := range []string{"", "Editing", "route ", "chat", "startup", "action", "route", "view",
		"retained", "dialog", "alert", "busy", "editing"} {
		b.ReportWindowReleaseHold(1, reason)
	}
	want := []string{"startup", "action", "route", "view", "retained", "dialog", "alert", "busy", "editing"}
	if !slices.Equal(got, want) {
		t.Fatalf("forwarded reasons = %v, want %v", got, want)
	}
	hold := b.currentWindowReleaseHold()
	if hold == nil || hold.Reason != "editing" || hold.AtTs != 1_765_000_000 {
		t.Fatalf("hold = %+v", hold)
	}
	hold.Reason = "mutated"
	if b.currentWindowReleaseHold().Reason != "editing" {
		t.Fatal("diagnostics returned a shared hold value")
	}
	b.windowReleaseHold.Store(nil)
	if b.currentWindowReleaseHold() != nil {
		t.Fatal("a completed release must clear the hold")
	}
	(&Backend{}).ReportWindowReleaseHold(1, "editing") // Hosts without a window ignore it.
}
