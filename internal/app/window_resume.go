package app

import (
	"runtime"
	"time"
)

// No editor text, media bytes, secrets or route URLs cross a window release.
type WindowPlayerDTO struct {
	Progress float64 `json:"progress"`
	Rate     int     `json:"rate"`
	Started  bool    `json:"started"`
	Playing  bool    `json:"playing"`
	Expanded bool    `json:"expanded"`
}
type WindowResumeDTO struct {
	Route           string           `json:"route"`
	SettingsSection string           `json:"settingsSection,omitempty"`
	Day             string           `json:"day"`
	CardID          int64            `json:"cardId"`
	Player          *WindowPlayerDTO `json:"player"`
}

func (s WindowResumeDTO) valid(goos string) bool {
	if s.Route == "settings" {
		switch s.SettingsSection {
		case "general", "recording", "providers", "storage", "agentAccess":
			return goos == "darwin" && s.Day == "" && s.CardID == 0 && s.Player == nil
		default:
			return false
		}
	}
	if s.SettingsSection != "" || (s.Route != "timeline" && s.Route != "daily" && s.Route != "weekly") {
		return false
	}
	if s.Route != "timeline" && (s.CardID != 0 || s.Player != nil) {
		return false
	}
	if s.Day != "" {
		if _, err := time.Parse(time.DateOnly, s.Day); err != nil {
			return false
		}
	}
	if s.CardID < 0 || s.CardID > 1<<53-1 {
		return false
	}
	p := s.Player
	return p == nil || (s.CardID > 0 && p.Progress >= 0 && p.Progress <= 100 &&
		(p.Rate == 20 || p.Rate == 40 || p.Rate == 60 || p.Rate == 120) && (!p.Playing || p.Started))
}

// On Windows only the notification area can restore a released window.
// A failed status update clears paintedStatus until the tray is installed again.
func (b *Backend) canReleaseWindow(goos string) bool {
	if b.GetUIVisibility().Visible {
		return false
	}
	switch goos {
	case "darwin":
		return true
	case "windows":
		b.statusPaintMu.Lock()
		defer b.statusPaintMu.Unlock()
		return b.paintedStatus != nil
	default:
		return false
	}
}

// dropWindowCaches runs after the WebView closes. Thumbnails and favicons are
// only served to that page; a reopened page refills them on demand.
func (b *Backend) dropWindowCaches() {
	if b.frameDecoder != nil {
		b.frameDecoder.purge()
	}
	if b.favicons != nil {
		b.favicons.DropMemoryCache()
	}
}

// windowRelease is owned by the desktop main thread. A fresh token binds the
// frontend's positive acknowledgement to one hidden interval.
type windowRelease struct {
	sequence  int
	active    int
	requested bool
}

func (r *windowRelease) begin() int {
	r.sequence++
	r.active = r.sequence
	r.requested = false
	return r.active
}
func (r *windowRelease) cancel() { r.active = 0; r.requested = false }
func (r *windowRelease) request(token int) bool {
	if token == 0 || token != r.active {
		return false
	}
	r.requested = true
	return true
}
func (r *windowRelease) accept(token int, s WindowResumeDTO) bool {
	if !r.requested || token != r.active || !s.valid(runtime.GOOS) {
		return false
	}
	r.cancel()
	return true
}

// ConfirmWindowRelease is ignored by hosts without a pending release.
func (b *Backend) ConfirmWindowRelease(token int, state WindowResumeDTO) {
	if b.confirmWindowRelease != nil {
		b.confirmWindowRelease(token, state)
	}
}
func (b *Backend) TakeWindowResumeState() *WindowResumeDTO {
	return b.windowResume.Swap(nil)
}
