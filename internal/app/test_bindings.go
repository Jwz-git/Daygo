package app

import "github.com/Jwz-git/Daygo/internal/app/apperr"

// requireTestBindings refuses the test-only bindings (CaptureTest,
// OpenCaptureTestFolder, ClearHistoryData; PollSystemEvents returns nothing)
// in builds that ship without the test page. The frontend __DAYGO_TEST_TOOLS__
// flag only removes the page — the methods stay registered with Wails and
// callable from the WebView — so the refusal has to live on the Go side.
//
// testBindingsEnabled follows the frontend flag: on unless the build carries
// the production tag, with daygo_test_tools as the explicit QA opt-in that the
// desktop build scripts add for VITE_DAYGO_TEST_TOOLS=1.
func requireTestBindings() error {
	if testBindingsEnabled {
		return nil
	}
	return apperr.E(apperr.PermissionDenied, "test tools are not included in this build", nil)
}
