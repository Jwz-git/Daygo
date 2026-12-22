//go:build darwin && cgo

package darwin

/*
#cgo CFLAGS: -I${SRCDIR}/../../../native/include
#cgo LDFLAGS: -L${SRCDIR}/../../../build/native/darwin/universal -ldaygo_capture -framework Foundation -framework AppKit -framework ServiceManagement -framework WebKit -framework SwiftUI -framework IOKit
#include <stdlib.h>
#include "daygo_system.h"
#include "daygo_status_item.h"
#include "daygo_status_panel.h"
extern void dgSystemEvent(uint32_t kind, int64_t atUnixNS, void *userData);
extern void dgStatusItemAction(uint32_t action, void *userData);
extern void dgStatusPanelVisibility(uint64_t sessionID, uint32_t visible, void *userData);
extern void dgStatusPanelTogglePlan(uint64_t sessionID, char *day, int64_t blockID, char *previous, void *userData);
extern void dgStatusPanelShowPlans(uint64_t sessionID, void *userData);

static inline void daygoForwardPanelToggle(uint64_t sessionID, const char *day,
    int64_t blockID, const char *previous, void *userData) {
    dgStatusPanelTogglePlan(sessionID, (char *)day, blockID, (char *)previous, userData);
}
static inline void daygoInstallPanelCallbacks(void) {
    dg_status_panel_set_callbacks(DG_STATUS_PANEL_ABI_MAJOR, dgStatusPanelVisibility,
        daygoForwardPanelToggle, dgStatusPanelShowPlans, NULL);
}
*/
import "C"

import (
	"encoding/json"
	"fmt"
	"github.com/Jwz-git/Daygo/internal/platform"
	"strings"
	"sync"
	"unsafe"
)

var activeSystem struct {
	sync.Mutex
	value *System
}

func systemStart() error {
	if code := C.dg_system_start(C.DG_SYSTEM_ABI_MAJOR, (C.dg_system_event_callback_v1)(C.dgSystemEvent), nil); code != 0 {
		return fmt.Errorf("system ABI start failed: %d", code)
	}
	return nil
}
func (*System) AttachMainWindow(window unsafe.Pointer) { C.dg_main_window_attach(window) }
func (*System) PrepareMainWindowRelease(window unsafe.Pointer) {
	C.dg_main_window_prepare_release(window)
}

func loginItemLaunch() ([]string, bool) {
	p := C.dg_login_launch_languages()
	if p == nil {
		return nil, false
	}
	defer C.free(unsafe.Pointer(p))
	return strings.Fields(C.GoString(p)), true
}
func systemStop() { C.dg_system_stop() }

func queryInputIdle() (seconds float64, displayHeldAwake bool, err error) {
	var idle C.double
	var held C.uint32_t
	if code := C.dg_input_idle_query(&idle, &held); code != 0 {
		return 0, false, fmt.Errorf("input idle ABI failed: %d", int32(code))
	}
	return float64(idle), held != 0, nil
}

func relaunch() error {
	if code := C.dg_relaunch(); code != 0 {
		return fmt.Errorf("relaunch ABI failed: %d", int32(code))
	}
	return nil
}

func queryScreenRecordingPermission() (platform.PermissionState, error) {
	switch code := C.dg_screen_recording_permission_query(); code {
	case C.DG_PERMISSION_GRANTED:
		return platform.PermissionGranted, nil
	case C.DG_PERMISSION_DENIED:
		return platform.PermissionDenied, nil
	case C.DG_PERMISSION_NOT_DETERMINED:
		return platform.PermissionNotDetermined, nil
	default:
		return "", fmt.Errorf("screen recording permission query failed: %d", int32(code))
	}
}

func requestScreenRecordingPermission() error {
	if code := C.dg_screen_recording_permission_request(); code != 0 {
		return fmt.Errorf("screen recording permission request failed: %d", int32(code))
	}
	return nil
}

func openSystemSettings(pane platform.SettingsPane) error {
	var native C.uint32_t
	switch pane {
	case platform.PaneScreenRecording:
		native = C.uint32_t(C.DG_SETTINGS_PANE_SCREEN_RECORDING)
	case platform.PaneNotifications:
		native = C.uint32_t(C.DG_SETTINGS_PANE_NOTIFICATIONS)
	case platform.PaneLoginItems:
		native = C.uint32_t(C.DG_SETTINGS_PANE_LOGIN_ITEMS)
	default:
		return fmt.Errorf("open system settings: unknown pane %q", pane)
	}
	if code := C.dg_open_system_settings(native); code != 0 {
		return fmt.Errorf("open system settings ABI failed: %d", int32(code))
	}
	return nil
}

func queryLaunchAtLogin() (bool, error) {
	switch code := C.dg_launch_at_login_query(); code {
	case C.DG_LAUNCH_AT_LOGIN_ENABLED:
		return true, nil
	case C.DG_LAUNCH_AT_LOGIN_REQUIRES_APPROVAL, C.DG_LAUNCH_AT_LOGIN_NOT_REGISTERED, C.DG_LAUNCH_AT_LOGIN_NOT_FOUND, C.DG_LAUNCH_AT_LOGIN_UNSUPPORTED:
		return false, nil
	default:
		return false, fmt.Errorf("launch-at-login query failed: %d", int32(code))
	}
}

func setLaunchAtLogin(enabled bool) error {
	var flag C.uint32_t
	if enabled {
		flag = 1
	}
	if code := C.dg_launch_at_login_set(flag); code != 0 {
		return fmt.Errorf("launch-at-login set failed: %d", int32(code))
	}
	return nil
}

func setActivationPolicy(p platform.ActivationPolicy) error {
	var policy C.uint32_t
	switch p {
	case platform.ActivationRegular:
		policy = C.uint32_t(C.DG_ACTIVATION_REGULAR)
	case platform.ActivationAccessory:
		policy = C.uint32_t(C.DG_ACTIVATION_ACCESSORY)
	case platform.ActivationProhibited:
		policy = C.uint32_t(C.DG_ACTIVATION_PROHIBITED)
	default:
		return fmt.Errorf("set activation policy: unknown policy %q", p)
	}
	if code := C.dg_activation_policy_set(policy); code != 0 {
		return fmt.Errorf("activation policy ABI set failed: %d", code)
	}
	return nil
}

//export dgSystemEvent
func dgSystemEvent(kind C.uint32_t, at C.int64_t, _ unsafe.Pointer) {
	activeSystem.Lock()
	s := activeSystem.value
	activeSystem.Unlock()
	if s != nil {
		s.push(uint32(kind), int64(at))
	}
}
func setStatusItem(state platform.StatusItemState) error {
	title := C.CString(state.Title)
	tooltip := C.CString(state.Tooltip)
	open := C.CString(state.OpenLabel)
	recordings := C.CString(state.RecordingsLabel)
	quit := C.CString(state.QuitLabel)
	pauseMenu := C.CString(state.PauseMenuLabel)
	pause15 := C.CString(state.Pause15Label)
	pause30 := C.CString(state.Pause30Label)
	pause60 := C.CString(state.Pause60Label)
	pauseIndefinite := C.CString(state.PauseIndefiniteLabel)
	primary := C.CString(state.PrimaryActionLabel)
	defer C.free(unsafe.Pointer(title))
	defer C.free(unsafe.Pointer(tooltip))
	defer C.free(unsafe.Pointer(open))
	defer C.free(unsafe.Pointer(recordings))
	defer C.free(unsafe.Pointer(quit))
	defer C.free(unsafe.Pointer(pauseMenu))
	defer C.free(unsafe.Pointer(pause15))
	defer C.free(unsafe.Pointer(pause30))
	defer C.free(unsafe.Pointer(pause60))
	defer C.free(unsafe.Pointer(pauseIndefinite))
	defer C.free(unsafe.Pointer(primary))
	native := C.dg_status_item_state_v1{
		visible:                 C.uint32_t(boolToUint(state.Visible)),
		icon:                    C.uint32_t(state.Icon),
		pause_durations_enabled: C.uint32_t(boolToUint(state.PauseDurationsEnabled)),
		primary_action_enabled:  C.uint32_t(boolToUint(state.PrimaryActionEnabled)),
		title:                   title,
		tooltip:                 tooltip,
		open_label:              open,
		recordings_label:        recordings,
		quit_label:              quit,
		pause_menu_label:        pauseMenu,
		pause_15_label:          pause15,
		pause_30_label:          pause30,
		pause_60_label:          pause60,
		pause_indefinite_label:  pauseIndefinite,
		primary_action_label:    primary,
	}
	if code := C.dg_status_item_set(C.DG_STATUS_ITEM_ABI_MAJOR, &native, (C.dg_status_item_action_callback_v1)(C.dgStatusItemAction), nil); code != 0 {
		return fmt.Errorf("status item ABI set failed: %d", code)
	}
	return nil
}
func stopStatusItem()                    { C.dg_status_item_stop() }
func statusItemAvailable() (bool, error) { return C.dg_status_item_is_available() == 1, nil }
func setStatusPanelCallbacks()           { C.daygoInstallPanelCallbacks() }
func setStatusPanel(sessionID uint64, panel platform.StatusPanelSnapshot) error {
	encoded, err := json.Marshal(panel)
	if err != nil {
		return fmt.Errorf("encode status panel: %w", err)
	}
	value := C.CString(string(encoded))
	defer C.free(unsafe.Pointer(value))
	if code := C.dg_status_panel_set(C.DG_STATUS_PANEL_ABI_MAJOR, C.uint64_t(sessionID), value); code != 0 {
		return fmt.Errorf("status panel ABI failed: %d", int32(code))
	}
	return nil
}
func setApplicationMenuLabels(labels platform.ApplicationMenuLabels) error {
	encoded, err := json.Marshal(labels)
	if err != nil {
		return fmt.Errorf("encode application menu labels: %w", err)
	}
	value := C.CString(string(encoded))
	defer C.free(unsafe.Pointer(value))
	if code := C.dg_application_menu_labels_set(C.DG_SYSTEM_ABI_MAJOR, value); code != 0 {
		return fmt.Errorf("application menu labels ABI failed: %d", int32(code))
	}
	return nil
}
func showStatusMessage(message platform.StatusMessage) error {
	encoded, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("encode status message: %w", err)
	}
	value := C.CString(string(encoded))
	defer C.free(unsafe.Pointer(value))
	if code := C.dg_status_message_show(C.DG_SYSTEM_ABI_MAJOR, value); code != 0 {
		return fmt.Errorf("status message ABI failed: %d", int32(code))
	}
	return nil
}
func boolToUint(v bool) uint32 {
	if v {
		return 1
	}
	return 0
}

//export dgStatusItemAction
func dgStatusItemAction(action C.uint32_t, _ unsafe.Pointer) {
	activeSystem.Lock()
	s := activeSystem.value
	activeSystem.Unlock()
	if s == nil {
		return
	}
	// statusActionID is the single source of truth for which codes are valid;
	// an unrecognized code yields a nil ID and is dropped by pushAction.
	if statusActionID(uint32(action)) == nil {
		return
	}
	s.pushAction(platform.EventStatusItemClick, uint32(action))
}

func statusPanelCallbacks() platform.StatusPanelCallbacks {
	activeSystem.Lock()
	s := activeSystem.value
	activeSystem.Unlock()
	if s == nil {
		return platform.StatusPanelCallbacks{}
	}
	return s.currentPanelCallbacks()
}

//export dgStatusPanelVisibility
func dgStatusPanelVisibility(sessionID C.uint64_t, visible C.uint32_t, _ unsafe.Pointer) {
	if callback := statusPanelCallbacks().Visibility; callback != nil {
		callback(uint64(sessionID), visible != 0)
	}
}

//export dgStatusPanelTogglePlan
func dgStatusPanelTogglePlan(sessionID C.uint64_t, day *C.char, blockID C.int64_t, previous *C.char, _ unsafe.Pointer) {
	if callback := statusPanelCallbacks().TogglePlan; callback != nil {
		callback(uint64(sessionID), C.GoString(day), int64(blockID), C.GoString(previous))
	}
}

//export dgStatusPanelShowPlans
func dgStatusPanelShowPlans(sessionID C.uint64_t, _ unsafe.Pointer) {
	if callback := statusPanelCallbacks().ShowPlans; callback != nil {
		callback(uint64(sessionID))
	}
}
