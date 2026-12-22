// Package recorder owns the Go recording lifecycle. It drives one-shot Capture
// calls and commits frame metadata before finalizing the enclosing segment.
package recorder

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"sync"
	"time"

	"github.com/Jwz-git/Daygo/internal/perf"
	"github.com/Jwz-git/Daygo/internal/platform"
	"github.com/Jwz-git/Daygo/internal/settings"
)

type State string

// StopCause identifies why a running recorder entered idle. It contains no
// paths, screen content, or native error text.
type StopCause string

const (
	StopRequested StopCause = "requested"
	StopShutdown  StopCause = "shutdown"
	StopUpdate    StopCause = "update"
	StopFailure   StopCause = "capture_failure"
	StopContext   StopCause = "context_cancelled"
	StopMigration StopCause = "storage_migration"
)

const (
	StateIdle      State = "idle"
	StateStarting  State = "starting"
	StateCapturing State = "capturing"
	StatePaused    State = "paused"
)

type CaptureStore interface {
	Begin(ctx context.Context, relativePath string, frameIndex int, capturedAt time.Time, idle *int, width, height int, redacted bool) (int64, error)
	Commit(context.Context, int64, int64) error
	MarkBlocked(context.Context, int64) error
	Abandon(context.Context, int64) error
	AmortizeSegment(ctx context.Context, segmentPath string, totalSize int64) error
}
type Clock interface{ Now() time.Time }
type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }

type Event struct {
	State          State
	At             time.Time
	Err            error
	FrameAt        *time.Time // Present for a frame that does not change other state.
	Warning        *Warning
	WarningCleared bool // Native health changed. Clearing has no dedicated wire event.
}

type Config struct {
	Diagnostics *perf.Recorder
	Capture     platform.Capture
	Store       CaptureStore
	Settings    settings.Snapshot
	Directory   string
	JPEGQuality int
	Clock       Clock
	// InputIdle samples user presence for each frame. Nil means the platform
	// cannot tell, and every frame records an unknown idle time.
	InputIdle func() (platform.InputIdle, error)
	OnEvent   func(Event)
}

type Recorder struct {
	mu                  sync.Mutex
	captureMu           sync.Mutex // append/commit and container finalization have one owner
	eventMu             sync.Mutex // publish warning and recovery events in order
	cfg                 Config
	state               State
	userPaused          bool
	cancel              context.CancelFunc
	done                chan struct{}
	settingsChanged     chan struct{}
	lastFrameAt         *time.Time
	watchdogAnchor      time.Time
	warning             *Warning
	lastError           error
	pauseUntil          *time.Time
	shutdownErr         error
	lastStopCause       StopCause
	systemBlockers      map[platform.SystemEventKind]struct{}
	resumeGeneration    uint64
	lastSegmentPath     string
	lastSegmentSize     int64
	startPaused         bool
	segmentFinalizing   int
	segmentError        error
	resumeAfterFinalize bool
	// unaccountedSegments holds closed segments whose size is not recorded yet.
	// Guarded by captureMu.
	unaccountedSegments []string
}

func New(cfg Config) (*Recorder, error) {
	if cfg.Capture == nil || cfg.Store == nil {
		return nil, fmt.Errorf("recorder: capture and store are required")
	}
	if cfg.Directory == "" || !filepath.IsAbs(cfg.Directory) {
		return nil, fmt.Errorf("recorder: directory must be absolute")
	}
	if cfg.JPEGQuality == 0 {
		cfg.JPEGQuality = 85
	}
	if cfg.Clock == nil {
		cfg.Clock = realClock{}
	}
	return &Recorder{cfg: cfg, state: StateIdle, settingsChanged: make(chan struct{}, 1), systemBlockers: make(map[platform.SystemEventKind]struct{})}, nil
}
func (r *Recorder) State() State { r.mu.Lock(); defer r.mu.Unlock(); return r.state }

// ActiveSegmentPath reports the segment the recorder is currently writing into,
// or "" when no segment is active (idle, paused, stopped, or legacy staging
// mode). A frame in the active segment has no finalized container yet, so it
// cannot be decoded until the segment rolls over or is finalized on pause/stop;
// the analysis scheduler reads this to defer a batch that still references it.
func (r *Recorder) ActiveSegmentPath() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.lastSegmentPath
}

// LastFrameAt reports the last frame that was fully written and committed to
// storage. A defensive copy keeps callers from sharing mutable state with the
// recorder goroutine.
func (r *Recorder) LastFrameAt() *time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.lastFrameAt == nil {
		return nil
	}
	value := *r.lastFrameAt
	return &value
}
func (r *Recorder) LastError() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.lastError
}

type PauseInfo struct {
	UserPaused    bool
	SystemBlocked bool
	Until         *time.Time
}

func (r *Recorder) PauseInfo() PauseInfo {
	r.mu.Lock()
	defer r.mu.Unlock()
	info := PauseInfo{UserPaused: r.userPaused, SystemBlocked: len(r.systemBlockers) != 0}
	if r.pauseUntil != nil {
		value := *r.pauseUntil
		info.Until = &value
	}
	return info
}

func (r *Recorder) LastStopCause() StopCause {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.lastStopCause
}
func (r *Recorder) Start(ctx context.Context) error {
	return r.start(ctx, false, 0)
}

// StartPaused restores a user pause after a directory migration without
// taking a frame in the old or new location before the pause is effective.
func (r *Recorder) StartPaused(ctx context.Context, remaining time.Duration) error {
	return r.start(ctx, true, remaining)
}

func (r *Recorder) PauseUntil() time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.pauseUntil == nil {
		return time.Time{}
	}
	return *r.pauseUntil
}

func (r *Recorder) UserPaused() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.userPaused
}

// SetDirectory switches the root only after Stop has joined the capture loop.
// Reusing the recorder preserves system blockers accumulated during the move.
func (r *Recorder) SetDirectory(directory string) error {
	if !filepath.IsAbs(directory) {
		return fmt.Errorf("recorder: directory must be absolute")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.state != StateIdle || r.done != nil && r.cancel != nil {
		return fmt.Errorf("recorder: directory change requires idle state")
	}
	r.cfg.Directory = directory
	return nil
}

func (r *Recorder) start(ctx context.Context, paused bool, remaining time.Duration) error {
	r.mu.Lock()
	if r.state != StateIdle {
		state := r.state
		r.mu.Unlock()
		return fmt.Errorf("recorder: cannot start from %s", state)
	}
	if r.shutdownErr != nil {
		// The previous stop left a segment unfinished. Retry it, as Resume does,
		// and refuse to capture over it while it still cannot be closed.
		r.segmentFinalizing++
		r.mu.Unlock()
		err := r.finishSegment()
		r.mu.Lock()
		if r.state != StateIdle {
			state := r.state
			r.mu.Unlock()
			return fmt.Errorf("recorder: cannot start from %s", state)
		}
		if err != nil {
			r.shutdownErr = err
			r.mu.Unlock()
			return fmt.Errorf("recorder: previous segment finalization failed: %w", err)
		}
	}
	runCtx, cancel := context.WithCancel(ctx)
	r.cancel = cancel
	r.done = make(chan struct{})
	r.state = StateStarting
	r.userPaused = false
	r.lastError = nil
	r.pauseUntil = nil
	r.shutdownErr = nil
	r.lastStopCause = ""
	r.startPaused = paused
	r.userPaused = paused
	if paused && remaining > 0 {
		until := r.cfg.Clock.Now().Add(remaining)
		r.pauseUntil = &until
	}
	r.resumeGeneration++
	generation := r.resumeGeneration
	r.mu.Unlock()
	r.emit(StateStarting, nil)
	go r.run(runCtx)
	if paused && remaining > 0 {
		time.AfterFunc(remaining, func() { r.resumeAfterUserPause(generation) })
	}
	return nil
}
func (r *Recorder) Stop() error {
	return r.StopWithCause(StopRequested)
}

func (r *Recorder) StopWithCause(cause StopCause) error {
	r.mu.Lock()
	if r.state == StateIdle {
		err := r.shutdownErr
		r.mu.Unlock()
		return err
	}
	cancel := r.cancel
	done := r.done
	r.lastError = nil
	r.pauseUntil = nil
	r.userPaused = false
	// Bump the resume generation so any pending user-pause or system-event
	// timer no-ops when it fires: the state guard alone loses the race where
	// the timer wins the lock before run()'s deferred teardown sets StateIdle.
	r.resumeGeneration++
	r.lastStopCause = cause
	r.resumeAfterFinalize = false
	r.mu.Unlock()
	cancel()
	<-done
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.shutdownErr
}

// Pause stops capture at the user's request. A positive duration schedules an
// automatic resume once it elapses; a zero duration pauses indefinitely until
// the user resumes. The auto-resume is guarded by resumeGeneration, so a later
// Resume, Stop, or system event cancels a pending timer just as it does for the
// system-event resume path.
func (r *Recorder) Pause(duration time.Duration) error {
	r.mu.Lock()
	if r.state != StateCapturing {
		r.mu.Unlock()
		return fmt.Errorf("recorder: cannot pause from %s", r.state)
	}
	r.userPaused = true
	r.pauseUntil = nil
	r.state = StatePaused
	cleared := r.clearWarningLocked()
	r.segmentFinalizing++
	r.resumeAfterFinalize = false
	r.resumeGeneration++
	generation := r.resumeGeneration
	r.mu.Unlock()
	if cleared {
		r.publish(Event{State: StatePaused, At: r.cfg.Clock.Now(), WarningCleared: true})
	}
	if err := r.finishSegment(); err != nil {
		r.fail(err)
		return err
	}
	if duration > 0 {
		r.mu.Lock()
		current := r.resumeGeneration == generation && r.state == StatePaused && r.userPaused
		if current {
			until := r.cfg.Clock.Now().Add(duration)
			r.pauseUntil = &until
		}
		r.mu.Unlock()
		if current {
			time.AfterFunc(duration, func() { r.resumeAfterUserPause(generation) })
		}
	}
	r.emit(StatePaused, nil)
	return nil
}

// resumeAfterUserPause ends a timed user pause. It drops the user hold in every
// case the generation still matches, but only returns to capturing when no
// system blocker (sleep, lock, screensaver) is active — a timed pause that
// expires while the screen is locked must not start capturing an unavailable
// display; capture resumes when the system unblocks instead.
func (r *Recorder) resumeAfterUserPause(generation uint64) {
	r.mu.Lock()
	if generation != r.resumeGeneration || r.state != StatePaused {
		r.mu.Unlock()
		return
	}
	r.userPaused = false
	r.pauseUntil = nil
	if len(r.systemBlockers) != 0 || r.segmentError != nil {
		r.mu.Unlock()
		r.emit(StatePaused, nil)
		return
	}
	if r.segmentFinalizing != 0 {
		r.resumeAfterFinalize = true
		r.mu.Unlock()
		return
	}
	r.enterCapturingLocked()
	r.mu.Unlock()
	r.emit(StateCapturing, nil)
}
func (r *Recorder) Resume() error {
	r.mu.Lock()
	if r.state != StatePaused || r.segmentFinalizing != 0 {
		r.mu.Unlock()
		return fmt.Errorf("recorder: resume requires a settled pause")
	}
	if len(r.systemBlockers) != 0 {
		r.mu.Unlock()
		return fmt.Errorf("recorder: cannot resume while system capture is blocked")
	}
	if r.segmentError != nil {
		r.segmentFinalizing++
		r.mu.Unlock()
		if err := r.finishSegment(); err != nil {
			r.fail(err)
			return err
		}
		r.mu.Lock()
		if r.state != StatePaused || len(r.systemBlockers) != 0 {
			r.mu.Unlock()
			return fmt.Errorf("recorder: resume interrupted by lifecycle change")
		}
	}
	r.userPaused = false
	r.pauseUntil = nil
	r.enterCapturingLocked()
	r.resumeGeneration++
	r.mu.Unlock()
	r.emit(StateCapturing, nil)
	return nil
}

// UpdateSettings applies capture settings to subsequent frames without
// restarting the recorder or changing its lifecycle state.
func (r *Recorder) UpdateSettings(next settings.Snapshot) {
	next.BlockedApplicationIDs = append([]string(nil), next.BlockedApplicationIDs...)
	r.mu.Lock()
	r.cfg.Settings = next
	r.mu.Unlock()
	select {
	case r.settingsChanged <- struct{}{}:
	default:
	}
}

func (r *Recorder) captureSettings() settings.Snapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	current := r.cfg.Settings
	current.BlockedApplicationIDs = append([]string(nil), current.BlockedApplicationIDs...)
	return current
}

// HandleSystemEvent pauses for sleep/lock/screensaver and resumes after the
// documented wake/unlock grace period. User pause is never auto-resumed.
func (r *Recorder) HandleSystemEvent(event platform.SystemEvent) {
	switch event.Kind {
	case platform.EventSleep, platform.EventScreenLocked, platform.EventScreensaverStart:
		r.mu.Lock()
		r.systemBlockers[event.Kind] = struct{}{}
		// A blocker does NOT bump resumeGeneration: it is not a resume decision,
		// only a hold. A stale system-event resume timer already no-ops here via
		// its len(systemBlockers) != 0 guard, and bumping would instead orphan a
		// pending timed user-pause timer — its resumeAfterUserPause would then
		// find a stale generation, never clear userPaused, and the wake branch
		// below would refuse to re-arm, freezing a timed pause forever.
		if r.state == StateCapturing || r.state == StatePaused {
			r.state = StatePaused
			cleared := r.clearWarningLocked()
			r.segmentFinalizing++
			r.resumeAfterFinalize = false
			r.mu.Unlock()
			if cleared {
				r.publish(Event{State: StatePaused, At: r.cfg.Clock.Now(), WarningCleared: true})
			}
			if err := r.finishSegment(); err != nil {
				r.fail(err)
			} else {
				r.emit(r.State(), nil)
			}
		} else {
			r.mu.Unlock()
		}
	case platform.EventWake, platform.EventScreenUnlocked, platform.EventScreensaverStop:
		r.mu.Lock()
		delete(r.systemBlockers, blockingEventFor(event.Kind))
		if r.userPaused || r.state != StatePaused || len(r.systemBlockers) != 0 || r.lastStopCause != "" {
			paused := r.state == StatePaused
			r.mu.Unlock()
			if paused {
				r.emit(StatePaused, nil)
			}
			return
		}
		delay := 5 * time.Second
		if event.Kind != platform.EventWake {
			delay = 500 * time.Millisecond
		}
		r.resumeGeneration++
		generation := r.resumeGeneration
		r.mu.Unlock()
		time.AfterFunc(delay, func() { r.resumeAfterSystemEvent(generation) })
	}
}

func blockingEventFor(event platform.SystemEventKind) platform.SystemEventKind {
	switch event {
	case platform.EventWake:
		return platform.EventSleep
	case platform.EventScreenUnlocked:
		return platform.EventScreenLocked
	case platform.EventScreensaverStop:
		return platform.EventScreensaverStart
	default:
		return ""
	}
}

func (r *Recorder) resumeAfterSystemEvent(generation uint64) {
	r.mu.Lock()
	if generation != r.resumeGeneration || r.userPaused || r.state != StatePaused || len(r.systemBlockers) != 0 || r.segmentError != nil {
		r.mu.Unlock()
		return
	}
	if r.segmentFinalizing != 0 {
		r.resumeAfterFinalize = true
		r.mu.Unlock()
		return
	}
	r.enterCapturingLocked()
	r.mu.Unlock()
	r.emit(StateCapturing, nil)
}
func (r *Recorder) emit(s State, e error) {
	r.publish(Event{State: s, At: r.cfg.Clock.Now(), Err: e})
}

func (r *Recorder) publish(event Event) {
	if r.cfg.OnEvent != nil {
		r.eventMu.Lock()
		defer r.eventMu.Unlock()
		r.cfg.OnEvent(event)
	}
}

// finishSegment serializes native closure and accounting with an in-flight
// append. On failure the active path remains protected and automatic resume is
// held; Resume retries this operation before allowing another capture.
func (r *Recorder) finishSegment() error {
	r.captureMu.Lock()
	var finishErr error
	if closer, ok := r.cfg.Capture.(platform.SegmentCloser); ok {
		if err := closer.CloseActiveSegment(context.Background()); err != nil {
			finishErr = fmt.Errorf("recorder: finalize active segment: %w", err)
		} else {
			r.mu.Lock()
			directory, activePath := r.cfg.Directory, r.lastSegmentPath
			r.mu.Unlock()
			if activePath != "" {
				if err := r.accountFinalizedSegment(context.Background(), directory, activePath); err != nil {
					finishErr = fmt.Errorf("recorder: account for finalized segment: %w", err)
				}
			}
			if finishErr == nil {
				r.accountRolledSegments(context.Background(), directory)
			}
		}
	}
	r.mu.Lock()
	r.segmentFinalizing--
	previousError := r.segmentError
	r.segmentError = finishErr
	if finishErr == nil {
		if previousError != nil && errors.Is(r.lastError, previousError) {
			r.lastError = nil
		}
		r.lastSegmentPath, r.lastSegmentSize = "", 0
	} else {
		r.lastError = finishErr
	}
	resume := finishErr == nil && r.segmentFinalizing == 0 && r.lastStopCause == "" && r.resumeAfterFinalize && r.state == StatePaused && !r.userPaused && len(r.systemBlockers) == 0
	if r.segmentFinalizing == 0 {
		r.resumeAfterFinalize = false
	}
	if resume {
		r.enterCapturingLocked()
	}
	r.mu.Unlock()
	r.captureMu.Unlock()
	if resume {
		r.emit(StateCapturing, nil)
	}
	return finishErr
}

func (r *Recorder) accountFinalizedSegment(ctx context.Context, directory, segment string) error {
	size, err := platform.FinalizedSegmentSize(directory, segment)
	if err != nil {
		return err
	}
	return r.cfg.Store.AmortizeSegment(ctx, segment, size)
}

// accountRolledSegments records the size of segments the encoder closed while
// capture continued. Their containers are complete, so a failure is retried on
// the next frame or finalization instead of failing capture, Stop or Start;
// storage keeps an unaccounted segment protected from cleanup meanwhile. The
// caller holds captureMu.
func (r *Recorder) accountRolledSegments(ctx context.Context, directory string) {
	var remaining []string
	for i, segment := range r.unaccountedSegments {
		size, err := platform.FinalizedSegmentSize(directory, segment)
		if errors.Is(err, fs.ErrNotExist) {
			log.Printf("recorder: rolled segment is missing; size not recorded")
			continue
		}
		if err != nil {
			remaining = append(remaining, segment)
			continue
		}
		if err := r.cfg.Store.AmortizeSegment(ctx, segment, size); err != nil {
			// Storage is failing: the rest of the queue would only wait too.
			log.Printf("recorder: rolled segment accounting deferred: %v", err)
			remaining = append(remaining, r.unaccountedSegments[i:]...)
			break
		}
	}
	r.unaccountedSegments = remaining
}

func (r *Recorder) run(ctx context.Context) {
	defer close(r.done)
	defer func() {
		r.mu.Lock()
		r.segmentFinalizing++
		r.mu.Unlock()
		if err := r.finishSegment(); err != nil {
			r.mu.Lock()
			r.shutdownErr = err
			r.mu.Unlock()
		}
		r.mu.Lock()
		if r.lastStopCause == "" {
			if r.lastError != nil {
				r.lastStopCause = StopFailure
			} else if ctx.Err() != nil {
				r.lastStopCause = StopContext
			}
		}
		r.cancel = nil
		r.state = StateIdle
		r.clearWarningLocked()
		r.mu.Unlock()
		r.emit(StateIdle, nil)
	}()
	if err := os.MkdirAll(r.cfg.Directory, 0700); err != nil {
		r.fail(err)
		return
	}
	r.mu.Lock()
	blocked := len(r.systemBlockers) != 0
	startPaused := r.startPaused
	if blocked || startPaused {
		r.state = StatePaused
	} else {
		r.enterCapturingLocked()
	}
	state := r.state
	r.mu.Unlock()

	watchCtx, stopWatchdog := context.WithCancel(ctx)
	watchdogDone := make(chan struct{})
	go r.watchCapture(watchCtx, watchdogDone)
	defer func() {
		stopWatchdog()
		<-watchdogDone
	}()

	r.emit(state, nil)
	current := r.captureSettings()
	ticker := time.NewTicker(time.Duration(current.CaptureIntervalSeconds) * time.Second)
	defer ticker.Stop()
	if !blocked && !startPaused {
		if err := r.capture(ctx); err != nil && ctx.Err() == nil {
			r.fail(err)
		}
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-r.settingsChanged:
			current = r.captureSettings()
			ticker.Reset(time.Duration(current.CaptureIntervalSeconds) * time.Second)
		case <-ticker.C:
			r.mu.Lock()
			paused := r.state == StatePaused
			r.mu.Unlock()
			if paused {
				continue
			}
			if err := r.capture(ctx); err != nil {
				if ctx.Err() != nil {
					return
				}
				// Keep the resident recorder alive through sustained errors. An
				// error event and LastError expose the failure until a frame lands.
				r.fail(err)
				select {
				case <-ctx.Done():
					return
				case <-time.After(captureRetryDelay):
				}
				continue
			}
		}
	}
}

// captureRetryDelay is the pause after a failed capture before the next
// ticker-driven attempt (the ticker itself stays on its interval).
const captureRetryDelay = 2 * time.Second

func (r *Recorder) fail(err error) {
	r.mu.Lock()
	r.lastError = err
	state := r.state
	r.mu.Unlock()
	r.emit(state, err)
}
func (r *Recorder) capture(ctx context.Context) (captureErr error) {
	r.captureMu.Lock()
	defer r.captureMu.Unlock()
	r.mu.Lock()
	capturing := r.state == StateCapturing
	r.mu.Unlock()
	if !capturing {
		return nil
	}
	ctx, finishCapture := perf.BeginCapture(ctx, r.cfg.Diagnostics)
	defer func() { finishCapture(captureErr == nil) }()
	now := r.cfg.Clock.Now()
	current := r.captureSettings()

	if _, ok := r.cfg.Capture.(platform.SegmentCloser); ok {
		req := platform.CaptureRequest{
			SegmentDirectory:      r.cfg.Directory,
			ImageFormat:           platform.CaptureImageJPEG,
			TargetHeight:          current.CaptureHeightPixels,
			JPEGQuality:           r.cfg.JPEGQuality,
			ShowsCursor:           true,
			BlockedApplicationIDs: current.BlockedApplicationIDs,
		}
		idle := r.idleSeconds()
		result, err := r.cfg.Capture.Capture(ctx, req)
		if err != nil {
			var capErr *platform.CaptureError
			if errors.As(err, &capErr) && capErr.Code == platform.CaptureUnsupported {
				return r.captureLegacy(ctx, now, current)
			}
			return err
		}

		// Stop cancels the capture loop, but the adapter cannot roll back an
		// appended frame. Give just its storage work a separate, bounded lifetime.
		// Finalization waits on captureMu. Keep the original diagnostic values.
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()

		redacted := result.Outcome == platform.CaptureBlocked
		finishBegin := perf.Start(ctx, "db_begin")
		id, err := r.cfg.Store.Begin(ctx, result.SegmentPath, result.FrameIndex, result.CapturedAt, idle, result.Width, result.Height, redacted)
		finishBegin(err == nil)
		if err != nil {
			return err
		}
		if redacted {
			if err := r.cfg.Store.MarkBlocked(ctx, id); err != nil {
				return err
			}
		}
		r.mu.Lock()
		if r.lastSegmentPath != "" && r.lastSegmentPath != result.SegmentPath {
			r.unaccountedSegments = append(r.unaccountedSegments, r.lastSegmentPath)
			r.lastSegmentSize = 0
		}
		r.lastSegmentPath = result.SegmentPath

		frameDelta := result.FileSize - r.lastSegmentSize
		if frameDelta <= 0 {
			frameDelta = 1
		}
		r.lastSegmentSize = result.FileSize
		r.mu.Unlock()

		finishCommit := perf.Start(ctx, "db_commit")
		err = r.cfg.Store.Commit(ctx, id, frameDelta)
		finishCommit(err == nil)
		if err != nil {
			return err
		}

		r.frameCommitted(ctx, now)
		r.accountRolledSegments(ctx, req.SegmentDirectory)
		return nil
	}

	return r.captureLegacy(ctx, now, current)
}

// idleSeconds returns the idle time to store with a frame, or nil when it is
// unknown. Without input the user may still be watching: while an app keeps the
// display awake (video, call, slides) the reading does not mean "away", so it
// is recorded as unknown and analysis keeps looking at the frames.
func (r *Recorder) idleSeconds() *int {
	if r.cfg.InputIdle == nil {
		return nil
	}
	idle, err := r.cfg.InputIdle()
	if err != nil || idle.DisplayHeldAwake || idle.Duration < 0 {
		return nil
	}
	seconds := int(idle.Duration / time.Second)
	return &seconds
}

func (r *Recorder) captureLegacy(ctx context.Context, now time.Time, current settings.Snapshot) error {
	name := now.UTC().Format("20060102-150405.000000000") + ".jpg"
	// Persist slash-separated segment paths on every OS. Convert to the host
	// filesystem form only when resolving the actual output file.
	rel := path.Join("staging", name)
	abs := filepath.Join(r.cfg.Directory, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(abs), 0700); err != nil {
		return err
	}
	id, err := r.cfg.Store.Begin(ctx, rel, 0, now, r.idleSeconds(), current.CaptureHeightPixels*16/9, current.CaptureHeightPixels, false)
	if err != nil {
		return err
	}
	result, err := r.cfg.Capture.Capture(ctx, platform.CaptureRequest{
		OutputPath:            abs,
		ImageFormat:           platform.CaptureImageJPEG,
		TargetHeight:          current.CaptureHeightPixels,
		JPEGQuality:           r.cfg.JPEGQuality,
		BlockedApplicationIDs: current.BlockedApplicationIDs,
	})
	if err != nil {
		// The adapter failed before writing a usable file; whether the file
		// exists is unknown, so the intent is abandoned rather than left for
		// a Reconcile that might commit a half-written image.
		_ = r.cfg.Store.Abandon(ctx, id)
		return err
	}
	r.mu.Lock()
	paused := r.state == StatePaused
	r.mu.Unlock()
	if paused {
		_ = os.Remove(abs)
		// The pending row must go with the file: Reconcile only settles
		// intents whose files exist or stat cleanly, so a row left here
		// would leak forever. Abandoning the just-begun intent is safe —
		// nothing committed it, so no screenshots row references it.
		if err := r.cfg.Store.Abandon(ctx, id); err != nil {
			return err
		}
		return nil
	}
	if result.Outcome == platform.CaptureBlocked {
		if err := writePlaceholder(abs, current.CaptureHeightPixels, r.cfg.JPEGQuality); err != nil {
			_ = r.cfg.Store.Abandon(ctx, id)
			return err
		}
		if err := r.cfg.Store.MarkBlocked(ctx, id); err != nil {
			return err
		}
	}
	info, err := os.Stat(abs)
	if err != nil {
		return err
	}
	if err := r.cfg.Store.Commit(ctx, id, info.Size()); err != nil {
		return err
	}
	r.frameCommitted(ctx, now)
	return nil
}

func (r *Recorder) frameCommitted(ctx context.Context, now time.Time) {
	perf.Start(ctx, "frame_committed")(true)
	r.mu.Lock()
	committedAt := r.cfg.Clock.Now()
	recovered := r.lastError != nil
	r.lastFrameAt = &now
	r.lastError = nil
	state := r.state
	if state == StateCapturing {
		r.watchdogAnchor = committedAt
	}
	cleared := r.clearWarningLocked()
	r.mu.Unlock()

	if recovered {
		r.emit(state, nil)
	} else {
		r.publish(Event{State: state, At: committedAt, FrameAt: &now, WarningCleared: cleared})
	}
}

func writePlaceholder(path string, height, quality int) error {
	_ = height
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return jpeg.Encode(f, image.NewUniform(color.RGBA{R: 32, G: 32, B: 32, A: 255}), &jpeg.Options{Quality: quality})
}
