package recorder

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Jwz-git/Daygo/internal/platform"
	"github.com/Jwz-git/Daygo/internal/platform/fake"
	"github.com/Jwz-git/Daygo/internal/settings"
)

type watchdogCapture struct {
	fake    *fake.Capture
	entered chan struct{}
	release chan struct{}
}

func (c *watchdogCapture) Capture(ctx context.Context, req platform.CaptureRequest) (platform.CaptureResult, error) {
	c.entered <- struct{}{}
	select {
	case <-ctx.Done():
		return platform.CaptureResult{}, ctx.Err()
	case <-c.release:
		return c.fake.Capture(ctx, req)
	}
}

func newWatchdogRecorder(t *testing.T) (*Recorder, *watchdogCapture, <-chan Warning) {
	t.Helper()
	c := &watchdogCapture{fake: fake.NewCapture(), entered: make(chan struct{}, 1), release: make(chan struct{})}
	events := make(chan Warning, 16)
	r, err := New(Config{
		Capture: c, Store: &testStore{}, Directory: t.TempDir(),
		Settings: settings.Snapshot{CaptureIntervalSeconds: 10, CaptureHeightPixels: 18},
		OnEvent: func(e Event) {
			if e.Warning != nil {
				events <- *e.Warning
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return r, c, events
}

func assertWatchdog(t *testing.T, r *Recorder, events <-chan Warning, anchor time.Time, wantEvent bool) {
	t.Helper()
	synctest.Wait()
	_, warning := r.StateAndWarning()
	if anchor.IsZero() {
		if warning != nil {
			t.Fatalf("unexpected warning %+v", warning)
		}
	} else if warning == nil || warning.Kind != "no_frames" || !warning.Since.Equal(anchor) {
		t.Fatalf("warning = %+v, want no_frames since %s", warning, anchor)
	}
	select {
	case event := <-events:
		if !wantEvent || warning == nil || event != *warning {
			t.Fatalf("unexpected warning event %+v, warning = %+v", event, warning)
		}
	default:
		if wantEvent {
			t.Fatal("missing warning event")
		}
	}
}

func TestWatchdogWarnsDuringBlockedCaptureAndRecovers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r, c, events := newWatchdogRecorder(t)
		start := time.Now()
		if err := r.Start(context.Background()); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = r.Stop() }()
		<-c.entered
		time.Sleep(50 * time.Second)
		assertWatchdog(t, r, events, time.Time{}, false)
		time.Sleep(time.Second)
		assertWatchdog(t, r, events, start, true)
		time.Sleep(15 * time.Second)
		assertWatchdog(t, r, events, start, false)

		commit := time.Now()
		c.release <- struct{}{}
		assertWatchdog(t, r, events, time.Time{}, false)
		if r.LastFrameAt() == nil {
			t.Fatal("released capture did not commit")
		}
		<-c.entered
		time.Sleep(time.Until(commit.Add(50 * time.Second)))
		assertWatchdog(t, r, events, time.Time{}, false)
		time.Sleep(time.Second)
		assertWatchdog(t, r, events, commit, true)

		// The fake's second call only returns on cancellation. A successful
		// Stop joins both workers; synctest also requires every worker to exit.
		if err := r.Stop(); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Minute)
		assertWatchdog(t, r, events, time.Time{}, false)
		if r.State() != StateIdle {
			t.Fatalf("state after stop = %s", r.State())
		}
	})
}

func TestWatchdogRestartsAnchorAfterPause(t *testing.T) {
	tests := []struct {
		name   string
		pause  func(*Recorder) error
		resume func(*Recorder)
	}{
		{
			name:   "timed user pause",
			pause:  func(r *Recorder) error { return r.Pause(2 * time.Minute) },
			resume: func(*Recorder) { time.Sleep(time.Minute) },
		},
		{
			name: "sleep and wake",
			pause: func(r *Recorder) error {
				r.HandleSystemEvent(platform.SystemEvent{Kind: platform.EventSleep})
				return nil
			},
			resume: func(r *Recorder) {
				r.HandleSystemEvent(platform.SystemEvent{Kind: platform.EventWake})
				time.Sleep(5 * time.Second)
			},
		},
		{
			name: "lock and unlock",
			pause: func(r *Recorder) error {
				r.HandleSystemEvent(platform.SystemEvent{Kind: platform.EventScreenLocked})
				return nil
			},
			resume: func(r *Recorder) {
				r.HandleSystemEvent(platform.SystemEvent{Kind: platform.EventScreenUnlocked})
				time.Sleep(500 * time.Millisecond)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				r, c, events := newWatchdogRecorder(t)
				if err := r.Start(context.Background()); err != nil {
					t.Fatal(err)
				}
				defer func() { _ = r.Stop() }()
				<-c.entered
				c.release <- struct{}{}
				synctest.Wait()
				if err := tt.pause(r); err != nil {
					t.Fatal(err)
				}
				time.Sleep(time.Minute)
				assertWatchdog(t, r, events, time.Time{}, false)
				if r.State() != StatePaused {
					t.Fatalf("expected paused before resume, state = %s", r.State())
				}
				tt.resume(r)
				resumed := time.Now()
				assertWatchdog(t, r, events, time.Time{}, false)
				if r.State() != StateCapturing {
					t.Fatalf("expected capturing after resume, state = %s", r.State())
				}
				time.Sleep(51 * time.Second)
				assertWatchdog(t, r, events, resumed, true)
			})
		})
	}
}

func TestWatchdogRechecksCaptureInterval(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r, c, events := newWatchdogRecorder(t)
		start := time.Now()
		if err := r.Start(context.Background()); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = r.Stop() }()
		<-c.entered
		time.Sleep(25 * time.Second)
		assertWatchdog(t, r, events, time.Time{}, false)

		r.UpdateSettings(settings.Snapshot{CaptureIntervalSeconds: 5, CaptureHeightPixels: 18})
		time.Sleep(time.Second)
		assertWatchdog(t, r, events, start, true)

		r.UpdateSettings(settings.Snapshot{CaptureIntervalSeconds: 10, CaptureHeightPixels: 18})
		time.Sleep(time.Second)
		assertWatchdog(t, r, events, time.Time{}, false)
	})
}
