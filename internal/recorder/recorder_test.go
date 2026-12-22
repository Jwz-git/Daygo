package recorder

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/Jwz-git/Daygo/internal/platform"
	"github.com/Jwz-git/Daygo/internal/platform/fake"
	"github.com/Jwz-git/Daygo/internal/settings"
)

type testStore struct {
	mu                     sync.Mutex
	next, commits, blocked int
	abandons               int
	relativePaths          []string
	idleSeconds            []*int
	segmentSizes           map[string]int64
}

func (s *testStore) Begin(_ context.Context, relativePath string, _ int, _ time.Time, idle *int, _, _ int, _ bool) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	s.idleSeconds = append(s.idleSeconds, idle)
	s.relativePaths = append(s.relativePaths, relativePath)
	return int64(s.next), nil
}
func (s *testStore) Commit(context.Context, int64, int64) error {
	s.mu.Lock()
	s.commits++
	s.mu.Unlock()
	return nil
}
func (s *testStore) MarkBlocked(context.Context, int64) error {
	s.mu.Lock()
	s.blocked++
	s.mu.Unlock()
	return nil
}
func (s *testStore) Abandon(context.Context, int64) error {
	s.mu.Lock()
	s.abandons++
	s.mu.Unlock()
	return nil
}
func (s *testStore) AmortizeSegment(_ context.Context, segment string, size int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.segmentSizes == nil {
		s.segmentSizes = make(map[string]int64)
	}
	s.segmentSizes[segment] = size
	return nil
}

type recordingCapture struct {
	fake    *fake.Capture
	mu      sync.Mutex
	heights []int
}

func (c *recordingCapture) Capture(ctx context.Context, req platform.CaptureRequest) (platform.CaptureResult, error) {
	c.mu.Lock()
	c.heights = append(c.heights, req.TargetHeight)
	c.mu.Unlock()
	return c.fake.Capture(ctx, req)
}

type testClock struct {
	mu  sync.Mutex
	now time.Time
}

func TestPauseMetadataPreservesUserDeadlineAcrossSystemHold(t *testing.T) {
	events := make(chan Event, 16)
	r, err := New(Config{Capture: fake.NewCapture(), Store: &testStore{}, Settings: settings.Snapshot{CaptureIntervalSeconds: 10, CaptureHeightPixels: 18}, Directory: t.TempDir(), OnEvent: func(e Event) { events <- e }})
	if err != nil {
		t.Fatal(err)
	}
	if err = r.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	waitState(t, events, StateCapturing)
	defer r.Stop()
	if err = r.Pause(15 * time.Minute); err != nil {
		t.Fatal(err)
	}
	info := r.PauseInfo()
	if !info.UserPaused || info.Until == nil || info.SystemBlocked {
		t.Fatalf("pause info=%+v", info)
	}
	original := *info.Until
	*info.Until = time.Time{}
	r.HandleSystemEvent(platform.SystemEvent{Kind: platform.EventScreenLocked})
	info = r.PauseInfo()
	if !info.SystemBlocked || info.Until == nil || !info.Until.Equal(original) {
		t.Fatalf("system hold changed deadline=%+v", info)
	}
	r.HandleSystemEvent(platform.SystemEvent{Kind: platform.EventScreenUnlocked})
	if err = r.Resume(); err != nil {
		t.Fatal(err)
	}
	if info = r.PauseInfo(); info.UserPaused || info.Until != nil {
		t.Fatalf("resume kept pause=%+v", info)
	}
}

func TestExpiredPausePublishesMetadataWhileSystemRemainsBlocked(t *testing.T) {
	events := make(chan Event, 16)
	r, err := New(Config{Capture: fake.NewCapture(), Store: &testStore{}, Settings: settings.Snapshot{CaptureIntervalSeconds: 10, CaptureHeightPixels: 18}, Directory: t.TempDir(), OnEvent: func(e Event) { events <- e }})
	if err != nil {
		t.Fatal(err)
	}
	if err = r.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	waitState(t, events, StateCapturing)
	defer r.Stop()
	if err = r.Pause(15 * time.Minute); err != nil {
		t.Fatal(err)
	}
	r.HandleSystemEvent(platform.SystemEvent{Kind: platform.EventScreenLocked})
	for len(events) > 0 {
		<-events
	}
	r.mu.Lock()
	generation := r.resumeGeneration
	r.mu.Unlock()
	r.resumeAfterUserPause(generation)
	info := r.PauseInfo()
	if info.UserPaused || info.Until != nil || !info.SystemBlocked {
		t.Fatalf("expired info=%+v", info)
	}
	select {
	case event := <-events:
		if event.State != StatePaused {
			t.Fatalf("state=%q", event.State)
		}
	default:
		t.Fatal("expired deadline was not published")
	}
}

func (c *testClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	value := c.now
	c.now = c.now.Add(time.Nanosecond)
	return value
}

func TestRecorderPauseResumeAndStop(t *testing.T) {
	dir := t.TempDir()
	store := &testStore{}
	events := make(chan Event, 16)
	r, err := New(Config{Capture: fake.NewCapture(), Store: store, Settings: settings.Snapshot{CaptureIntervalSeconds: 1, CaptureHeightPixels: 18}, Directory: dir, Clock: &testClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}, OnEvent: func(e Event) { events <- e }})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	waitState(t, events, StateCapturing)
	waitForCommit(t, store)
	if lastFrameAt := r.LastFrameAt(); lastFrameAt == nil {
		t.Fatal("LastFrameAt is nil after a committed capture")
	}
	store.mu.Lock()
	relativePath := store.relativePaths[0]
	store.mu.Unlock()
	if !platform.ValidSegmentPath(relativePath) {
		t.Fatalf("relative capture path %q is not canonical", relativePath)
	}
	if err := r.Pause(0); err != nil {
		t.Fatal(err)
	}
	waitState(t, events, StatePaused)
	if err := r.Resume(); err != nil {
		t.Fatal(err)
	}
	waitState(t, events, StateCapturing)
	if err := r.Stop(); err != nil {
		t.Fatal(err)
	}
	waitState(t, events, StateIdle)
	if got := r.LastStopCause(); got != StopRequested {
		t.Fatalf("stop cause = %q, want %q", got, StopRequested)
	}
	store.mu.Lock()
	commits := store.commits
	store.mu.Unlock()
	if commits < 1 {
		t.Fatalf("commits=%d", commits)
	}
	if _, err := os.Stat(dir + "/staging"); err != nil {
		t.Fatal(err)
	}
}
func TestStartPausedDoesNotTakeInitialFrame(t *testing.T) {
	store := &testStore{}
	events := make(chan Event, 8)
	r, err := New(Config{Capture: fake.NewCapture(), Store: store, Settings: settings.Snapshot{CaptureIntervalSeconds: 1, CaptureHeightPixels: 18}, Directory: t.TempDir(), OnEvent: func(e Event) { events <- e }})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.StartPaused(context.Background(), 0); err != nil {
		t.Fatal(err)
	}
	defer r.Stop()
	waitState(t, events, StatePaused)
	store.mu.Lock()
	commits := store.commits
	store.mu.Unlock()
	if commits != 0 {
		t.Fatalf("paused start captured %d frames", commits)
	}
	if err := r.Resume(); err != nil {
		t.Fatal(err)
	}
	waitState(t, events, StateCapturing)
	waitForCommit(t, store)
}
func TestRecorderUpdateSettingsAffectsNextCapture(t *testing.T) {
	dir := t.TempDir()
	store := &testStore{}
	capture := &recordingCapture{fake: fake.NewCapture()}
	clock := &testClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	r, err := New(Config{Capture: capture, Store: store, Settings: settings.Snapshot{CaptureIntervalSeconds: 1, CaptureHeightPixels: 1080}, Directory: dir, Clock: clock})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer r.Stop()
	deadline := time.Now().Add(3 * time.Second)
	for {
		capture.mu.Lock()
		count := len(capture.heights)
		capture.mu.Unlock()
		if count >= 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("initial capture did not run")
		}
		time.Sleep(5 * time.Millisecond)
	}
	r.UpdateSettings(settings.Snapshot{CaptureIntervalSeconds: 1, CaptureHeightPixels: 720})
	for {
		capture.mu.Lock()
		heights := append([]int(nil), capture.heights...)
		capture.mu.Unlock()
		if len(heights) >= 2 {
			if heights[1] != 720 {
				t.Fatalf("updated capture height = %d, want 720", heights[1])
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("updated capture did not run")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestRecorderWaitsForEverySystemBlockerBeforeResuming(t *testing.T) {
	dir := t.TempDir()
	store := &testStore{}
	events := make(chan Event, 16)
	r, err := New(Config{
		Capture:   fake.NewCapture(),
		Store:     store,
		Settings:  settings.Snapshot{CaptureIntervalSeconds: 1, CaptureHeightPixels: 18},
		Directory: dir,
		OnEvent:   func(event Event) { events <- event },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer r.Stop()
	waitState(t, events, StateCapturing)

	r.HandleSystemEvent(platform.SystemEvent{Kind: platform.EventSleep})
	waitState(t, events, StatePaused)
	r.HandleSystemEvent(platform.SystemEvent{Kind: platform.EventScreenLocked})
	r.HandleSystemEvent(platform.SystemEvent{Kind: platform.EventWake})
	if state := r.State(); state != StatePaused {
		t.Fatalf("state after wake while locked = %q, want paused", state)
	}
	if err := r.Resume(); err == nil {
		t.Fatal("manual resume succeeded while the screen is locked")
	}

	r.HandleSystemEvent(platform.SystemEvent{Kind: platform.EventScreenUnlocked})
	waitState(t, events, StateCapturing)
}
func waitForCommit(t *testing.T, s *testStore) {
	deadline := time.Now().Add(3 * time.Second)
	for {
		s.mu.Lock()
		n := s.commits
		s.mu.Unlock()
		if n > 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("initial capture did not commit")
		}
		time.Sleep(5 * time.Millisecond)
	}
}
func waitState(t *testing.T, ch <-chan Event, want State) {
	timer := time.NewTimer(3 * time.Second)
	defer timer.Stop()
	for {
		select {
		case e := <-ch:
			if e.Err != nil {
				t.Fatalf("state %q: %v", e.State, e.Err)
			}
			if e.State == want {
				return
			}
		case <-timer.C:
			t.Fatalf("did not observe state %q", want)
		}
	}
}

var _ platform.Capture = (*fake.Capture)(nil)

// A capture error must not stop the loop: a resident recorder survives
// transient failures (display switch, permission hiccup) and keeps capturing.
// A longer failure run must also remain recoverable without user intervention.
func TestRecorderSurvivesTransientCaptureErrors(t *testing.T) {
	dir := t.TempDir()
	store := &testStore{}
	capture := &flakyCapture{failuresLeft: 1}
	r, err := New(Config{Capture: capture, Store: store, Settings: settings.Snapshot{CaptureIntervalSeconds: 1, CaptureHeightPixels: 18}, Directory: dir, Clock: &testClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer r.Stop()
	waitForCommits(t, store, 1)
	if r.State() != StateCapturing {
		t.Fatalf("state after one transient failure = %q, want capturing", r.State())
	}
	if got := r.LastError(); got != nil {
		t.Fatalf("last error after recovery = %v, want nil", got)
	}

	// Beyond the former failure limit the loop keeps trying and recovers.
	capture.mu.Lock()
	capture.failuresLeft = 4
	capture.mu.Unlock()
	waitForCommits(t, store, 2)
	if got := r.State(); got != StateCapturing {
		t.Fatalf("state after recovery = %q, want capturing", got)
	}
	if got := r.LastError(); got != nil {
		t.Fatalf("last error after recovery = %v, want nil", got)
	}
	if got := r.LastStopCause(); got != "" {
		t.Fatalf("stop cause while capturing = %q, want empty", got)
	}
}

// waitForCommits blocks until the store has at least n commits.
func waitForCommits(t *testing.T, s *testStore, n int) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		s.mu.Lock()
		got := s.commits
		s.mu.Unlock()
		if got >= n {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("commits did not reach %d", n)
}

// flakyCapture fails its next N captures, then succeeds.
type flakyCapture struct {
	mu           sync.Mutex
	failuresLeft int
}

func (c *flakyCapture) Capture(_ context.Context, req platform.CaptureRequest) (platform.CaptureResult, error) {
	c.mu.Lock()
	fail := c.failuresLeft > 0
	if fail {
		c.failuresLeft--
	}
	c.mu.Unlock()
	if fail {
		return platform.CaptureResult{}, errors.New("transient capture failure")
	}
	img := image.NewRGBA(image.Rect(0, 0, 16, 9))
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 50}); err != nil {
		return platform.CaptureResult{}, err
	}
	if err := os.MkdirAll(filepath.Dir(req.OutputPath), 0o700); err != nil {
		return platform.CaptureResult{}, err
	}
	return platform.CaptureResult{Outcome: platform.CaptureWritten}, os.WriteFile(req.OutputPath, buf.Bytes(), 0o600)
}

func TestRecorderSegmentCaptureWithCloser(t *testing.T) {
	dir := t.TempDir()
	store := &testStore{}
	events := make(chan Event, 16)
	capture := fake.NewSegmentCapture()
	r, err := New(Config{
		Capture:   capture,
		Store:     store,
		Settings:  settings.Snapshot{CaptureIntervalSeconds: 1, CaptureHeightPixels: 18},
		Directory: dir,
		Clock:     &testClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		OnEvent:   func(e Event) { events <- e },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	waitState(t, events, StateCapturing)
	waitForCommit(t, store)

	store.mu.Lock()
	rel := store.relativePaths[0]
	store.mu.Unlock()

	if rel != "segments/fake-segment.mp4" {
		t.Fatalf("expected segment path segments/fake-segment.mp4, got %s", rel)
	}

	if err := r.Pause(0); err != nil {
		t.Fatal(err)
	}
	waitState(t, events, StatePaused)

	if err := r.Stop(); err != nil {
		t.Fatal(err)
	}
	waitState(t, events, StateIdle)
}

func TestRecorderAccountsForFinalizedRolloverSize(t *testing.T) {
	dir := t.TempDir()
	store := &testStore{}
	r, err := New(Config{
		Capture: fake.NewSegmentCapture(), Store: store, Directory: dir,
		Settings: settings.Snapshot{CaptureIntervalSeconds: 10, CaptureHeightPixels: 18},
	})
	if err != nil {
		t.Fatal(err)
	}
	const rolled = "anonymous-previous.mp4"
	r.state = StateCapturing
	r.lastSegmentPath, r.lastSegmentSize = rolled, 10
	if err := os.WriteFile(filepath.Join(dir, rolled), make([]byte, 97), 0600); err != nil {
		t.Fatal(err)
	}
	if err := r.capture(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := store.segmentSizes[rolled]; got != 97 {
		t.Fatalf("accounted %d bytes for finalized 97-byte segment", got)
	}
}

// A frame stores idle seconds only when they say something about the user being
// away. NULL ("unknown") and 0 ("just active") must stay distinct, on both the
// segment and the single-image path.
func TestRecorderStoresIdleSample(t *testing.T) {
	seconds := func(n int) *int { return &n }
	sample := func(idle platform.InputIdle, err error) func() (platform.InputIdle, error) {
		return func() (platform.InputIdle, error) { return idle, err }
	}
	for _, tc := range []struct {
		name string
		read func() (platform.InputIdle, error)
		want *int
	}{
		{"away", sample(platform.InputIdle{Duration: 754*time.Second + 900*time.Millisecond}, nil), seconds(754)},
		{"active", sample(platform.InputIdle{Duration: 300 * time.Millisecond}, nil), seconds(0)},
		{"watching video", sample(platform.InputIdle{Duration: 754 * time.Second, DisplayHeldAwake: true}, nil), nil},
		{"active during video", sample(platform.InputIdle{Duration: time.Second, DisplayHeldAwake: true}, nil), nil},
		{"query failed", sample(platform.InputIdle{Duration: 754 * time.Second}, errors.New("fixture: unavailable")), nil},
		{"negative reading", sample(platform.InputIdle{Duration: -time.Second}, nil), nil},
		{"no platform support", nil, nil},
	} {
		for _, path := range []struct {
			name    string
			capture platform.Capture
		}{{"segment", fake.NewSegmentCapture()}, {"single image", fake.NewCapture()}} {
			t.Run(tc.name+"/"+path.name, func(t *testing.T) {
				store := &testStore{}
				r, err := New(Config{
					Capture: path.capture, Store: store, Directory: t.TempDir(), InputIdle: tc.read,
					Settings: settings.Snapshot{CaptureIntervalSeconds: 10, CaptureHeightPixels: 18},
				})
				if err != nil {
					t.Fatal(err)
				}
				r.state = StateCapturing
				if err := r.capture(t.Context()); err != nil {
					t.Fatal(err)
				}
				if len(store.idleSeconds) != 1 {
					t.Fatalf("stored %d frames, want 1", len(store.idleSeconds))
				}
				got := store.idleSeconds[0]
				if (got == nil) != (tc.want == nil) || got != nil && *got != *tc.want {
					t.Fatalf("idle seconds = %v, want %v", deref(got), deref(tc.want))
				}
			})
		}
	}
}

func deref(n *int) any {
	if n == nil {
		return "NULL"
	}
	return *n
}

// flakyAccounting fails AmortizeSegment for one segment a fixed number of times.
type flakyAccounting struct {
	testStore
	segment  string
	failures int
	attempts int
}

func (s *flakyAccounting) AmortizeSegment(ctx context.Context, segment string, size int64) error {
	if segment == s.segment {
		s.mu.Lock()
		s.attempts++
		fail := s.attempts <= s.failures
		s.mu.Unlock()
		if fail {
			return errors.New("fixture: database is busy")
		}
	}
	return s.testStore.AmortizeSegment(ctx, segment, size)
}

func (s *flakyAccounting) accounted(segment string) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.segmentSizes[segment]
}

// segmentFileCapture writes the container the fake reports, so finalizing the
// active segment can stat a real file.
type segmentFileCapture struct{ *fake.SegmentCapture }

func (c segmentFileCapture) Capture(ctx context.Context, req platform.CaptureRequest) (platform.CaptureResult, error) {
	result, err := c.SegmentCapture.Capture(ctx, req)
	if err != nil {
		return result, err
	}
	file := filepath.Join(req.SegmentDirectory, filepath.FromSlash(result.SegmentPath))
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		return result, err
	}
	return result, os.WriteFile(file, make([]byte, 50), 0600)
}

// A rolled segment is already closed, so failing to account for its size is
// not a finalization failure. It must neither fail Stop nor block the next
// Start, and the segment must be accounted for as soon as storage recovers:
// until then storage keeps it protected from cleanup.
func TestRolledAccountingFailureIsRetriedWithoutBlockingRestart(t *testing.T) {
	const rolled = "anonymous-previous.mp4"
	for _, tc := range []struct {
		name                   string
		failures               int
		afterFrame, afterStop  int64
		afterRestartFirstFrame int64
	}{
		{name: "next frame", failures: 1, afterFrame: 97, afterStop: 97, afterRestartFirstFrame: 97},
		{name: "stop", failures: 2, afterFrame: 0, afterStop: 97, afterRestartFirstFrame: 97},
		{name: "after restart", failures: 3, afterFrame: 0, afterStop: 0, afterRestartFirstFrame: 97},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			store := &flakyAccounting{segment: rolled, failures: tc.failures}
			events := make(chan Event, 64)
			r, err := New(Config{
				Capture: segmentFileCapture{fake.NewSegmentCapture()}, Store: store, Directory: dir,
				Settings: settings.Snapshot{CaptureIntervalSeconds: 60, CaptureHeightPixels: 18},
				OnEvent:  func(e Event) { events <- e },
			})
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, rolled), make([]byte, 97), 0600); err != nil {
				t.Fatal(err)
			}
			waitFrame := func() {
				t.Helper()
				deadline := time.After(5 * time.Second)
				for {
					select {
					case e := <-events:
						if e.FrameAt != nil {
							return
						}
					case <-deadline:
						t.Fatal("no frame committed")
					}
				}
			}
			if err := r.Start(t.Context()); err != nil {
				t.Fatal(err)
			}
			waitFrame()
			// The next frame lands in a different segment than the last one.
			r.captureMu.Lock()
			r.mu.Lock()
			r.lastSegmentPath, r.lastSegmentSize = rolled, 10
			r.mu.Unlock()
			r.captureMu.Unlock()
			for range 2 {
				if err := r.capture(t.Context()); err != nil {
					t.Fatalf("accounting failure aborted capture: %v", err)
				}
			}
			if got := store.accounted(rolled); got != tc.afterFrame {
				t.Fatalf("accounted %d bytes after the next frame, want %d", got, tc.afterFrame)
			}
			if err := r.Stop(); err != nil {
				t.Fatalf("Stop reported rolled accounting as a finalize failure: %v", err)
			}
			if got := store.accounted(rolled); got != tc.afterStop {
				t.Fatalf("accounted %d bytes after stop, want %d", got, tc.afterStop)
			}
			if err := r.Start(t.Context()); err != nil {
				t.Fatalf("recording cannot restart: %v", err)
			}
			waitFrame()
			if err := r.Stop(); err != nil {
				t.Fatal(err)
			}
			if got := store.accounted(rolled); got != tc.afterRestartFirstFrame {
				t.Fatalf("accounted %d bytes after restart, want %d", got, tc.afterRestartFirstFrame)
			}
		})
	}
}

// A rolled segment whose file is gone can never be measured. It must not be
// retried forever or hold up segments queued behind it.
func TestRolledAccountingDropsMissingSegment(t *testing.T) {
	dir := t.TempDir()
	store := &testStore{}
	r, err := New(Config{
		Capture: fake.NewSegmentCapture(), Store: store, Directory: dir,
		Settings: settings.Snapshot{CaptureIntervalSeconds: 10, CaptureHeightPixels: 18},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "present.mp4"), make([]byte, 97), 0600); err != nil {
		t.Fatal(err)
	}
	r.unaccountedSegments = []string{"missing.mp4", "present.mp4"}
	r.accountRolledSegments(t.Context(), dir)
	if len(r.unaccountedSegments) != 0 {
		t.Fatalf("still queued: %v", r.unaccountedSegments)
	}
	if got := store.segmentSizes["present.mp4"]; got != 97 {
		t.Fatalf("accounted %d bytes behind a missing segment, want 97", got)
	}
}

// #8 regression: a system blocker (sleep/lock/screensaver) arriving during a
// timed user pause must not orphan the pause's auto-resume. The blocker must
// not bump resumeGeneration; the timed pause still expires (clearing the user
// hold without capturing an unavailable display), and when the blocker lifts
// the recorder returns to capturing. Before the fix the sleep branch bumped the
// generation, the pause timer no-op'd, userPaused stayed set, and the unblock
// refused to re-arm — freezing the recorder in StatePaused forever.
func TestRecorderTimedPauseSurvivesSystemBlocker(t *testing.T) {
	dir := t.TempDir()
	store := &testStore{}
	events := make(chan Event, 32)
	r, err := New(Config{Capture: fake.NewCapture(), Store: store, Settings: settings.Snapshot{CaptureIntervalSeconds: 1, CaptureHeightPixels: 18}, Directory: dir, Clock: &testClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}, OnEvent: func(e Event) { events <- e }})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer r.Stop()
	waitState(t, events, StateCapturing)

	if err := r.Pause(60 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	waitState(t, events, StatePaused)
	r.HandleSystemEvent(platform.SystemEvent{Kind: platform.EventScreensaverStart})

	// The pause timer fires while blocked: it drops the user hold but must not
	// resume onto an unavailable display, so the recorder stays paused.
	time.Sleep(150 * time.Millisecond)
	if state := r.State(); state != StatePaused {
		t.Fatalf("state after timed pause expired while blocked = %q, want paused", state)
	}

	// Lifting the blocker re-arms the resume; the recorder returns to capturing.
	r.HandleSystemEvent(platform.SystemEvent{Kind: platform.EventScreensaverStop})
	waitState(t, events, StateCapturing)
}

func TestRecorderTimedPauseAutoResumes(t *testing.T) {
	dir := t.TempDir()
	store := &testStore{}
	events := make(chan Event, 16)
	r, err := New(Config{Capture: fake.NewCapture(), Store: store, Settings: settings.Snapshot{CaptureIntervalSeconds: 1, CaptureHeightPixels: 18}, Directory: dir, Clock: &testClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}, OnEvent: func(e Event) { events <- e }})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	waitState(t, events, StateCapturing)

	if err := r.Pause(40 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	waitState(t, events, StatePaused)
	// The timer fires on real time; the recorder returns to capturing on its
	// own without a Resume call.
	waitState(t, events, StateCapturing)

	if err := r.Stop(); err != nil {
		t.Fatal(err)
	}
	waitState(t, events, StateIdle)
}

// slowCloser delays the second CloseActiveSegment (the run() teardown call) to
// widen the window in which a pending resume timer can race the teardown. The
// first call (from Pause) stays fast so the test reaches Stop() promptly.
type slowCloser struct {
	inner *fake.SegmentCapture
	mu    sync.Mutex
	calls int
	delay time.Duration
}

type failingCloser struct {
	*fake.SegmentCapture
	err error
}

func (c *failingCloser) CloseActiveSegment(context.Context) error { return c.err }

func TestStopReportsSegmentFinalizeFailure(t *testing.T) {
	want := errors.New("fixture: finalize failed")
	r, err := New(Config{Capture: &failingCloser{SegmentCapture: fake.NewSegmentCapture(), err: want}, Store: &testStore{}, Settings: settings.Snapshot{CaptureIntervalSeconds: 1, CaptureHeightPixels: 18}, Directory: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := r.Stop(); !errors.Is(err, want) {
		t.Fatalf("Stop error = %v, want finalize failure", err)
	}
	if err := r.Start(t.Context()); !errors.Is(err, want) {
		t.Fatalf("Start after failed finalize = %v, want original failure", err)
	}
}

type recoveringCloser struct {
	segmentFileCapture
	mu       sync.Mutex
	failures int
}

func (c *recoveringCloser) CloseActiveSegment(context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.failures > 0 {
		c.failures--
		return errors.New("fixture: finalize failed")
	}
	return nil
}

// Start fails closed while the previous segment is unfinished, but it retries
// the finalization first, as Resume does. Otherwise one transient failure while
// stopping would keep recording off until the process restarts.
func TestStartRetriesFailedFinalization(t *testing.T) {
	store := &testStore{}
	events := make(chan Event, 64)
	r, err := New(Config{
		Capture: &recoveringCloser{segmentFileCapture: segmentFileCapture{fake.NewSegmentCapture()}, failures: 2},
		Store:   store, Directory: t.TempDir(),
		Settings: settings.Snapshot{CaptureIntervalSeconds: 60, CaptureHeightPixels: 18},
		OnEvent:  func(e Event) { events <- e },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	waitState(t, events, StateCapturing)
	waitForCommit(t, store)
	if err := r.Stop(); err == nil {
		t.Fatal("Stop hid the finalize failure")
	}
	active := r.ActiveSegmentPath()
	if active == "" {
		t.Fatal("unfinished segment lost its protection")
	}
	if err := r.Start(t.Context()); err == nil {
		t.Fatal("Start captured over an unfinished segment")
	}
	if got := r.State(); got != StateIdle {
		t.Fatalf("state after refused start = %s", got)
	}
	if err := r.Start(t.Context()); err != nil {
		t.Fatalf("Start after recovery: %v", err)
	}
	store.mu.Lock()
	size := store.segmentSizes[active]
	store.mu.Unlock()
	if size != 50 {
		t.Fatalf("recovered segment accounted as %d bytes, want 50", size)
	}
	if err := r.Stop(); err != nil {
		t.Fatal(err)
	}
}

func (s *slowCloser) Capture(ctx context.Context, req platform.CaptureRequest) (platform.CaptureResult, error) {
	return s.inner.Capture(ctx, req)
}

func (s *slowCloser) CloseActiveSegment(ctx context.Context) error {
	s.mu.Lock()
	s.calls++
	n := s.calls
	s.mu.Unlock()
	if n >= 2 {
		time.Sleep(s.delay)
	}
	return s.inner.CloseActiveSegment(ctx)
}

// #17 regression: Stop() during a timed pause must cancel the pending
// auto-resume timer. run()'s teardown finalizes the active segment (slow disk
// I/O) before it sets StateIdle; if the resume timer fires in that window and
// Stop did not bump resumeGeneration, it wins the lock while state is still
// StatePaused and emits a spurious StateCapturing after the user asked to stop.
func TestRecorderStopCancelsPendingResumeTimer(t *testing.T) {
	dir := t.TempDir()
	store := &testStore{}
	events := make(chan Event, 32)
	capture := &slowCloser{inner: fake.NewSegmentCapture(), delay: 200 * time.Millisecond}
	r, err := New(Config{Capture: capture, Store: store, Settings: settings.Snapshot{CaptureIntervalSeconds: 1, CaptureHeightPixels: 18}, Directory: dir, Clock: &testClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}, OnEvent: func(e Event) { events <- e }})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	waitState(t, events, StateCapturing)

	// Arm a resume timer that will fire during Stop()'s teardown window.
	if err := r.Pause(50 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	waitState(t, events, StatePaused)
	if err := r.Stop(); err != nil {
		t.Fatal(err)
	}
	// Stop blocks until teardown (including the slow finalize) completes, well
	// past the 50ms timer. Give any stray emit a moment to arrive, then assert
	// no StateCapturing followed the pause we already consumed above.
	time.Sleep(50 * time.Millisecond)
	for {
		select {
		case e := <-events:
			if e.State == StateCapturing {
				t.Fatal("spurious StateCapturing emitted after Stop during teardown")
			}
		default:
			return
		}
	}
}

// #9 regression: repeated capture failures must remain visible as errors while
// the resident recorder retries; they must not masquerade as a user Stop().
func TestRecorderFailureRemainsLive(t *testing.T) {
	dir := t.TempDir()
	store := &testStore{}
	events := make(chan Event, 64)
	capture := &flakyCapture{failuresLeft: 4}
	r, err := New(Config{Capture: capture, Store: store, Settings: settings.Snapshot{CaptureIntervalSeconds: 1, CaptureHeightPixels: 18}, Directory: dir, Clock: &testClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}, OnEvent: func(e Event) { events <- e }})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Start(context.Background()); err != nil {
		t.Fatal(err)
	}

	defer r.Stop()
	deadline := time.NewTimer(12 * time.Second)
	defer deadline.Stop()
	for {
		select {
		case e := <-events:
			if e.Err == nil {
				continue
			}
			if e.State != StateCapturing {
				t.Fatalf("failure event state = %q, want capturing", e.State)
			}
			if e.Err.Error() != "transient capture failure" {
				t.Fatalf("failure event error = %v", e.Err)
			}
			waitForCommits(t, store, 1)
			if got := r.State(); got != StateCapturing {
				t.Fatalf("state after recovery = %q", got)
			}
			return
		case <-deadline.C:
			t.Fatal("recorder did not recover from repeated capture errors")
		}
	}
}

func TestUIVisibilityEventsPreserveRecorderStateAndCapture(t *testing.T) {
	store := &testStore{}
	r, err := New(Config{Capture: fake.NewCapture(), Store: store, Settings: settings.Snapshot{CaptureIntervalSeconds: 1, CaptureHeightPixels: 18}, Directory: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	events := []platform.SystemEventKind{platform.EventApplicationHidden, platform.EventApplicationUnhidden, platform.EventApplicationActivated}
	for _, kind := range events {
		r.HandleSystemEvent(platform.SystemEvent{Kind: kind})
	}
	if r.State() != StateIdle {
		t.Fatal("UI events started an idle recorder")
	}
	if err := r.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer r.Stop()
	waitForCommit(t, store)
	store.mu.Lock()
	before := store.commits
	store.mu.Unlock()
	r.HandleSystemEvent(platform.SystemEvent{Kind: platform.EventApplicationHidden})
	if r.State() != StateCapturing {
		t.Fatal("app hide paused capturing")
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		store.mu.Lock()
		after := store.commits
		store.mu.Unlock()
		if after > before {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("capture did not continue while UI was hidden")
		}
		time.Sleep(5 * time.Millisecond)
	}
	r.HandleSystemEvent(platform.SystemEvent{Kind: platform.EventApplicationUnhidden})
	if err := r.Pause(0); err != nil {
		t.Fatal(err)
	}
	for _, kind := range events {
		r.HandleSystemEvent(platform.SystemEvent{Kind: kind})
	}
	if r.State() != StatePaused {
		t.Fatal("UI events resumed a paused recorder")
	}
}
