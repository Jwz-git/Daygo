package platform

import (
	"path"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

// CaptureRequest is the complete input for one screenshot attempt.
// Either SegmentDirectory (for HEVC segment append) or OutputPath (for legacy
// single-image capture) must be provided.
type CaptureRequest struct {
	OutputPath            string
	SegmentDirectory      string
	ImageFormat           CaptureImageFormat
	TargetHeight          int
	JPEGQuality           int
	ShowsCursor           bool
	BlockedApplicationIDs []string
}

// Validate checks platform-independent request bounds before an adapter touches
// the filesystem or invokes a native API.
func (r CaptureRequest) Validate() error {
	if r.SegmentDirectory != "" {
		if !filepath.IsAbs(r.SegmentDirectory) || len(r.SegmentDirectory) > 32768 || !utf8.ValidString(r.SegmentDirectory) {
			return &CaptureError{Code: CaptureInvalidArgument}
		}
	} else {
		if !filepath.IsAbs(r.OutputPath) || len(r.OutputPath) > 32768 || !utf8.ValidString(r.OutputPath) {
			return &CaptureError{Code: CaptureInvalidArgument}
		}
		extension := strings.ToLower(filepath.Ext(r.OutputPath))
		if extension != ".jpg" && extension != ".jpeg" {
			return &CaptureError{Code: CaptureInvalidArgument}
		}
	}
	if !r.ImageFormat.Valid() || r.TargetHeight < 1 || r.TargetHeight > 16384 {
		return &CaptureError{Code: CaptureInvalidArgument}
	}
	if r.JPEGQuality < 1 || r.JPEGQuality > 100 || len(r.BlockedApplicationIDs) > 4096 {
		return &CaptureError{Code: CaptureInvalidArgument}
	}
	totalIDBytes := 0
	for _, id := range r.BlockedApplicationIDs {
		if id == "" || len(id) > 4096 || !utf8.ValidString(id) {
			return &CaptureError{Code: CaptureInvalidArgument}
		}
		totalIDBytes += len(id)
		if totalIDBytes > 1<<20 {
			return &CaptureError{Code: CaptureInvalidArgument}
		}
	}
	return nil
}

// CaptureResult describes one completed call. A blocked segment append also
// returns the path, index and metadata of its redacted placeholder.
type CaptureResult struct {
	Outcome     CaptureOutcome
	CapturedAt  time.Time
	Width       int
	Height      int
	FileSize    int64
	SegmentPath string
	FrameIndex  int
}

// CapturePrivacyCompatibility is platform capability data, not a setting.
// Version is display-only; callers gate behavior on Supported.
type CapturePrivacyCompatibility struct {
	Platform     string
	Version      string
	Build        uint32
	MinimumBuild uint32
	Supported    bool
}

// CaptureError is the stable Go-facing classification of a failed screenshot.
// NativeCode is diagnostic only; callers branch on Code.
type CaptureError struct {
	Code       CaptureErrorCode
	NativeCode int64
}

func (e *CaptureError) Error() string {
	if e == nil {
		return "capture failed"
	}
	return "capture: " + string(e.Code)
}

// ValidSegmentPath reports whether value is a canonical relative path below a
// capture's SegmentDirectory. Resolution against that root is the caller's next
// check; an absolute path or traversal is never accepted from an adapter.
func ValidSegmentPath(value string) bool {
	if value == "" || strings.HasPrefix(value, "/") || strings.Contains(value, "\\") {
		return false
	}
	clean := path.Clean(value)
	return clean != "." && clean != ".." && !strings.HasPrefix(clean, "../") && clean == value
}

// DecodeRequest addresses one frame as (segment path, frame index). The
// EncodeRequest / EncodeResult shapes below stay provisional until video
// composition is decided (docs/09 §9.8 #8).
type DecodeRequest struct {
	SegmentPath  string
	FrameIndex   int
	MaxPixelSize int
}

type EncodeRequest struct {
	SegmentPath string
	FromFrame   int
	ToFrame     int
	OutputPath  string
}

type EncodeResult struct {
	OutputPath string
	Bytes      int64
}

type SegmentInfo struct {
	FrameCount int
	Width      int
	Height     int
	Readable   bool
}

type Display struct {
	ID      string
	Name    string
	Width   int
	Height  int
	Primary bool
}

// InputIdle is one reading of user presence.
type InputIdle struct {
	// Duration is the time since the last hardware input event.
	Duration time.Duration
	// DisplayHeldAwake reports that some process currently keeps the display
	// from sleeping, as video players, calls and slide shows do.
	DisplayHeldAwake bool
}

type AppInfo struct {
	ID   string
	Name string
}

// ApplicationIdentity is the display identity of one installed application
// bundle. IconPNG is a square PNG rendering of the bundle icon and may be nil:
// an application without a loadable icon still has a usable identity. Name and
// IconPNG are display data only — the privacy filter matches on ID.
type ApplicationIdentity struct {
	ID      string
	Name    string
	IconPNG []byte
}

// StatusItemState describes the public menu-bar surface. Labels are supplied
// by the app layer so the native adapter never owns product state or locale.
//
// The pause/resume region has two shapes. When PauseDurationsEnabled is true
// (the recorder is capturing), the adapter renders four duration items, inline
// on macOS and in a PauseMenuLabel submenu on Windows. Otherwise it renders PrimaryActionLabel as a
// single item — "start recording" when idle, "resume" when paused. Keeping the
// mapping in the app layer means the adapter neither knows the recorder states
// nor picks the copy for them.
type StatusItemState struct {
	Visible         bool
	Icon            StatusItemIcon
	Title           string
	Tooltip         string
	OpenLabel       string
	RecordingsLabel string
	QuitLabel       string

	PauseDurationsEnabled bool
	PauseMenuLabel        string
	Pause15Label          string
	Pause30Label          string
	Pause60Label          string
	PauseIndefiniteLabel  string

	PrimaryActionLabel   string
	PrimaryActionEnabled bool
}

type Notification struct {
	ID        string
	Title     string
	Body      string
	DeliverAt *time.Time
}

// ApplicationMenuLabels translates host-owned menu items without replacing
// their native targets, responder-chain actions or keyboard shortcuts.
type ApplicationMenuLabels struct {
	Hide          string `json:"hide"`
	HideOthers    string `json:"hideOthers"`
	ShowAll       string `json:"showAll"`
	Quit          string `json:"quit"`
	Edit          string `json:"edit"`
	Undo          string `json:"undo"`
	Redo          string `json:"redo"`
	Cut           string `json:"cut"`
	Copy          string `json:"copy"`
	Paste         string `json:"paste"`
	PasteMatch    string `json:"pasteMatch"`
	Delete        string `json:"delete"`
	SelectAll     string `json:"selectAll"`
	Speech        string `json:"speech"`
	StartSpeaking string `json:"startSpeaking"`
	StopSpeaking  string `json:"stopSpeaking"`
	Window        string `json:"window"`
	Minimize      string `json:"minimize"`
	Zoom          string `json:"zoom"`
	FullScreen    string `json:"fullScreen"`
}

// UpdateWindowLabels is the copy of the window an UpdateWindowSink draws. The
// native driver (darwin/sparkle/updater_user_driver.m) reads the same keys.
type UpdateWindowLabels struct {
	WindowTitle      string `json:"windowTitle"`
	PermissionTitle  string `json:"permissionTitle"`
	PermissionBody   string `json:"permissionBody"`
	PermissionAllow  string `json:"permissionAllow"`
	PermissionDeny   string `json:"permissionDeny"`
	CheckingTitle    string `json:"checkingTitle"`
	AvailableTitle   string `json:"availableTitle"`
	AvailableBody    string `json:"availableBody"`
	DownloadedBody   string `json:"downloadedBody"`
	ManualBody       string `json:"manualBody"`
	ReleaseNotes     string `json:"releaseNotes"`
	AutoDownload     string `json:"autoDownload"`
	Download         string `json:"download"`
	Install          string `json:"install"`
	InstallRelaunch  string `json:"installRelaunch"`
	Later            string `json:"later"`
	InstallOnQuit    string `json:"installOnQuit"`
	Skip             string `json:"skip"`
	DownloadingTitle string `json:"downloadingTitle"`
	ExtractingTitle  string `json:"extractingTitle"`
	ReadyTitle       string `json:"readyTitle"`
	ReadyBody        string `json:"readyBody"`
	InstallingTitle  string `json:"installingTitle"`
	UpToDateTitle    string `json:"upToDateTitle"`
	UnavailableTitle string `json:"unavailableTitle"`
	ErrorTitle       string `json:"errorTitle"`
	ErrorBody        string `json:"errorBody"`
	// SaveFailedBody explains a restart that was called off because the
	// recording in progress could not be finalized.
	SaveFailedBody string `json:"saveFailedBody"`
	Cancel         string `json:"cancel"`
	Close          string `json:"close"`
}

type StatusMessage struct {
	Title   string `json:"title"`
	Message string `json:"message"`
	Button  string `json:"button"`
}

type StatusPanelCallbacks struct {
	Visibility func(sessionID uint64, visible bool)
	TogglePlan func(sessionID uint64, day string, blockID int64, previous string)
	ShowPlans  func(sessionID uint64)
}

// StatusPanelSnapshot is the complete presentation payload for a native
// status-bar popover. All dates, durations, ordering, truncation and localized
// strings are computed in Go so the native view stays stateless and locale-free.
type StatusPanelSnapshot struct {
	LogicalDay string `json:"logicalDay"`
	DayBadge   string `json:"dayBadge"`

	Pause15Short         string `json:"pause15Short"`
	Pause30Short         string `json:"pause30Short"`
	Pause60Short         string `json:"pause60Short"`
	PauseIndefiniteShort string `json:"pauseIndefiniteShort"`
	QuitShort            string `json:"quitShort"`

	ShowSummary        bool    `json:"showSummary"`
	FocusCaption       string  `json:"focusCaption"`
	FocusValue         string  `json:"focusValue"`
	FocusProgress      float64 `json:"focusProgress"`
	FocusFulfilled     bool    `json:"focusFulfilled"`
	ShowProgressBar    bool    `json:"showProgressBar"`
	ShowDistraction    bool    `json:"showDistraction"`
	DistractionCaption string  `json:"distractionCaption"`
	DistractionValue   string  `json:"distractionValue"`
	DistractionOver    bool    `json:"distractionOver"`

	PlanSectionTitle string                `json:"planSectionTitle"`
	PlanCountText    string                `json:"planCountText"`
	Plans            []StatusPanelPlanItem `json:"plans"`
	MorePlansText    string                `json:"morePlansText"`
	CanTogglePlans   bool                  `json:"canTogglePlans"`
}

// StatusPanelPlanItem is one prioritized plan row in the status-bar popover.
type StatusPanelPlanItem struct {
	ID        int64  `json:"id"`
	TimeRange string `json:"timeRange"`
	Title     string `json:"title"`
	Status    string `json:"status"`
	Active    bool   `json:"active"`
	Badge     string `json:"badge"`
}

// StatusItemIcon is a presentation choice, independent of recorder state.
type StatusItemIcon uint32

const (
	StatusIconInactive StatusItemIcon = iota
	StatusIconBusy
	StatusIconActive
	StatusIconPaused
	StatusIconWarning
)

type SystemEvent struct {
	Kind SystemEventKind
	At   time.Time
	Data SystemEventData
}

type SystemEventData struct {
	DeepLinkURL    *string
	StatusItemID   *string
	NotificationID *string
}

type UpdaterState struct {
	Automatic        bool
	Checking         bool
	AvailableVersion *string
	LastCheckedAt    *time.Time
}

type UpdaterEvent struct {
	State UpdaterState
	Err   error
}
