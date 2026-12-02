//go:build daygo_desktop

package app

import (
	"github.com/Jwz-git/Daygo/build"
	"github.com/Jwz-git/Daygo/internal/platform"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// residentTrayMenu keeps menu identities stable across locale changes.
// This is the Linux host's window recovery UI, not a System adapter.
type residentTrayMenu struct {
	menu *application.Menu
	open *application.MenuItem
	quit *application.MenuItem
}

func newResidentTrayMenu(show, quit func()) *residentTrayMenu {
	menu := application.NewMenu()
	openItem := menu.Add("").OnClick(func(*application.Context) { show() })
	menu.AddSeparator()
	quitItem := menu.Add("").OnClick(func(*application.Context) { quit() })
	return &residentTrayMenu{menu: menu, open: openItem, quit: quitItem}
}

func (m *residentTrayMenu) update(item platform.StatusItemState) {
	m.open.SetLabel(item.OpenLabel)
	m.quit.SetLabel(item.QuitLabel)
}

// Call before App.Run: Wails owns the tray and disposes it on shutdown.
func installResidentTray(host *application.App, initial platform.StatusItemState, show, quit func()) func(platform.StatusItemState) error {
	menu := newResidentTrayMenu(show, quit)
	menu.update(initial)
	tray := host.SystemTray.New().SetIcon(build.AppIcon).SetMenu(menu.menu).OnClick(show)
	tray.SetTooltip(initial.Tooltip)
	return func(item platform.StatusItemState) error {
		// Status can arrive from recorder/binding goroutines. Queue UI work so
		// statusPaintMu is never held while waiting for the application thread.
		application.InvokeAsync(func() {
			menu.update(item)
			tray.SetTooltip(item.Tooltip)
			tray.SetMenu(menu.menu)
		})
		return nil
	}
}
