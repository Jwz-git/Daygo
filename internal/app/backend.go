package app

import (
	"context"
	"fmt"
	"log"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Jwz-git/Daygo/internal/analysis"
	"github.com/Jwz-git/Daygo/internal/app/apperr"
	"github.com/Jwz-git/Daygo/internal/chat"
	"github.com/Jwz-git/Daygo/internal/perf"
	"github.com/Jwz-git/Daygo/internal/platform"
	"github.com/Jwz-git/Daygo/internal/recorder"
	"github.com/Jwz-git/Daygo/internal/settings"
	"github.com/Jwz-git/Daygo/internal/storage"
	daytime "github.com/Jwz-git/Daygo/internal/timeutil"
)

// apiRevision is the binding contract revision, independent of the packaged
// version (docs/05 §5.10).
const apiRevision = 1

// appVersion is the packaged application version reported by GetCapabilities.
// It must stay a string variable: the desktop build scripts stamp it with
// -ldflags "-X github.com/Jwz-git/Daygo/internal/app.appVersion=<x.y.z>"
// (scripts/build-desktop.sh, scripts/windows-common.ps1), and the linker
// silently ignores -X for constants. Unstamped builds report "0.0.0".
var appVersion = "0.0.0"

// EventEmitter publishes an event to the frontend. It is an interface so the
// binding layer can be tested without a Wails runtime: docs/02 §2.1 keeps the
// Go core testable with no GUI, and a direct runtime.EventsEmit call would
// break that for every test that exercises an event-producing method.
type EventEmitter interface {
	Emit(name EventName, payload any)
}

// Clock makes GetDayContext deterministic without giving the binding layer a
// second source of timezone truth.
type Clock interface {
	Now() time.Time
}

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

// nopEmitter discards events. It is the default so a Backend built without an
// emitter (a test, or a non-Wails host) does not panic on the first write.
type nopEmitter struct{}

func (nopEmitter) Emit(EventName, any) {}

// Backend is the Wails-bound surface. It coordinates pure Go policies, the
// storage foundation and platform ports; it contains no native implementation
// itself.
//
// EXPORTED METHODS ARE THE FRONTEND API. Wails binds every exported method on
// this type, so an exported helper silently becomes part of the contract in
// docs/05 §5.5.1 and lands in the generated Backend.d.ts. Anything that is not
// a binding method stays unexported, however inconvenient; bindings_test.go
// fails when the two disagree.
type Backend struct {
	performance          *perf.Recorder
	clock                Clock
	system               platform.System
	capture              platform.Capture
	applicationInspector platform.ApplicationInspector
	applicationPicker    applicationPicker
	secrets              platform.Secrets
	chatgptMu            sync.Mutex
	chatgptState         chatgptRuntime
	chatgptOpenURL       func(string) error
	updater              platform.Updater
	storage              *storage.Store
	preferences          *settings.Settings
	recorder             *recorder.Recorder
	recorderMu           sync.Mutex
	// moveMu excludes capture commands, media reads and cleanup while files move.
	moveMu             sync.RWMutex
	recordingLocation  recordingRootCache
	moveControlMu      sync.Mutex
	moveCancel         context.CancelFunc
	systemEventMu      sync.Mutex
	systemEventBuffer  []platform.SystemEvent
	statusActionMu     sync.RWMutex
	statusAction       func(string)
	activationActionMu sync.RWMutex
	activationAction   func()
	uiVisibility       uiVisibilityState
	// allowQuit marks an explicit termination that takes precedence over a
	// permission relaunch or the non-macOS fallback to hiding the window.
	allowQuit          atomic.Bool
	systemShuttingDown atomic.Bool
	// pendingPermissionRestart arms the next quit to terminate with an
	// automatic relaunch. The frontend sets it during permission guidance, so
	// macOS's own "Quit & Reopen" (and the guidance's own restart button) fully
	// terminate and come back with the new TCC grant in effect. See
	// docs/decisions/recording-screen-recording-permission.md.
	pendingPermissionRestart atomic.Bool
	// shutdownRequester asks the desktop shell to terminate for real (requestQuit
	// + runtime.Quit). It is installed in OnStartup because runtime.Quit needs the
	// Wails context; it stays nil in headless construction.
	shutdownRequesterMu sync.RWMutex
	shutdownRequester   func()
	statusUpdater       func(platform.StatusItemState) error
	paintedStatus       *platform.StatusItemState
	statusPaintMu       sync.Mutex
	statusLabels        statusItemLabelStore
	statusPanelSession  atomic.Pointer[statusPanelSession]
	statusPanelMu       sync.Mutex
	statusPanelPlanDay  atomic.Pointer[string]
	// nativeLabels carries the localized copy for the other native surfaces
	// (application picker, update refusal); see native_ui.go.
	nativeLabels nativeUiLabelStore
	// reminder is the last reconciled journal reminder, guarded by reminderMu.
	// journal_reminder.go owns it; it exists so a tick that finds nothing
	// changed makes no platform call (docs/decisions/notifications-journal-reminder.md).
	reminderMu    sync.Mutex
	reminder      journalReminderState
	reminderNudge chan struct{}
	// planReminder is the last reconciled plan notification state, guarded by
	// planReminderMu; planNudge wakes the loop after a plan write
	// (plan_reminder.go).
	planReminderMu sync.Mutex
	planReminder   planReminderState
	planNudge      chan struct{}
	// backgrounded tracks a resident window hide separately from the saved Dock preference.
	backgroundMu      sync.Mutex
	backgrounded      bool
	activationApplied bool
	activationPolicy  platform.ActivationPolicy
	dockHidden        bool
	// Desktop operations are installed before the backend is bound to a window.
	hostContext            context.Context
	windowResume           atomic.Pointer[WindowResumeDTO]
	confirmWindowRelease   func(int, WindowResumeDTO)
	holdWindowRelease      func(int, string, int)
	windowReleaseHold      atomic.Pointer[WindowReleaseHoldDTO]
	nativeWindowClosed     func()
	paintWindowBackground  func(red, green, blue uint8)
	pickRecordingDirectory func() (string, error)

	// media reads screenshot pixels for card playback. It is nil until
	// attachMedia runs during startup (headless construction and runs
	// without storage stay nil), so set-once and read via mediaSnapshot.
	mediaMu      sync.RWMutex
	media        platform.Media
	mediaRoot    string
	frameDecoder *frameDecoder

	// favicons resolves site icons for timeline cards on the Go side. It is
	// nil in headless construction (no support dir); the handler then 404s and
	// the frontend renders its monogram fallback. Set once during startup.
	favicons faviconResolver
	// no store is attached. With a store present they are ignored in favor of
	// the real instance locks, so the reported ownership cannot drift from
	// the locks actually held (docs/modules/data.md).
	canWrite       bool
	isCaptureOwner bool

	// storageErr records why the database is unavailable when Open failed. It
	// is reported through diagnostics rather than thrown at startup, so a
	// second instance or a damaged file still leaves a usable window.
	storageMu  sync.RWMutex
	storageErr error

	// captureMu serializes the test binding's path allocation and native call.
	// It prevents two rapid UI clicks from racing over a generated output name.
	captureMu sync.Mutex

	// emitter publishes frontend events. It is never nil after construction:
	// a Backend built through NewBackend or newBackend gets at least the
	// no-op emitter.
	emitter EventEmitter

	// chat is the chat service, wired lazily on first use by chatService.
	// chatMu guards the wiring; the service itself is concurrency-safe.
	chat   *chat.Service
	chatMu sync.Mutex

	// analysis is the running analysis pipeline, attached once at startup. The
	// single-card regeneration runs through it rather than through a requeued
	// batch, so the binding needs the same service the scheduler owns. It stays
	// nil in headless construction and on a read-only instance, where no
	// pipeline runs (analysis_wiring.go).
	timelineTaskMu     sync.Mutex
	timelineClosing    bool
	timelineTaskCtx    context.Context
	timelineTaskCancel context.CancelFunc
	timelineTaskWG     sync.WaitGroup
	manualBatches      map[int64]storage.Batch
	analysisCancel     context.CancelFunc
	analysisDone       chan struct{}
	analysisMu         sync.RWMutex
	analysis           *analysis.Service

	// timelineEvents tracks pending merged timeline:updated emits, one timer
	// per day within the 200 ms merge window (docs/05 §5.5.3).
	timelineEvents   map[string]*time.Timer
	timelineEventsMu sync.Mutex

	// agentSocketActive is true while this instance serves agent.sock. Only
	// the read-write instance starts the socket (app.Run), so a read-only
	// second instance reports false and the settings page says so.
	agentSocketActive  atomic.Bool
	sharedMCP          sharedMCP
	updatePrepared     atomic.Bool
	updateWasRecording atomic.Bool
}

func (b *Backend) operationContext() context.Context {
	if b.hostContext != nil {
		return b.hostContext
	}
	return context.Background()
}

// setEventEmitter installs the Wails-backed emitter. It is called once during
// startup, before the window exists, so no synchronization is needed.
//
// Unexported on purpose: it is composition, not a binding. Exporting it would
// hand the frontend a way to replace the event emitter.
func (b *Backend) setEventEmitter(emitter EventEmitter) {
	if emitter == nil {
		emitter = nopEmitter{}
	}
	b.emitter = emitter
}

// setCapture installs the platform adapter at the composition root. It stays
// unexported because the adapter is an implementation detail, not a binding.
func (b *Backend) setCapture(capture platform.Capture) {
	b.capture = capture
}

// setApplicationInspector installs the native identity resolver behind the
// privacy list: the picker's .app inspection and the name/icon lookup for
// already-configured bundle identifiers.
func (b *Backend) setApplicationInspector(inspector platform.ApplicationInspector) {
	b.applicationInspector = inspector
}

// setApplicationPicker installs UI interaction after Wails provides its live
// runtime context. It stays separate from identity inspection for headless tests.
func (b *Backend) setApplicationPicker(picker applicationPicker) {
	b.applicationPicker = picker
}

// setSecrets installs the keychain adapter at the composition root. Unexported
// for the same reason as setCapture: the adapter is not a binding surface.
func (b *Backend) setSecrets(s platform.Secrets) {
	b.secrets = s
}

// setUpdater installs the platform update adapter. It stays unexported for the
// same reason as setCapture: the adapter is an implementation detail. It may be
// nil while no adapter is wired (docs/06 §6.7); the update bindings then return
// native_unavailable.
func (b *Backend) setUpdater(u platform.Updater) {
	b.updater = u
}

// setAnalysis installs the running analysis pipeline so the single-card
// regeneration binding can reach it. Unexported like the other adapters: it is
// composition, not a binding.
func (b *Backend) setAnalysis(s *analysis.Service) {
	b.analysisMu.Lock()
	defer b.analysisMu.Unlock()
	b.analysis = s
}

// analysisService returns the running pipeline, or nil when none started — a
// read-only instance, a failed startup, or a headless test.
func (b *Backend) analysisService() *analysis.Service {
	b.analysisMu.RLock()
	defer b.analysisMu.RUnlock()
	return b.analysis
}

// emitSettingsChanged publishes the keys a settings write committed.
func (b *Backend) emitSettingsChanged(keys []string) {
	if b == nil || b.emitter == nil {
		return
	}
	b.emitter.Emit(EventSettingsChanged, SettingsChangedPayload{Keys: keys})
}

// SettingsChangedPayload is the settings:changed event body (docs/05 §5.5.3).
// It carries only key names: the frontend re-reads through GetSettings rather
// than applying an optimistic update from the event.
type SettingsChangedPayload struct {
	Keys []string `json:"keys"`
}

// NewBackend wires the binding surface. system may be nil while the native
// adapter is unavailable; the permission methods then return native_unavailable
// instead of pretending a platform result exists.
//
// store may be nil too: without a database the app is still able to report day
// context, and it must not claim write ownership it does not have.
func NewBackend(system platform.System, store *storage.Store) *Backend {
	return newBackend(systemClock{}, system, store, false, false)
}

func newBackend(clock Clock, system platform.System, store *storage.Store, canWrite, isCaptureOwner bool) *Backend {
	b := &Backend{
		clock:          clock,
		system:         system,
		canWrite:       canWrite,
		isCaptureOwner: isCaptureOwner,
		emitter:        nopEmitter{},
		frameDecoder:   newFrameDecoder(),
		planNudge:      make(chan struct{}, 1),
		reminderNudge:  make(chan struct{}, 1),
	}
	b.attachStorage(store)
	// Seed the menu bar before the frontend pushes a localized bundle: the
	// status item is created during OnStartup, ahead of the first webview paint.
	b.statusLabels.set(defaultStatusItemLabels())
	// The other native surfaces get the same treatment; the update copy in
	// particular must exist before any install can be attempted.
	b.nativeLabels.set(defaultNativeUiLabels())
	return b
}

// attachStorage binds an open store. It is called once during startup, before
// the window is created, so no locking is needed against readers; the mutex
// exists for setStorageError, which can run while bindings are serving.
func (b *Backend) attachStorage(store *storage.Store) {
	b.storage = store
	b.preferences = nil
	if store != nil {
		b.preferences = settings.New(store.Settings())
	}
}

// setStorageError records a failed open. The error stays internal: diagnostics
// reports the class of failure, never a path or a driver message that could
// carry user data (docs/07).
func (b *Backend) setStorageError(err error) {
	b.storageMu.Lock()
	defer b.storageMu.Unlock()
	b.storageErr = err
}

// storageFailure reports the recorded open failure, if any.
func (b *Backend) storageFailure() error {
	b.storageMu.RLock()
	defer b.storageMu.RUnlock()
	return b.storageErr
}

// store exposes the open store to other binding methods in this package. It is
// nil when the database is unavailable; callers must handle that rather than
// assuming persistence exists.
//
// startSystemEventPump owns the single platform event subscription and fans
// events into both the recorder and diagnostic/test consumers.
func (b *Backend) startSystemEventPump() {
	if b == nil || b.system == nil {
		return
	}
	go func(events <-chan platform.SystemEvent) {
		for event := range events {
			switch event.Kind {
			case platform.EventApplicationHidden:
				b.setApplicationHidden(true)
			case platform.EventApplicationUnhidden:
				b.setApplicationHidden(false)
			case platform.EventWindowCloseRequested:
				b.setWindowHidden(true)
				if err := b.enterBackground(context.Background()); err != nil {
					log.Printf("drop dock icon on window close unavailable: %v", err)
				}
				if b.nativeWindowClosed != nil {
					b.nativeWindowClosed()
				}
			case platform.EventSystemShutdown:
				b.requestSystemShutdown()
			}
			b.systemEventMu.Lock()
			if len(b.systemEventBuffer) >= 64 {
				b.systemEventBuffer = b.systemEventBuffer[1:]
			}
			b.systemEventBuffer = append(b.systemEventBuffer, event)
			b.systemEventMu.Unlock()
			b.recorderMu.Lock()
			r := b.recorder
			b.recorderMu.Unlock()
			if r != nil {
				r.HandleSystemEvent(event)
			}
			if event.Data.StatusItemID != nil {
				b.statusActionMu.RLock()
				handler := b.statusAction
				b.statusActionMu.RUnlock()
				if handler != nil {
					handler(*event.Data.StatusItemID)
				}
			}
			if event.Kind == platform.EventApplicationActivated {
				b.activationActionMu.RLock()
				handler := b.activationAction
				b.activationActionMu.RUnlock()
				if handler != nil {
					handler()
				}
			}
		}
	}(b.system.Events())
}

// startUpdaterEventPump owns the single Updater event subscription and fans a
// discovered update out as the update:available state broadcast (docs/05
// §5.5.3). It is a no-op without an updater (headless or unwired builds).
func (b *Backend) startUpdaterEventPump(ctx context.Context) {
	if b == nil || b.updater == nil {
		return
	}
	go func(events <-chan platform.UpdaterEvent) {
		for {
			var event platform.UpdaterEvent
			var ok bool
			select {
			case <-ctx.Done():
				return
			case event, ok = <-events:
				if !ok {
					return
				}
			}
			if event.Err != nil {
				continue
			}
			state := event.State
			if state.AvailableVersion == nil {
				continue
			}
			payload := UpdaterStateDTO{Automatic: state.Automatic, Checking: state.Checking}
			version := *state.AvailableVersion
			payload.AvailableVersion = &version
			if state.LastCheckedAt != nil {
				ts := state.LastCheckedAt.Unix()
				payload.LastCheckedAtTs = &ts
			}
			b.emitter.Emit(EventUpdateAvailable, payload)
		}
	}(b.updater.Events())
}

func (b *Backend) setStatusUpdater(updater func(platform.StatusItemState) error) {
	b.statusPaintMu.Lock()
	defer b.statusPaintMu.Unlock()
	b.statusUpdater = updater
	b.paintedStatus = nil
}

func (b *Backend) updateStatus(state recorder.State) {
	b.statusPaintMu.Lock()
	defer b.statusPaintMu.Unlock()
	if b.statusUpdater == nil {
		return
	}
	item := b.statusItemPresentation(state)
	if b.paintedStatus != nil && *b.paintedStatus == item {
		return
	}
	if err := b.statusUpdater(item); err != nil {
		b.paintedStatus = nil
		log.Printf("status item update unavailable: %v", err)
		return
	}
	b.paintedStatus = &item
}

func (b *Backend) setStatusAction(handler func(string)) {
	b.statusActionMu.Lock()
	b.statusAction = handler
	b.statusActionMu.Unlock()
}

func (b *Backend) setActivationAction(handler func()) {
	b.activationActionMu.Lock()
	b.activationAction = handler
	b.activationActionMu.Unlock()
}

// requestQuit marks an explicit termination with no permission relaunch.
func (b *Backend) requestQuit() { b.allowQuit.Store(true) }

// authorizeUpdateRelaunch runs just before the updater terminates the app to
// install and relaunch. The updater relaunches the new build itself, so a
// pending permission relaunch is disarmed to avoid a second instance. The
// updater's own termination request is the path that ends the process.
func (b *Backend) authorizeUpdateRelaunch() {
	b.disarmPermissionRestart()
	b.requestQuit()
}

// quitAllowed reports whether an explicit termination override was requested.
func (b *Backend) quitAllowed() bool { return b.allowQuit.Load() }

type quitIntent int

const (
	quitBackground quitIntent = iota
	quitTerminate
	quitRelaunchForPermission
)

func (b *Backend) quitIntent(macOS bool) quitIntent {
	if b.quitAllowed() {
		return quitTerminate
	}
	if b.permissionRestartArmed() {
		return quitRelaunchForPermission
	}
	if macOS {
		return quitTerminate
	}
	return quitBackground
}

// System termination must never be downgraded to a hide or permission relaunch.
func (b *Backend) requestSystemShutdown() {
	if !b.systemShuttingDown.CompareAndSwap(false, true) {
		return
	}
	b.disarmPermissionRestart()
	b.requestQuit()
	if request := b.shutdownRequest(); request != nil {
		request()
	}
}

func (b *Backend) stopRecorder() error {
	b.recorderMu.Lock()
	r := b.recorder
	b.recorderMu.Unlock()
	if r != nil {
		return r.Stop()
	}
	return nil
}

// Ordinary quits preserve the process on a failed segment finalization. System
// shutdown and signals are best-effort; logging contains only a stable category.
func (b *Backend) prepareTermination(stop func() error) error {
	if err := stop(); err != nil {
		if b.systemShuttingDown.Load() {
			log.Printf("system shutdown recording finalization failed: %s", recordingFailureReason(err))
			return nil
		}
		b.allowQuit.Store(false)
		return err
	}
	return nil
}

// setShutdownRequester installs the closure that terminates the desktop shell
// for real. Called once in OnStartup.
func (b *Backend) setShutdownRequester(requester func()) {
	b.shutdownRequesterMu.Lock()
	b.shutdownRequester = requester
	b.shutdownRequesterMu.Unlock()
}

func (b *Backend) shutdownRequest() func() {
	b.shutdownRequesterMu.RLock()
	defer b.shutdownRequesterMu.RUnlock()
	return b.shutdownRequester
}

// armPermissionRestart / disarmPermissionRestart / permissionRestartArmed gate
// whether the next quit becomes a full terminate-and-relaunch. The frontend arms
// it while the permission guidance is visible and disarms it when the guidance
// is dismissed, so an ordinary quit outside that flow does not relaunch.
func (b *Backend) armPermissionRestart()        { b.pendingPermissionRestart.Store(true) }
func (b *Backend) disarmPermissionRestart()     { b.pendingPermissionRestart.Store(false) }
func (b *Backend) permissionRestartArmed() bool { return b.pendingPermissionRestart.Load() }

// beginPermissionRestart finalizes the active segment and schedules a relaunch
// so the process can terminate and come back with the new TCC grant applied. The
// caller drives the actual quit only after this succeeds.
func (b *Backend) beginPermissionRestart() error {
	relauncher, ok := b.system.(platform.Relauncher)
	if !ok {
		return fmt.Errorf("permission restart: relaunch capability unavailable")
	}
	b.recorderMu.Lock()
	r := b.recorder
	b.recorderMu.Unlock()
	if r != nil {
		if err := r.Stop(); err != nil {
			return fmt.Errorf("permission restart: stop recorder: %w", err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := relauncher.Relaunch(ctx); err != nil {
		return fmt.Errorf("permission restart: schedule relaunch: %w", err)
	}
	return nil
}

// enterBackground marks a resident window hide even if Dock policy cannot be applied.
func (b *Backend) enterBackground(ctx context.Context) error {
	b.backgroundMu.Lock()
	defer b.backgroundMu.Unlock()
	b.backgrounded = true
	return b.applyDockPolicyLocked(ctx, true)
}

// exitBackground clears the window restore intent before applying the saved Dock policy.
func (b *Backend) exitBackground(ctx context.Context) error {
	b.backgroundMu.Lock()
	defer b.backgroundMu.Unlock()
	// The caller shows the window even if restoring the Dock policy fails.
	b.backgrounded = false
	return b.applyDockPolicyLocked(ctx, false)
}

// The preference and resident hide are separate: an accessory app can have a visible
// window. All policy transitions are serialized and only successful calls stick.
func (b *Backend) applyDockPreference(ctx context.Context, show bool) error {
	b.backgroundMu.Lock()
	defer b.backgroundMu.Unlock()
	b.dockHidden = !show
	return b.applyDockPolicyLocked(ctx, b.backgrounded)
}

func (b *Backend) applyDockPolicyLocked(ctx context.Context, background bool) error {
	if b.system == nil {
		return nil
	}
	policy := platform.ActivationRegular
	if background || b.dockHidden {
		policy = platform.ActivationAccessory
		if availability, ok := b.system.(platform.StatusItemAvailability); ok {
			ready, err := availability.StatusItemAvailable(ctx)
			if err != nil || !ready {
				policy = platform.ActivationRegular
			}
		}
	}
	if b.activationApplied && b.activationPolicy == policy {
		return nil
	}
	// Wails starts regular. Avoid disturbing an already visible startup window.
	if !b.activationApplied && policy == platform.ActivationRegular && !background && !b.dockHidden {
		return nil
	}
	if err := b.system.SetActivationPolicy(ctx, policy); err != nil {
		return err
	}
	b.activationApplied = true
	b.activationPolicy = policy
	return nil
}

func (b *Backend) loadDockPreference(ctx context.Context) {
	access, err := b.settingsAccess()
	if err != nil {
		return
	}
	snapshot, err := access.Load(ctx)
	if err != nil {
		return
	}
	if err := b.applyDockPreference(ctx, snapshot.ShowDockIcon); err != nil {
		log.Printf("apply dock preference unavailable")
	}
}

// restoreOnActivation handles pending window restores; ordinary activation is owned by AppKit.
func (b *Backend) restoreOnActivation(show func()) {
	if show == nil || !b.needsWindowRestore() {
		return
	}
	show()
}

// needsWindowRestore reports whether the app hid its window to stay in the background.
func (b *Backend) needsWindowRestore() bool {
	b.backgroundMu.Lock()
	defer b.backgroundMu.Unlock()
	return b.backgrounded
}

// Unexported on purpose: while it was exported, Wails bound it and pulled
// storage.Store into the generated models. Nothing outside this package may
// hold the database handle anyway (docs/02 §2.2 rule 5).
func (b *Backend) store() *storage.Store {
	return b.storage
}

// instanceOwnership reports what this process actually holds. With a store the
// answer comes from the instance locks; without one, the caller-supplied
// fallback applies. Both values are derived in one place so GetCapabilities and
// GetRecordingState can never disagree.
func (b *Backend) instanceOwnership() (canWrite, isCaptureOwner bool) {
	if b.storage == nil {
		return b.canWrite, b.isCaptureOwner
	}
	instance := b.storage.Instance()
	return instance.Mode == storage.ModeReadWrite, instance.CaptureOwner
}

// GetCapabilities reports only features that are actually usable. Ownership is
// read from the instance locks when a store is attached, so a read-only second
// instance reports canWrite false rather than the value it was constructed
// with.
func (b *Backend) GetCapabilities() (CapabilitiesDTO, error) {
	canWrite, isCaptureOwner := b.instanceOwnership()
	return CapabilitiesDTO{
		CanWrite:       canWrite,
		IsCaptureOwner: isCaptureOwner,
		Features:       b.features(),
		AppVersion:     appVersion,
		APIRevision:    apiRevision,
	}, nil
}

// features lists the feature flags this build can honestly advertise. A feature
// appears only when its bindings exist and return real results; the frontend
// decides what to render from this list rather than probing calls and
// interpreting failures (docs/05 §5.5.1).
func (b *Backend) features() []string {
	features := []string{"settings"}
	if b.storage != nil {
		// Persistence is real only when a database is actually open.
		features = append(features, "storage", "timeline")
		if notifications, ok := b.system.(platform.NotificationAvailability); ok && notifications.NotificationsAvailable() {
			features = append(features, "notifications")
		}
	}
	return features
}

// GetDayContext resolves an empty day to the current logical day. A non-empty
// value must be strict yyyy-MM-dd; aliases such as "today" are rejected.
func (b *Backend) GetDayContext(day string) (DayContextDTO, error) {
	now := b.clock.Now()
	loc := now.Location()
	if loc == nil {
		return DayContextDTO{}, apperr.E(apperr.Internal, "local time zone is unavailable", nil)
	}
	standupDay := day
	if day == "" {
		day = daytime.LogicalDay(now, loc)
		standupDay = daytime.CalendarDay(now, loc)
	}

	start, end, err := daytime.DayWindow(day, loc)
	if err != nil {
		return DayContextDTO{}, apperr.E(apperr.InvalidArgument, "day must use yyyy-MM-dd", err)
	}
	weekStart, err := daytime.WeekStart(day, loc)
	if err != nil {
		return DayContextDTO{}, apperr.E(apperr.InvalidArgument, "day must use yyyy-MM-dd", err)
	}
	return DayContextDTO{
		Day:             day,
		StandupDay:      standupDay,
		WeekStart:       weekStart,
		DayStartTs:      start.Unix(),
		DayEndTs:        end.Unix(),
		NowTs:           now.Unix(),
		TimeZone:        daytime.ZoneName(loc),
		DayBoundaryHour: daytime.BoundaryHour,
	}, nil
}

// GetRecordingState reports permission, ownership, and the live Go recorder state.
func (b *Backend) GetRecordingState() (RecordingStateDTO, error) {
	permission, permissionErr := b.recordingPermission()
	var reason *string
	if permissionErr != nil {
		// Capture availability must not hide the recorder lifecycle or ownership.
		// Permission stays unknown; never fabricate an authorization grant.
		permission = "unknown"
		value := recordingFailureReason(permissionErr)
		if value == "unknown" {
			value = "permission_unavailable"
		}
		reason = &value
	}
	_, isCaptureOwner := b.instanceOwnership()
	state := RecordingStateIdle
	var lastFrameAtTs *int64
	var warning *RecordingWarningDTO
	b.recorderMu.Lock()
	activeRecorder := b.recorder
	b.recorderMu.Unlock()
	if activeRecorder != nil {
		currentState, currentWarning := activeRecorder.StateAndWarning()
		state = RecordingState(currentState)
		if currentWarning != nil {
			value := recordingWarningDTO(*currentWarning)
			warning = &value
		}
		if lastFrameAt := activeRecorder.LastFrameAt(); lastFrameAt != nil {
			value := lastFrameAt.Unix()
			lastFrameAtTs = &value
		}
	}
	var userPaused bool
	var pauseEndsAtTs *int64
	var stopCause *string
	if activeRecorder != nil {
		pause := activeRecorder.PauseInfo()
		userPaused = pause.UserPaused
		if pause.Until != nil {
			value := pause.Until.Unix()
			pauseEndsAtTs = &value
		}
		if lastError := activeRecorder.LastError(); lastError != nil {
			value := recordingFailureReason(lastError)
			reason = &value
		}
		if state == RecordingStateIdle {
			if cause := activeRecorder.LastStopCause(); cause != "" {
				value := string(cause)
				stopCause = &value
			}
		}
	}
	return RecordingStateDTO{State: state, Reason: reason, StopCause: stopCause, UserPaused: userPaused, PauseEndsAtTs: pauseEndsAtTs, Permission: permission, IsCaptureOwner: isCaptureOwner, LastFrameAtTs: lastFrameAtTs, Warning: warning}, nil
}

// recordingPermission is GetRecordingState's single query: system unavailability
// is reported separately from the recorder lifecycle by GetRecordingState.
func (b *Backend) recordingPermission() (string, error) {
	if b.system == nil {
		if reporter, ok := b.capture.(platform.CapturePermissionReporter); ok {
			return b.permissionState("screen recording", reporter.ScreenRecordingPermission)
		}
	}
	if b.system == nil {
		// Windows desktop capture has no macOS-style TCC permission prompt.
		// The System adapter (sleep, lock, app inspection, and notifications)
		// is intentionally still unavailable; that must not prevent the
		// independent Capture port and Go recorder from being exercised.
		if runtime.GOOS == "windows" && b.capture != nil {
			return string(platform.PermissionGranted), nil
		}
		return "", apperr.E(apperr.NativeUnavailable, "platform services are unavailable", nil)
	}
	return b.permissionState("screen recording", b.system.ScreenRecordingPermission)
}

// GetPermissionState returns the currently observed platform permissions.
func (b *Backend) GetPermissionState() (PermissionDTO, error) {
	if b.system == nil {
		if reporter, ok := b.capture.(platform.CapturePermissionReporter); ok {
			permission, err := b.permissionState("screen recording", reporter.ScreenRecordingPermission)
			if err != nil {
				return PermissionDTO{}, err
			}
			return PermissionDTO{ScreenRecording: permission, Notifications: string(platform.PermissionDenied), CanRequest: false}, nil
		}
	}
	if b.system == nil {
		return PermissionDTO{}, apperr.E(apperr.NativeUnavailable, "platform services are unavailable", nil)
	}
	screenRecording, err := b.permissionState("screen recording", b.system.ScreenRecordingPermission)
	if err != nil {
		return PermissionDTO{}, err
	}
	notifications, err := b.permissionState("notifications", b.system.NotificationsPermission)
	if err != nil {
		return PermissionDTO{}, err
	}
	return PermissionDTO{
		ScreenRecording: screenRecording,
		Notifications:   notifications,
		CanRequest:      screenRecording == string(platform.PermissionNotDetermined),
	}, nil
}

// permissionState calls one platform permission query under the binding-layer
// timeout, validating the returned state and mapping failures to apperr.
func (b *Backend) permissionState(op string, query func(ctx context.Context) (platform.PermissionState, error)) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	permission, err := query(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return "", apperr.E(apperr.NativeUnavailable, "platform request timed out", ctx.Err())
		}
		return "", apperr.E(apperr.NativeUnavailable, op+" permission query failed", err)
	}
	if !permission.Valid() {
		return "", apperr.E(apperr.Internal, "platform returned an invalid "+op+" permission state", nil)
	}
	return string(permission), nil
}

func (b *Backend) shutdown() {
	b.cancelChatGPTAttempt("")
	b.stopTimelineTasks()
	_ = b.CancelRecordingDirectoryMove()
	b.moveMu.RLock()
	defer b.moveMu.RUnlock()
	b.recorderMu.Lock()
	r := b.recorder
	b.recorderMu.Unlock()
	if r != nil {
		if err := r.StopWithCause(recorder.StopShutdown); err != nil {
			log.Printf("shutdown recording finalization failed: %s", recordingFailureReason(err))
		}
	}
	if closer, ok := b.updater.(interface{ Close() error }); ok {
		_ = closer.Close()
	}
}

func (b *Backend) configureUpdateInstall(requestShutdown func()) {
	// The update copy has to exist before the updater starts, which is earlier
	// than the frontend's label push. The sinks are separate capabilities from
	// install coordination, so they are fed first.
	b.pushUpdateCopy()
	ctx, cancel := context.WithTimeout(context.Background(), settingsTimeout)
	defer cancel()
	if snapshot, err := b.loadSettings(ctx); err == nil {
		b.pushUpdateTheme(snapshot.Theme)
	}
	coordinator, ok := b.updater.(platform.UpdateInstallCoordinator)
	if !ok {
		return
	}
	coordinator.SetInstallCallbacks(
		func() bool {
			canWrite, isCaptureOwner := b.instanceOwnership()
			return canWrite && isCaptureOwner
		},
		func() error {
			if !b.updatePrepared.CompareAndSwap(false, true) {
				return nil
			}
			b.recorderMu.Lock()
			r := b.recorder
			b.recorderMu.Unlock()
			if r == nil {
				return nil
			}
			b.updateWasRecording.Store(r.State() == recorder.StateCapturing || r.State() == recorder.StateStarting)
			if err := r.StopWithCause(recorder.StopUpdate); err != nil {
				b.updatePrepared.Store(false)
				b.updateWasRecording.Store(false)
				return err
			}
			return nil
		},
		requestShutdown,
	)
	if authorizer, ok := b.updater.(platform.UpdateRelaunchAuthorizer); ok {
		authorizer.SetRelaunchAuthorizer(b.authorizeUpdateRelaunch)
	}
	if sink, ok := b.updater.(interface{ SetInstallCancelled(func()) }); ok {
		sink.SetInstallCancelled(func() {
			if !b.updatePrepared.Swap(false) {
				return
			}
			if !b.updateWasRecording.Swap(false) {
				return
			}
			b.recorderMu.Lock()
			r := b.recorder
			b.recorderMu.Unlock()
			if r != nil {
				if err := r.Start(context.Background()); err != nil {
					log.Printf("resume recording after cancelled update: %v", err)
				}
			}
		})
	}
}
