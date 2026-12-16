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
			return (goos == "darwin" || goos == "windows") && s.Day == "" && s.CardID == 0 && s.Player == nil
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

// dropWindowCaches runs when the host requests WebView closure. Thumbnails and favicons are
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
	sequence         int
	active           int
	requested        bool
	lastHoldSequence int
}

func (r *windowRelease) begin() int {
	r.sequence++
	r.active = r.sequence
	r.lastHoldSequence = 0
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

// holding reports whether token names the request the page is answering.
func (r *windowRelease) holding(token int) bool {
	return r.requested && token != 0 && token == r.active
}

// Wails calls can reach the app thread in a different order from the page.
// Only the newest report for the pending token may replace the diagnostic.
func (r *windowRelease) recordHold(b *Backend, token int, reason string, sequence int) {
	if !r.holding(token) || sequence <= r.lastHoldSequence {
		return
	}
	r.lastHoldSequence = sequence
	b.setWindowReleaseHold(reason)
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

// WindowReleaseHoldDTO is the latest reason a hidden page kept its window.
// Reason is a closed status word; no route, text or card crosses here.
type WindowReleaseHoldDTO struct {
	Reason string `json:"reason"`
	AtTs   int64  `json:"atTs"`
}

// Kept in sync with WINDOW_HOLD_REASONS in frontend/src/lib/windowResume.ts.
var windowHoldReasons = map[string]bool{
	"startup": true, "action": true, "route": true, "view": true, "retained": true,
	"dialog": true, "alert": true, "busy": true, "editing": true,
}

// ReportWindowReleaseHold records why the page could not answer a pending
// release yet. It is diagnostic only and never changes the release decision.
func (b *Backend) ReportWindowReleaseHold(token int, reason string, sequence int) {
	if sequence > 0 && uint64(sequence) <= 1<<53-1 && windowHoldReasons[reason] && b.holdWindowRelease != nil {
		b.holdWindowRelease(token, reason, sequence)
	}
}

func (b *Backend) finishWindowRelease() {
	b.windowReleaseHold.Store(nil)
	b.dropWindowCaches()
}

// The value survives reopening the window so diagnostics can show it; a
// completed release clears it.
func (b *Backend) setWindowReleaseHold(reason string) {
	b.windowReleaseHold.Store(&WindowReleaseHoldDTO{Reason: reason, AtTs: b.nowUnix()})
}
func (b *Backend) nowUnix() int64 {
	if b.clock == nil {
		return time.Now().Unix()
	}
	return b.clock.Now().Unix()
}
func (b *Backend) currentWindowReleaseHold() *WindowReleaseHoldDTO {
	if hold := b.windowReleaseHold.Load(); hold != nil {
		copy := *hold
		return &copy
	}
	return nil
}

func (b *Backend) TakeWindowResumeState() *WindowResumeDTO {
	return b.windowResume.Swap(nil)
}
