package app

import (
	"context"
	"github.com/Jwz-git/Daygo/internal/platform"
	"github.com/Jwz-git/Daygo/internal/platform/fake"
	"testing"
)

type capturePermissionFixture struct {
	inner      *fake.Capture
	permission platform.PermissionState
	err        error
}

func (c capturePermissionFixture) ScreenRecordingPermission(context.Context) (platform.PermissionState, error) {
	return c.permission, c.err
}
func TestCapturePermissionWithoutSystem(t *testing.T) {
	b := NewBackend(nil, nil)
	b.setCapture(capturePermissionFixture{inner: fake.NewCapture(), permission: platform.PermissionGranted})
	got, err := b.GetPermissionState()
	if err != nil || got.ScreenRecording != "granted" || got.CanRequest || got.Notifications != "denied" {
		t.Fatalf("permissions: %+v %v", got, err)
	}
	permission, err := b.recordingPermission()
	if err != nil || permission != "granted" {
		t.Fatalf("recording: %s %v", permission, err)
	}
	b.setCapture(capturePermissionFixture{inner: fake.NewCapture(), err: &platform.CaptureError{Code: platform.CaptureUnsupported}})
	if _, err := b.GetPermissionState(); err == nil {
		t.Fatal("missing extension reported granted")
	}
}

func (c capturePermissionFixture) Capture(ctx context.Context, req platform.CaptureRequest) (platform.CaptureResult, error) {
	return c.inner.Capture(ctx, req)
}

func TestRecordingStateSurvivesCapturePermissionFailure(t *testing.T) {
	b := newBackend(systemClock{}, nil, nil, true, true)
	b.setCapture(capturePermissionFixture{inner: fake.NewCapture(), err: &platform.CaptureError{Code: platform.CaptureUnsupported}})
	got, err := b.GetRecordingState()
	if err != nil {
		t.Fatal(err)
	}
	if got.State != RecordingStateIdle || got.Permission != "unknown" || !got.IsCaptureOwner || got.Reason == nil || *got.Reason != "capture_unsupported" {
		t.Fatalf("lost recorder state: %+v", got)
	}
	b.setCapture(capturePermissionFixture{inner: fake.NewCapture(), permission: platform.PermissionGranted})
	got, err = b.GetRecordingState()
	if err != nil || got.Permission != "granted" || got.Reason != nil {
		t.Fatalf("recovery: %+v %v", got, err)
	}
}
