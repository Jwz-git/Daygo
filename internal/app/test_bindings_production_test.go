//go:build production && !daygo_test_tools

package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Jwz-git/Daygo/internal/app/apperr"
	"github.com/Jwz-git/Daygo/internal/platform"
	"github.com/Jwz-git/Daygo/internal/platform/fake"
)

// A production build ships without the test page, but the frontend flag only
// hides the page: the Go methods stay registered and callable from the
// WebView. They must refuse before doing anything — no capture written, no
// history cleared, no folder opened, no system events handed out.
func TestTestOnlyBindingsRefuseInProductionBuilds(t *testing.T) {
	dir := t.TempDir()
	backend := newBackend(systemClock{}, nil, nil, true, true)
	backend.setCapture(fake.NewCapture())

	_, err := backend.CaptureTest(CaptureTestRequestDTO{
		OutputDirectory: dir,
		FilenamePrefix:  "refused",
		TargetHeight:    18,
		JPEGQuality:     82,
	})
	assertAppCode(t, err, apperr.PermissionDenied)
	if entries, readErr := os.ReadDir(dir); readErr != nil || len(entries) != 0 {
		t.Fatalf("CaptureTest wrote %d entries (read error %v), want none", len(entries), readErr)
	}

	// A missing directory keeps the pre-gate code path from opening a real
	// file manager window when this fixture runs against the old code.
	assertAppCode(t, backend.OpenCaptureTestFolder(filepath.Join(dir, "missing", "frame.jpg")), apperr.PermissionDenied)
	assertAppCode(t, backend.ClearHistoryData(), apperr.PermissionDenied)

	backend.systemEventMu.Lock()
	backend.systemEventBuffer = []platform.SystemEvent{{Kind: platform.EventScreenLocked, At: time.Unix(1, 0)}}
	backend.systemEventMu.Unlock()
	if events := backend.PollSystemEvents(); len(events) != 0 {
		t.Fatalf("PollSystemEvents = %+v, want none", events)
	}
}
