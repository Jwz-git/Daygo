package linux

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func fixture(t *testing.T, root, name, body string) string {
	t.Helper()
	path := filepath.Join(root, "applications", name)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("[Desktop Entry]\n"+body), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
func TestApplicationsPrecedenceVisibilityAndLocalization(t *testing.T) {
	user, system := t.TempDir(), t.TempDir()
	t.Setenv("XDG_DATA_HOME", user)
	t.Setenv("XDG_DATA_DIRS", system)
	t.Setenv("XDG_CURRENT_DESKTOP", "ubuntu:GNOME")
	fixture(t, system, "editor.desktop", "Type=Application\nName=System\nExec=editor\n")
	fixture(t, user, "editor.desktop", "Type=Application\nName=Editor\nName[zh_CN]=编辑器\nExec=editor\n")
	fixture(t, system, "deleted.desktop", "Type=Application\nName=Deleted\nExec=deleted\n")
	fixture(t, user, "deleted.desktop", "Hidden=true\n")
	fixture(t, system, "hidden.desktop", "Type=Application\nName=Hidden\nExec=hidden\nNoDisplay=true\n")
	fixture(t, system, "kde.desktop", "Type=Application\nName=KDE\nExec=kde\nOnlyShowIn=KDE;\n")
	fixture(t, system, "missing.desktop", "Type=Application\nName=Missing\nExec=missing\nTryExec=/nonexistent/daygo-test\n")
	fixture(t, system, "vendor/dbus.desktop", "Type=Application\nName=DBus\nDBusActivatable=true\nOnlyShowIn=GNOME;\n[Desktop Action Extra]\nName=Wrong\n")
	inspector := NewApplicationInspector()
	apps, err := inspector.InstalledApplications(context.Background(), "zh-CN")
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, app := range apps {
		names[app.ID] = app.Name
	}
	if !reflect.DeepEqual(names, map[string]string{"editor.desktop": "编辑器", "vendor-dbus.desktop": "DBus"}) {
		t.Fatalf("apps = %#v", apps)
	}
	got, err := inspector.DescribeApplications(context.Background(), []string{"editor.desktop", "unknown", "deleted.desktop"})
	if err != nil || len(got) != 3 || got[0].Name == "" || got[1].ID != "unknown" || got[1].Name != "" || got[2].Name != "" {
		t.Fatalf("describe = %#v, %v", got, err)
	}
	path := filepath.Join(system, "applications", "vendor", "dbus.desktop")
	picked, err := inspector.InspectApplication(context.Background(), path)
	if err != nil || picked.ID != "vendor-dbus.desktop" {
		t.Fatalf("inspect = %#v, %v", picked, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := inspector.InstalledApplications(ctx, "en"); err != context.Canceled {
		t.Fatalf("cancel = %v", err)
	}
}
func TestLocaleFallback(t *testing.T) {
	fields := map[string]string{"Name": "Default", "Name[zh_TW]": "繁體", "Name[pt]": "Português", "Name[sr@latin]": "Latin"}
	for locale, want := range map[string]string{"zh-Hant": "繁體", "pt-BR": "Português", "sr_RS.UTF-8@latin": "Latin", "en": "Default"} {
		if got := localizedName(fields, locale); got != want {
			t.Errorf("%s = %q, want %q", locale, got, want)
		}
	}
}

func TestRealDesktopCatalog(t *testing.T) {
	if os.Getenv("DAYGO_APPLICATIONS_TEST") != "1" {
		t.Skip("opt in to host desktop catalog")
	}
	inspector := NewApplicationInspector()
	apps, err := inspector.InstalledApplications(context.Background(), "zh-CN")
	if err != nil || len(apps) == 0 {
		t.Fatalf("catalog count = %d, error = %v", len(apps), err)
	}
	ids := make([]string, len(apps))
	for i, app := range apps {
		ids[i] = app.ID
	}
	identities, err := inspector.DescribeApplications(context.Background(), ids)
	if err != nil || len(identities) != len(apps) {
		t.Fatalf("describe count = %d, error = %v", len(identities), err)
	}
	for i, identity := range identities {
		if identity.ID != ids[i] || identity.Name == "" {
			t.Fatal("catalog identity did not round trip")
		}
	}
	t.Logf("enumerated and resolved %d desktop applications (names not logged)", len(apps))
}

func TestExportedDesktopSymlinkAndUnregisteredPicker(t *testing.T) {
	user, exported := t.TempDir(), t.TempDir()
	t.Setenv("XDG_DATA_HOME", user)
	t.Setenv("XDG_DATA_DIRS", exported+":"+exported)
	source := fixture(t, t.TempDir(), "source.desktop", "Type=Application\nName=Exported\nExec=must-not-run\n")
	applications := filepath.Join(exported, "applications")
	if err := os.MkdirAll(applications, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(source, filepath.Join(applications, "org.example.App.desktop")); err != nil {
		t.Fatal(err)
	}
	inspector := NewApplicationInspector()
	apps, err := inspector.InstalledApplications(context.Background(), "en")
	if err != nil || len(apps) != 1 || apps[0].ID != "org.example.App.desktop" {
		t.Fatalf("export = %#v, %v", apps, err)
	}
	if _, err := inspector.InspectApplication(context.Background(), source); err == nil {
		t.Fatal("unregistered path accepted")
	}
}
