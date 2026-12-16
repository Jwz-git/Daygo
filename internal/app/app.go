//go:build daygo_desktop

package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	goruntime "runtime"
	"sync"
	"sync/atomic"
	"syscall"

	"github.com/Jwz-git/Daygo/frontend"
	"github.com/Jwz-git/Daygo/internal/agentbridge"
	"github.com/Jwz-git/Daygo/internal/mcp"
	"github.com/Jwz-git/Daygo/internal/perf"
	"github.com/Jwz-git/Daygo/internal/platform"
	"github.com/Jwz-git/Daygo/internal/platform/factory"
	"github.com/Jwz-git/Daygo/internal/platform/secrets"
	"github.com/Jwz-git/Daygo/internal/storage"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// ApplicationSupportDirName is the directory under the user's Application
// Support folder that holds every Daygo file. The name is part of the
// published identity and cannot change after the first public release
// (AGENTS.md, "身份标识").
const ApplicationSupportDirName = "Daygo"

// supportDir returns the application support directory. os.UserConfigDir maps
// to ~/Library/Application Support on macOS, which is the path docs/03 §3.1
// specifies.
func supportDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locate application support directory: %w", err)
	}
	return filepath.Join(base, ApplicationSupportDirName), nil
}

// Run starts the Daygo desktop shell.
//
// The database is opened before the window, so the ownership the UI reports is
// the ownership actually held. Failing to open it is not fatal: a second
// instance is expected to run without the write lock, and a damaged database
// should still let the user see the app rather than a process that exits
// silently. Storage problems surface through GetDiagnostics instead.
func Run() error {
	if err := factory.PrepareDesktopHost(); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	var closeResources []func()
	cleanup := sync.OnceFunc(func() {
		cancel()
		for i := len(closeResources) - 1; i >= 0; i-- {
			closeResources[i]()
		}
	})
	defer cleanup()

	system := factory.NewSystem()
	if closer, ok := system.(interface{ Close() }); ok {
		closeResources = append(closeResources, closer.Close)
	}
	backend := NewBackend(system, nil)
	if tracePath := os.Getenv("DAYGO_PERF_OUTPUT"); tracePath != "" {
		trace, err := perf.Open(tracePath, 16<<20)
		if err != nil {
			return err
		}
		backend.performance = trace
		closeResources = append(closeResources, func() {
			if trace.Close() != nil {
				log.Print("performance diagnostics incomplete")
			}
		})
	}

	backend.hostContext = ctx
	backend.setCapture(factory.NewCapture())
	backend.setApplicationInspector(factory.NewApplicationInspector())
	backend.setSecrets(secrets.New())
	emitter := NewWailsEmitter()
	backend.setEventEmitter(emitter)
	var quitPreparing, quitPrepared atomic.Bool
	windows := &desktopWindows{backend: backend, ctx: ctx, quit: &quitPrepared}
	backend.nativeWindowClosed = windows.scheduleRelease
	backend.confirmWindowRelease = windows.confirm
	backend.holdWindowRelease = windows.hold
	backend.startSystemEventPump()

	dir, err := supportDir()
	if err != nil {
		return err
	}
	// Site favicons for timeline cards are cached under the support dir. This
	// does not depend on the database, so a read-only second instance (which
	// still renders cards) resolves icons too.
	backend.attachFavicons(filepath.Join(dir, "favicons"))
	// Capture ownership is requested at startup because this process is the
	// one the user launched; a second instance loses the race and reports
	// isCaptureOwner false.
	store, openErr := storage.Open(ctx, storage.Options{Dir: dir, CaptureOwnerRequested: true})
	if openErr != nil {
		// Keep the reason available to diagnostics without aborting startup.
		backend.setStorageError(openErr)
	} else {
		backend.attachStorage(store)
		recordingsRoot, rootErr := backend.recordingRoot(ctx)
		if rootErr != nil {
			log.Printf("recording location unavailable: %v", rootErr)
		}
		// Frame playback serves screenshots from the recordings directory
		// next to the database (same root GetRecordingDirectory reports).
		backend.attachMedia(recordingsRoot)
		closeResources = append(closeResources, func() { _ = store.Close() })
		closeResources = append(closeResources, backend.stopTimelineTasks)
		backend.startCaptureOwnerServices(ctx, dir, recordingsRoot, rootErr, goruntime.GOOS)

		// Maintenance is owned by this context, so cancelling it at shutdown
		// stops the goroutine. There is no global scheduler to leak
		// (docs/modules/data.md).
		// The cleanup pass reads the recording limit live from settings: a
		// failed read returns 0 — the documented "no limit" — so the pass
		// skips rather than deleting on uncertain ground.
		if writable, _ := backend.instanceOwnership(); writable {
			audit, err := os.OpenFile(filepath.Join(dir, "agent-writes.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
			if err != nil {
				log.Printf("agent audit unavailable: %v", err)
			} else {
				_ = audit.Chmod(0o600)
				bridge := agentbridge.NewServer(agentWriteHandler{backend: backend}, audit)
				socketPath := filepath.Join(dir, "agent.sock")
				if err := bridge.Start(ctx, socketPath); err != nil {
					log.Printf("agent socket unavailable: %v", err)
					_ = audit.Close()
				} else {
					backend.startSharedMCP(socketPath, mcp.HTTPPort)
					closeResources = append(closeResources, func() {
						backend.stopSharedMCP()
						_ = bridge.Close()
						_ = audit.Close()
					})
				}
			}
			maintainer := storage.NewMaintainer(store, storage.MaintainerOptions{
				BackupDir: dir,
				RecordingsRootFunc: func() string {
					root, err := backend.recordingRoot(ctx)
					if err != nil {
						return ""
					}
					info, err := os.Stat(root)
					if err != nil || !info.IsDir() {
						return ""
					}
					return root
				},
				CleanupLock: &backend.moveMu,
				RecordingsLimit: func() int64 {
					snapshot, err := backend.loadSettings(ctx)
					if err != nil {
						return 0
					}
					return snapshot.RecordingsLimitBytes
				},
			})
			go maintainer.Run(ctx)
		}

	}
	// Start the updater only after storage ownership is known. Sparkle and
	// WinSparkle may schedule a check immediately; an early update must not see
	// the default non-owner state or race database/recorder composition.
	backend.setUpdater(factory.NewUpdater())
	backend.startUpdaterEventPump(ctx)

	var host *application.App
	showWindow := func() {
		if err := backend.exitBackground(ctx); err != nil {
			log.Printf("restore dock icon on reopen unavailable: %v", err)
		}
		windows.show()
	}
	executable, _ := os.Executable() // An unknown path uses the embedded icon.
	host = application.New(application.Options{
		Name:                        "Daygo",
		Icon:                        desktopApplicationIcon(goruntime.GOOS, executable),
		Mac:                         application.MacOptions{ActivationPolicy: application.ActivationPolicyRegular},
		Windows:                     application.WindowsOptions{DisableQuitOnLastWindowClosed: true},
		Linux:                       application.LinuxOptions{DisableQuitOnLastWindowClosed: true, ApplicationID: "io.github.jwz-git.Daygo"},
		DisableDefaultSignalHandler: true,
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(frontend.Assets),
			Middleware: func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
					switch req.URL.Path {
					case "/media/frame", "/media/preview", "/media/thumbnail", "/favicon":
						backend.serveAsset(w, req)
					default:
						next.ServeHTTP(w, req)
					}
				})
			},
		},
		Services: []application.Service{application.NewServiceWithOptions(backend, application.ServiceOptions{
			// Error() supplies the public message. Keep the internal cause off the wire.
			MarshalError: func(error) []byte { return []byte("null") },
		})},
		OnShutdown: func() {
			emitter.setPublisher(nil)
			cancel()
			backend.shutdown()
			cleanup()
		},
		ShouldQuit: func() bool {
			if quitPrepared.Load() {
				return true
			}
			if !quitPreparing.CompareAndSwap(false, true) {
				return false
			}
			// The native termination callback can run on the main thread.
			// Leave that thread available while capture or dialogs complete.
			go func() {
				defer quitPreparing.Store(false)
				if backend.quitIntent(true) == quitRelaunchForPermission {
					if err := backend.beginPermissionRestart(); err != nil {
						log.Printf("permission restart cancelled: %v", err)
						return
					}
				} else if err := backend.prepareTermination(backend.stopRecorder); err != nil {
					log.Printf("quit cancelled: recording finalization failed: %s", recordingFailureReason(err))
					showWindow()
					labels := backend.statusLabels.get()
					dialog := host.Dialog.Warning().SetTitle(labels.ActionFailedTitle).SetMessage(labels.QuitFailed)
					keepOpen := dialog.AddButton(labels.KeepOpen)
					quitAnyway := dialog.AddButton(labels.QuitAnyway)
					allow := false
					quitAnyway.OnClick(func() { allow = true })
					dialog.SetDefaultButton(keepOpen).SetCancelButton(keepOpen)
					dialog.Show()
					if !allow && !backend.systemShuttingDown.Load() {
						return
					}
				}
				quitPrepared.Store(true)
				host.Quit()
			}()
			return false
		},
	})
	installDesktopMenu(host, backend.nativeLabels.get().ApplicationMenu)
	if goruntime.GOOS == "darwin" {
		host.Event.OnApplicationEvent(events.Mac.ApplicationShouldHandleReopen, func(*application.ApplicationEvent) {
			backend.restoreOnActivation(showWindow)
		})
	}
	windows.host = host
	if goruntime.GOOS != "darwin" {
		windows.create()
	}
	backend.paintWindowBackground = func(r, g, b uint8) {
		if w := windows.current.Load(); w != nil {
			w.SetBackgroundColour(application.NewRGBA(r, g, b, 255))
		}
	}
	backend.pickRecordingDirectory = func() (string, error) {
		w := windows.current.Load()
		if w == nil {
			return "", errors.New("recording directory picker requires a window")
		}
		return host.Dialog.OpenFile().CanChooseDirectories(true).CanChooseFiles(false).
			CanCreateDirectories(true).AttachToWindow(w).PromptForSingleSelection()
	}
	backend.chatgptOpenURL = host.Browser.OpenURL
	backend.setApplicationPicker(wailsApplicationPicker{host: host, current: windows.current.Load, labels: backend.nativeLabels.get})

	requestShutdown := func() {
		backend.requestQuit()
		host.Quit()
	}
	var linuxTrayUpdater func(platform.StatusItemState) error
	if goruntime.GOOS == "linux" {
		linuxTrayUpdater = installResidentTray(host, backend.statusItemPresentation(backend.recorderState()), showWindow, requestShutdown)
	}
	var ready atomic.Bool
	host.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		backend.configureUpdateInstall(requestShutdown)
		backend.setShutdownRequester(requestShutdown)
		emitter.setPublisher(func(name string, payload any) {
			host.Event.Emit(name, payload)
		})
		backend.pushApplicationMenuCopy()
		ready.Store(true)
		if linuxTrayUpdater != nil {
			backend.setStatusUpdater(linuxTrayUpdater)
			backend.updateStatus(backend.recorderState())
		} else if backend.system != nil {
			backend.setStatusUpdater(func(item platform.StatusItemState) error {
				return backend.system.SetStatusItem(ctx, item)
			})
			backend.updateStatus(backend.recorderState())
		}
		backend.loadDockPreference(ctx)
		reportActionError := func(err error) {
			showWindow()
			labels := backend.statusLabels.get()
			if presenter, ok := backend.system.(platform.StatusMessagePresenter); ok {
				if err := presenter.ShowStatusMessage(ctx, platform.StatusMessage{Title: labels.ActionFailedTitle, Message: nativeActionErrorMessage(err, labels), Button: labels.OK}); err != nil {
					log.Printf("native action feedback unavailable")
				}
				return
			}
			dialog := host.Dialog.Error().SetTitle(labels.ActionFailedTitle).SetMessage(nativeActionErrorMessage(err, labels))
			ok := dialog.AddButton(labels.OK)
			dialog.SetDefaultButton(ok).SetCancelButton(ok)
			dialog.Show()
		}
		if panelHost, ok := backend.system.(platform.StatusPanelHost); ok {
			panelHost.SetStatusPanelCallbacks(platform.StatusPanelCallbacks{
				Visibility: func(id uint64, visible bool) {
					if !visible {
						backend.closeStatusPanel(id)
						return
					}
					session := backend.openStatusPanel(ctx, id)
					go func() {
						if err := backend.pushStatusPanel(session); err != nil && session.ctx.Err() == nil {
							log.Printf("status panel refresh unavailable: %v", err)
						}
					}()
				},
				TogglePlan: func(id uint64, day string, blockID int64, previous string) {
					session := backend.statusPanelSession.Load()
					if session == nil || session.id != id {
						return
					}
					go func() {
						if err := backend.toggleStatusPanelPlan(session, day, blockID, previous); err != nil &&
							session.ctx.Err() == nil && !errors.Is(err, errStatusPanelPlanChanged) {
							reportActionError(err)
						}
					}()
				},
				ShowPlans: func(id uint64) {
					if backend.requestStatusPanelPlans(id) {
						go func() {
							showWindow()
							emitter.Emit(EventShowStatusPanelPlans, nil)
						}()
					}
				},
			})
		}
		// Reopen a backgrounded window; leave ordinary activation to the system.
		backend.setActivationAction(func() { backend.restoreOnActivation(showWindow) })
		backend.setStatusAction(func(action string) {
			switch action {
			case "open":
				showWindow()
			case "open_recordings":
				if backend.system == nil {
					return
				}
				dir, err := backend.GetRecordingDirectory()
				if err != nil {
					reportActionError(err)
					return
				}
				// The directory only exists after the first capture; create
				// it so the folder always opens instead of failing silently.
				if err := os.MkdirAll(dir, 0o755); err != nil {
					reportActionError(err)
					return
				}
				// Finder, not BrowserOpenURL: Wails' URL validator rejects the
				// file:// scheme outright, so a file URL never opens the folder.
				if err := backend.system.RevealPath(ctx, dir); err != nil {
					reportActionError(err)
				}
			case "quit":
				requestShutdown()
			case "toggle_pause", "pause_15", "pause_30", "pause_60", "pause_indefinite":
				if err := backend.runStatusRecordingAction(action); err != nil {
					reportActionError(err)
				}
			}
		})
		if goruntime.GOOS == "darwin" {
			// Wait for the didFinishLaunching notification observers on the main thread.
			application.InvokeSync(func() {})
			if backend.prepareLoginWindow(ctx, frontend.Assets) {
				if err := backend.enterBackground(ctx); err == nil {
					backend.setWindowHidden(true)
				} else {
					showWindow()
				}
			} else {
				showWindow()
			}
		}
		// After the status action is installed so the status item reflects
		// the state the auto-start produces.
		backend.maybeAutoStartRecording()
	})

	signalCtx, stopSignals := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stopSignals()
	go func() {
		<-signalCtx.Done()
		if ctx.Err() != nil {
			return
		}
		if ready.Load() {
			backend.requestSystemShutdown()
			return
		}
		backend.shutdown()
		cleanup()
		os.Exit(0)
	}()

	err = host.Run()
	if err != nil {
		return fmt.Errorf("run Daygo desktop shell: %w", err)
	}
	return nil
}
