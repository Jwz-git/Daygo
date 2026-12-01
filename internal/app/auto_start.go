package app

import (
	"context"
	"log"
	"time"

	"github.com/Jwz-git/Daygo/internal/platform"
)

// maybeAutoStartRecording starts recording at launch when three conditions
// hold: this instance owns capture, screen-recording permission is granted,
// and a routed primary provider exists (no provider means nothing to analyze,
// so recording would only burn disk — the user who configures a provider is
// the user who wants the loop to run).
//
// A manual stop is deliberately not remembered across restarts: every launch
// that meets the three conditions starts recording again. The user chose to
// keep this behavior (docs/09 AUD-04, 2026-11-30); changing it needs a new
// decision first. Quitting ends capture with the process; frames captured but
// not yet batched are picked up on the next launch within
// analysis.UnbatchedLookback. Denial or absence of any condition is a silent
// skip, never a permission prompt or an error dialog.
func (b *Backend) maybeAutoStartRecording() {
	_, owner := b.instanceOwnership()
	if !owner {
		return
	}
	if state, err := b.recordingPermission(); err != nil || state != string(platform.PermissionGranted) {
		// Unknown or missing permission: the UI's permission flow is the
		// right place to resolve it, not a startup prompt.
		return
	}
	store := b.store()
	if store == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	repo := store.Providers()
	routing, err := b.loadRouting(ctx)
	if err != nil || len(routing.Chain) == 0 {
		return
	}
	if _, err := repo.Get(ctx, routing.Chain[0].ProviderID); err != nil {
		return
	}
	if err := b.SetRecording(true); err != nil {
		log.Printf("auto-start recording: %v", err)
	}
}
