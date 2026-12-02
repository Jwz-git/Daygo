package recorder

import (
	"context"
	"log"
	"time"
)

const warningNoFrames = "no_frames"

type Warning struct {
	Kind  string
	Since time.Time
}

// StateAndWarning snapshots lifecycle and health together. A returned warning
// is a copy, so callers cannot modify the recorder's state.
func (r *Recorder) StateAndWarning() (State, *Warning) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.warning == nil {
		return r.state, nil
	}
	warning := *r.warning
	return r.state, &warning
}

func (r *Recorder) enterCapturingLocked() {
	r.state = StateCapturing
	r.watchdogAnchor = r.cfg.Clock.Now()
}

func (r *Recorder) clearWarningLocked() bool {
	if r.warning == nil {
		return false
	}
	log.Printf("recorder: warning cleared kind=%s sinceTs=%d", r.warning.Kind, r.warning.Since.Unix())
	r.warning = nil
	return true
}

// watchCapture is joined by run on every exit. Its timer and state inspection
// are independent of captureMu, which may be held by a stalled adapter.
func (r *Recorder) watchCapture(ctx context.Context, done chan<- struct{}) {
	defer close(done)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.checkCaptureHealth(ctx)
		}
	}
}

func (r *Recorder) checkCaptureHealth(ctx context.Context) {
	// Serialize delivery with state and frame events. A concurrent recovery
	// may clear the warning, but its notification must reach listeners last.
	r.eventMu.Lock()
	defer r.eventMu.Unlock()
	r.mu.Lock()
	if r.state != StateCapturing || ctx.Err() != nil {
		r.mu.Unlock()
		return
	}
	now := r.cfg.Clock.Now()
	event := Event{State: r.state, At: now}
	if now.Sub(r.watchdogAnchor) <= 5*time.Duration(r.cfg.Settings.CaptureIntervalSeconds)*time.Second {
		event.WarningCleared = r.clearWarningLocked()
	} else if r.warning == nil {
		warning := Warning{Kind: warningNoFrames, Since: r.watchdogAnchor}
		r.warning = &warning
		eventWarning := warning
		event.Warning = &eventWarning
		log.Printf("recorder: warning set kind=%s sinceTs=%d", warning.Kind, warning.Since.Unix())
	}
	r.mu.Unlock()
	if r.cfg.OnEvent != nil && (event.Warning != nil || event.WarningCleared) {
		r.cfg.OnEvent(event)
	}
}
