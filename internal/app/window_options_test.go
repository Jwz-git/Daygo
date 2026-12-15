//go:build daygo_desktop

package app

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/Jwz-git/Daygo/build"
)

func TestDesktopApplicationIcon(t *testing.T) {
	contents := filepath.Join(t.TempDir(), "Fixture App.app", "Contents")
	exe := filepath.Join(contents, "MacOS", "Fixture")
	icon := filepath.Join(contents, "Resources", "iconfile.icns")
	if err := os.MkdirAll(filepath.Dir(icon), 0o755); err != nil {
		t.Fatal(err)
	}
	checkEmbedded := func(goos, path string) {
		t.Helper()
		if got := desktopApplicationIcon(goos, path); len(got) == 0 || !bytes.Equal(got, build.AppIcon) {
			t.Fatalf("%s: missing embedded fallback", goos)
		}
	}
	checkEmbedded("darwin", "")
	checkEmbedded("darwin", exe)
	if err := os.WriteFile(icon, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	checkEmbedded("darwin", exe)
	if err := os.WriteFile(icon, []byte("icns-fixture"), 0o600); err != nil {
		t.Fatal(err)
	}
	if desktopApplicationIcon("darwin", exe) != nil {
		t.Fatal("a packaged macOS application must not override its bundle icon")
	}
	checkEmbedded("darwin", filepath.Join(contents, "bin", "Fixture"))
	checkEmbedded("windows", exe)
	checkEmbedded("linux", exe)
}

func TestPlatformWindowChrome(t *testing.T) {
	for _, goos := range []string{"darwin", "linux", "windows"} {
		opts := desktopWindowOptions(goos)
		if opts.Frameless != (goos == "windows") {
			t.Errorf("%s: unexpected frameless setting: %v", goos, opts.Frameless)
		}
		if goos == "windows" && opts.Windows.DisableFramelessWindowDecorations {
			t.Error("Windows custom title bar must retain native resize decorations")
		}
	}
}
