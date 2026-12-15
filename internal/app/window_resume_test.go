package app

import (
	"errors"
	"testing"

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
