package app

import (
	"context"
	"encoding/json"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Jwz-git/Daygo/internal/platform"
	"github.com/Jwz-git/Daygo/internal/platform/fake"
)

type stalledWarningCapture struct {
	fake    *fake.Capture
	entered chan struct{}
	release chan struct{}
}

func (c *stalledWarningCapture) Capture(ctx context.Context, req platform.CaptureRequest) (platform.CaptureResult, error) {
	c.entered <- struct{}{}
	select {
	case <-ctx.Done():
		return platform.CaptureResult{}, ctx.Err()
	case <-c.release:
		return c.fake.Capture(ctx, req)
	}
}

func TestRecordingWarningBindingAndNativePresentation(t *testing.T) {
	store := openTestStore(t, t.TempDir(), true)
	synctest.Test(t, func(t *testing.T) {
		b := NewBackend(fake.NewSystem(), store)
		capture := &stalledWarningCapture{fake: fake.NewCapture(), entered: make(chan struct{}, 1), release: make(chan struct{})}
		b.setCapture(capture)
		emitter := &recordingEmitter{}
		b.setEventEmitter(emitter)
		b.setStatusUpdater(func(platform.StatusItemState) error { return nil })

		if err := b.SetRecording(true); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = b.SetRecording(false) }()
		<-capture.entered
		anchor := time.Now().Unix()
		time.Sleep(51 * time.Second)
		synctest.Wait()
		state, err := b.GetRecordingState()
		if err != nil || state.Warning == nil || state.Warning.Kind != "no_frames" || state.Warning.SinceTs != anchor {
			t.Fatalf("recording warning = %+v, error = %v, want no_frames since %d", state.Warning, err, anchor)
		}
		if state.State != RecordingStateCapturing || state.Reason != nil || state.LastFrameAtTs != nil {
			t.Fatalf("warning changed recording state: %+v", state)
		}
		wantJSON, err := json.Marshal(state.Warning)
		if err != nil {
			t.Fatal(err)
		}
		var warnings []string
		for _, event := range emitter.events {
			if event.name == EventRecordingWarning {
				data, err := json.Marshal(event.payload)
				if err != nil {
					t.Fatal(err)
				}
				warnings = append(warnings, string(data))
			}
		}
		if len(warnings) != 1 || warnings[0] != string(wantJSON) {
			t.Fatalf("warning events = %q, want one %s", warnings, wantJSON)
		}
		labels := b.statusLabels.get()
		if got := b.paintedStatus; got == nil || got.Title != labels.TitleError || got.Icon != platform.StatusIconWarning {
			t.Fatalf("native warning presentation = %+v", got)
		}

		capture.release <- struct{}{}
		synctest.Wait()
		state, err = b.GetRecordingState()
		if err != nil || state.Warning != nil || state.LastFrameAtTs == nil {
			t.Fatalf("recovery state = %+v, error = %v", state, err)
		}
		if got := b.paintedStatus; got == nil || got.Title != labels.TitleRecording || got.Icon != platform.StatusIconActive {
			t.Fatalf("native recovery presentation = %+v", got)
		}
		if got := emitter.count(EventRecordingWarning); got != 1 {
			t.Fatalf("warning events after recovery = %d, want only the first", got)
		}
		frameEvent, ok := emitter.events[len(emitter.events)-1].payload.(map[string]any)
		if !ok || frameEvent["lastFrameAtTs"] != *state.LastFrameAtTs {
			t.Fatalf("recovery frame event = %+v", emitter.events[len(emitter.events)-1])
		}
	})
}

// The recorder only learns about user presence if the host hands it the System
// capability, so check the stored frame rather than the recorder in isolation.
func TestRecordingStoresSystemInputIdle(t *testing.T) {
	store := openTestStore(t, t.TempDir(), true)
	system := fake.NewSystem()
	system.SetInputIdle(platform.InputIdle{Duration: 754 * time.Second})
	b := NewBackend(system, store)
	b.setCapture(fake.NewCapture())
	b.setEventEmitter(&recordingEmitter{})
	b.setStatusUpdater(func(platform.StatusItemState) error { return nil })
	started := time.Now()
	if err := b.SetRecording(true); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = b.SetRecording(false) }()
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		frames, err := store.Analysis().UnbatchedFrames(t.Context(), started.Add(-time.Minute), started.Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		if len(frames) > 0 {
			if got := frames[0].IdleSeconds; got == nil || *got != 754 {
				t.Fatalf("stored idle seconds = %v, want 754", got)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("no frame committed")
		}
	}
}
