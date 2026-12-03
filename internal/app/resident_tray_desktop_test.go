//go:build daygo_desktop

package app

import (
	"testing"

	"github.com/Jwz-git/Daygo/internal/platform"
)

func TestResidentTrayLocaleUpdateKeepsRecoveryItems(t *testing.T) {
	menu := newResidentTrayMenu(func() {}, func() {})
	open, quit := menu.open, menu.quit
	for _, labels := range []platform.StatusItemState{
		{OpenLabel: "打开 Daygo", QuitLabel: "停止录制并退出 Daygo"},
		{OpenLabel: "Open Daygo", QuitLabel: "Stop recording and quit Daygo"},
	} {
		menu.update(labels)
		if menu.menu.FindByLabel(labels.OpenLabel) != open || menu.menu.FindByLabel(labels.QuitLabel) != quit {
			t.Fatal("locale update must retain the original recovery and safe-quit menu items")
		}
	}
	if menu.menu.FindByLabel("打开 Daygo") != nil {
		t.Fatal("stale locale entry remains in the menu")
	}
}
