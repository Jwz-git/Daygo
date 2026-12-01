package app

import (
	"os"
	"testing"
)

// Release builds stamp the version with
//
//	-ldflags "-X github.com/Jwz-git/Daygo/internal/app.appVersion=<x.y.z>"
//
// The linker silently ignores -X for a symbol that does not exist or is a
// constant, so a renamed variable or a typo in the build scripts would ship
// "0.0.0" without any build error. Run with that flag and
// DAYGO_EXPECT_APP_VERSION set, this test proves the path resolves; run
// plainly, it pins the development placeholder.
func TestCapabilitiesReportLinkerStampedVersion(t *testing.T) {
	want := os.Getenv("DAYGO_EXPECT_APP_VERSION")
	if want == "" {
		want = "0.0.0"
	}
	caps, err := newBackend(fixedClock{}, nil, nil, false, false).GetCapabilities()
	if err != nil {
		t.Fatalf("GetCapabilities: %v", err)
	}
	if caps.AppVersion != want {
		t.Fatalf("GetCapabilities().AppVersion = %q, want %q", caps.AppVersion, want)
	}
}
