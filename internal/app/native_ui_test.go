package app

import (
	"context"
	"reflect"
	"testing"

	"github.com/Jwz-git/Daygo/internal/platform"
	"github.com/Jwz-git/Daygo/internal/platform/fake"
)

type applicationMenuSinkFixture struct {
	*fake.System
	labels platform.ApplicationMenuLabels
}

func (s *applicationMenuSinkFixture) SetApplicationMenuLabels(_ context.Context, labels platform.ApplicationMenuLabels) error {
	s.labels = labels
	return nil
}

func TestApplicationMenuCopyUsesDefaultsAndForwardsLocale(t *testing.T) {
	sys := &applicationMenuSinkFixture{System: fake.NewSystem()}
	b := NewBackend(sys, nil)
	b.pushApplicationMenuCopy()
	if sys.labels.Quit != defaultNativeUiLabels().ApplicationMenu.Quit {
		t.Fatal("native app menu had no startup copy")
	}
	labels := defaultNativeUiLabels()
	labels.ApplicationMenu.Quit = "Fixture quit"
	if err := b.SetNativeUiLabels(labels); err != nil {
		t.Fatal(err)
	}
	if sys.labels != labels.ApplicationMenu {
		t.Fatal("language change was not forwarded")
	}
}

// copyCapturingUpdater records what the app pushes to an adapter that renders
// the install refusal in its own dialog. It implements the sink but not the
// install coordinator, which is the Windows shape.
type copyCapturingUpdater struct {
	*fake.Updater
	messages []string
}

func (u *copyCapturingUpdater) SetInstallRefusedMessage(message string) {
	u.messages = append(u.messages, message)
}

// coordinatedCopyUpdater is the macOS shape: the adapter coordinates the
// install and renders the refusal copy.
type coordinatedCopyUpdater struct {
	*fake.Updater
	messages   []string
	callbacked bool
}

func (u *coordinatedCopyUpdater) SetInstallCallbacks(func() bool, func() error, func()) {
	u.callbacked = true
}

func (u *coordinatedCopyUpdater) SetInstallRefusedMessage(message string) {
	u.messages = append(u.messages, message)
}

var (
	_ platform.UpdateCopySink           = (*copyCapturingUpdater)(nil)
	_ platform.UpdateCopySink           = (*coordinatedCopyUpdater)(nil)
	_ platform.UpdateInstallCoordinator = (*coordinatedCopyUpdater)(nil)
)

func TestSetNativeUiLabelsStoresBundleAndForwardsUpdateCopy(t *testing.T) {
	backend := newBackend(fixedClock{}, nil, nil, true, true)
	updater := &copyCapturingUpdater{Updater: fake.NewUpdater()}
	backend.setUpdater(updater)

	labels := NativeUiLabelsDTO{
		ApplicationPickerTitle:  "选择应用",
		ApplicationPickerFilter: "Windows 应用 (*.exe)",
		UpdateOwnerRequired:     "只有持有捕获所有权的 Daygo 实例才能安装更新。",
	}
	if err := backend.SetNativeUiLabels(labels); err != nil {
		t.Fatalf("SetNativeUiLabels: %v", err)
	}

	if got := backend.nativeLabels.get(); got != labels {
		t.Fatalf("stored labels = %#v, want %#v", got, labels)
	}
	if len(updater.messages) != 1 || updater.messages[0] != labels.UpdateOwnerRequired {
		t.Fatalf("update copy pushes = %q, want exactly [%q]", updater.messages, labels.UpdateOwnerRequired)
	}
}

// An adapter that renders its own update UI holds no locale either: the push
// must be a no-op rather than a panic or an error.
func TestSetNativeUiLabelsWithoutUpdateCopySink(t *testing.T) {
	backend := newBackend(fixedClock{}, nil, nil, true, true)
	backend.setUpdater(fake.NewUpdater())

	labels := NativeUiLabelsDTO{UpdateOwnerRequired: "只有持有捕获所有权的 Daygo 实例才能安装更新。"}
	if err := backend.SetNativeUiLabels(labels); err != nil {
		t.Fatalf("SetNativeUiLabels: %v", err)
	}
	if got := backend.nativeLabels.get(); got != labels {
		t.Fatalf("stored labels = %#v, want %#v", got, labels)
	}
}

// The refusal copy must exist before an install can be attempted, so install
// configuration seeds the adapter instead of waiting for the frontend push.
func TestConfigureUpdateInstallSeedsUpdateCopy(t *testing.T) {
	backend := newBackend(fixedClock{}, nil, nil, true, true)
	updater := &coordinatedCopyUpdater{Updater: fake.NewUpdater()}
	backend.setUpdater(updater)

	backend.configureUpdateInstall(func() {})

	if !updater.callbacked {
		t.Fatal("install callbacks were not configured on the coordinated updater")
	}
	want := defaultNativeUiLabels().UpdateOwnerRequired
	if len(updater.messages) != 1 || updater.messages[0] != want {
		t.Fatalf("update copy pushes = %q, want exactly [%q]", updater.messages, want)
	}
}

func TestApplicationPickerOptionsCarryLocalizedCopy(t *testing.T) {
	labels := NativeUiLabelsDTO{
		ApplicationPickerTitle:  "选择应用",
		ApplicationPickerFilter: "Windows 应用 (*.exe)",
	}

	windows := applicationPickerOptions("windows", labels)
	if windows.Title != labels.ApplicationPickerTitle {
		t.Fatalf("windows picker title = %q, want %q", windows.Title, labels.ApplicationPickerTitle)
	}
	if len(windows.Filters) != 1 || windows.Filters[0].DisplayName != labels.ApplicationPickerFilter || windows.Filters[0].Pattern != "*.exe" {
		t.Fatalf("windows picker filters = %#v", windows.Filters)
	}
	if windows.DefaultDirectory != "" {
		t.Fatalf("windows picker default directory = %q, want the Explorer default", windows.DefaultDirectory)
	}

	// macOS gets neither: a "*.app" allowedFileTypes filter greys out every
	// application package, and the panel renders no app-supplied title.
	darwin := applicationPickerOptions("darwin", labels)
	if darwin.Title != "" {
		t.Fatalf("darwin picker title = %q, want none", darwin.Title)
	}
	if len(darwin.Filters) != 0 {
		t.Fatalf("darwin picker filters = %#v, want none", darwin.Filters)
	}
	if darwin.DefaultDirectory != "/Applications" {
		t.Fatalf("darwin picker default directory = %q, want /Applications", darwin.DefaultDirectory)
	}
}

// These surfaces have no copy source other than this seed, so an empty field
// renders an untitled or unexplained native dialog.
func TestDefaultNativeUiLabelsArePopulated(t *testing.T) {
	labels := defaultNativeUiLabels()
	if labels.ApplicationPickerTitle == "" || labels.ApplicationPickerFilter == "" || labels.UpdateOwnerRequired == "" {
		t.Fatalf("default native labels = %#v, want every field populated", labels)
	}
	// The update driver refuses a bundle with an empty entry, and nothing else
	// would give the window copy before the updater starts.
	window := reflect.ValueOf(labels.UpdateWindow)
	for i := range window.NumField() {
		if window.Field(i).String() == "" {
			t.Fatalf("default update window copy misses %s", window.Type().Field(i).Name)
		}
	}
}

// windowDrawingUpdater is the macOS shape: the adapter draws the update window
// and records what it is told to draw.
type windowDrawingUpdater struct {
	*fake.Updater
	labels []platform.UpdateWindowLabels
	themes []string
}

func (u *windowDrawingUpdater) SetInstallCallbacks(func() bool, func() error, func()) {
	if len(u.labels) == 0 || len(u.themes) == 0 {
		panic("the updater starts here and may open its window at once")
	}
}
func (u *windowDrawingUpdater) SetUpdateWindowLabels(labels platform.UpdateWindowLabels) {
	u.labels = append(u.labels, labels)
}
func (u *windowDrawingUpdater) SetUpdateWindowTheme(theme string) { u.themes = append(u.themes, theme) }

var (
	_ platform.UpdateWindowSink         = (*windowDrawingUpdater)(nil)
	_ platform.UpdateInstallCoordinator = (*windowDrawingUpdater)(nil)
)

func TestUpdateWindowFollowsAppLanguageAndTheme(t *testing.T) {
	backend, _ := backendWithStore(t)
	dark, light := "dark", "light"
	if _, err := backend.UpdateSettings(SettingsPatchDTO{Theme: &dark}); err != nil {
		t.Fatal(err)
	}
	updater := &windowDrawingUpdater{Updater: fake.NewUpdater()}
	backend.setUpdater(updater)

	// The saved theme and complete copy arrive before the updater starts.
	backend.configureUpdateInstall(func() {})
	defaults := defaultNativeUiLabels().UpdateWindow
	if len(updater.labels) != 1 || updater.labels[0] != defaults {
		t.Fatalf("startup copy = %#v, want the defaults", updater.labels)
	}
	if !reflect.DeepEqual(updater.themes, []string{"dark"}) {
		t.Fatalf("startup themes = %q, want the saved one", updater.themes)
	}

	labels := defaultNativeUiLabels()
	labels.UpdateWindow.Later = "Fixture later"
	if err := backend.SetNativeUiLabels(labels); err != nil {
		t.Fatal(err)
	}
	if got := updater.labels[len(updater.labels)-1]; got != labels.UpdateWindow {
		t.Fatalf("language change pushed %#v", got)
	}
	// A bundle without the window copy must not blank it.
	if err := backend.SetNativeUiLabels(NativeUiLabelsDTO{}); err != nil {
		t.Fatal(err)
	}
	if got := updater.labels[len(updater.labels)-1]; got != defaults {
		t.Fatalf("missing copy pushed %#v, want the defaults", got)
	}

	if _, err := backend.UpdateSettings(SettingsPatchDTO{Theme: &light}); err != nil {
		t.Fatal(err)
	}
	showDock := false
	if _, err := backend.UpdateSettings(SettingsPatchDTO{ShowDockIcon: &showDock}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(updater.themes, []string{"dark", "light"}) {
		t.Fatalf("themes = %q, want one push per theme change", updater.themes)
	}
}
