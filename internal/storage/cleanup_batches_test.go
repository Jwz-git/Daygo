package storage

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Sparse anonymous media exercises real byte accounting without allocating GB
// of RAM or writing GB of test pixels. These are storage, not codec fixtures.
func seedCleanupSegment(t *testing.T, s *Store, root string, index int, size int64) (string, int64) {
	t.Helper()
	rel := fmt.Sprintf("segments/fixture-%04d.mp4", index)
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(size); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	id, err := s.Captures().Begin(ctx, rel, 0, time.Unix(100+int64(index), 0), nil, 16, 16, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Captures().Commit(ctx, id, size); err != nil {
		t.Fatal(err)
	}
	if err := s.Captures().AmortizeSegment(ctx, rel, size); err != nil {
		t.Fatal(err)
	}
	return rel, id
}
func noCleanupPause(ctx context.Context) error { return ctx.Err() }

func TestCleanupTargetHeadroom(t *testing.T) {
	const gib = int64(1 << 30)
	for _, tc := range []struct{ limit, want int64 }{{0, 0}, {-1, 0}, {1, 1}, {3 * gib, 2 * gib}, {2 * gib, gib}, {gib, gib / 2}, {gib / 2, gib / 4}, {1<<63 - 1, (1<<63 - 1) - gib}} {
		if got := cleanupTarget(tc.limit); got != tc.want {
			t.Errorf("limit=%d target=%d want=%d", tc.limit, got, tc.want)
		}
	}
}
func TestCleanupTriggersAboveThreeGiBAndFallsToTwo(t *testing.T) {
	s := openWriter(t, t.TempDir())
	root := t.TempDir()
	ctx := context.Background()
	const quarter = int64(1 << 28)
	var paths []string
	for i := 0; i < 12; i++ {
		p, _ := seedCleanupSegment(t, s, root, i, quarter)
		paths = append(paths, p)
	}
	got, err := s.cleanupRecordings(ctx, root, 3<<30, noCleanupPause)
	if err != nil || got.Deleted != 0 {
		t.Fatalf("at threshold: %+v %v", got, err)
	}
	p, _ := seedCleanupSegment(t, s, root, 12, quarter)
	paths = append(paths, p)
	got, err = s.cleanupRecordings(ctx, root, 3<<30, noCleanupPause)
	if err != nil || got.Deleted != 5 || got.FreedBytes != 5*quarter {
		t.Fatalf("cleanup: %+v %v", got, err)
	}
	usage, err := s.recordingsUsage(ctx)
	if err != nil || usage != 2<<30 {
		t.Fatalf("usage=%d %v", usage, err)
	}
	for i, p := range paths {
		_, err := os.Stat(filepath.Join(root, p))
		if i < 5 && !os.IsNotExist(err) {
			t.Fatalf("old segment %d survived", i)
		}
		if i >= 5 && err != nil {
			t.Fatalf("recent segment %d lost: %v", i, err)
		}
	}
	seedCleanupSegment(t, s, root, 13, quarter)
	got, err = s.cleanupRecordings(ctx, root, 3<<30, noCleanupPause)
	if err != nil || got.Deleted != 0 {
		t.Fatalf("retriggered inside headroom: %+v %v", got, err)
	}
}
func TestCleanupBatchesReleaseCaptureLockAndPreventOverlap(t *testing.T) {
	s := openWriter(t, t.TempDir())
	root := t.TempDir()
	ctx := context.Background()
	for i := 0; i < 96; i++ {
		seedCleanupSegment(t, s, root, i, 1000)
	}
	pauses := 0
	got, err := s.cleanupRecordings(ctx, root, 80000, func(ctx context.Context) error {
		pauses++
		if n := liveFrameCount(t, s); n != 64 {
			t.Fatalf("first batch left %d frames; want 64", n)
		}
		if !s.segmentMu.TryLock() {
			t.Fatal("capture lock held across batch pause")
		}
		s.segmentMu.Unlock()
		// Exercise actual registration/commit/finalization while cleanup is yielded.
		seedCleanupSegment(t, s, root, 100, 1000)
		if _, err := s.CleanupRecordings(ctx, root, 80000); !IsKind(err, KindBusy) {
			t.Fatalf("overlapping cleanup: %v", err)
		}
		return nil
	})
	if err != nil || pauses != 1 || got.Deleted != 57 {
		t.Fatalf("cleanup=%+v pauses=%d err=%v", got, pauses, err)
	}
	usage, _ := s.recordingsUsage(ctx)
	if usage != 40000 {
		t.Fatalf("usage=%d", usage)
	}
	if _, err := os.Stat(filepath.Join(root, "segments/fixture-0100.mp4")); err != nil {
		t.Fatal("new recording lost", err)
	}
}
func TestCleanupBatchByteBudget(t *testing.T) {
	s := openWriter(t, t.TempDir())
	root := t.TempDir()
	for i := 0; i < 4; i++ {
		seedCleanupSegment(t, s, root, i, 32<<20)
	}
	pauses := 0
	got, err := s.cleanupRecordings(context.Background(), root, 96<<20, func(context.Context) error {
		pauses++
		if n := liveFrameCount(t, s); n != 2 {
			t.Fatalf("byte batch left %d frames", n)
		}
		return nil
	})
	if err != nil || pauses != 1 || got.Deleted != 3 {
		t.Fatalf("cleanup=%+v pauses=%d err=%v", got, pauses, err)
	}
}
func TestCleanupCancellationBetweenBatches(t *testing.T) {
	s := openWriter(t, t.TempDir())
	root := t.TempDir()
	for i := 0; i < 96; i++ {
		seedCleanupSegment(t, s, root, i, 1000)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	got, err := s.cleanupRecordings(ctx, root, 80000, func(ctx context.Context) error { cancel(); return ctx.Err() })
	if !errors.Is(err, context.Canceled) || got.Deleted != 32 || liveFrameCount(t, s) != 64 {
		t.Fatalf("cleanup=%+v err=%v", got, err)
	}
	if _, err := os.Stat(filepath.Join(root, "segments/fixture-0032.mp4")); err != nil {
		t.Fatal("later batch deleted after cancellation", err)
	}
	// A canceled pass must release both locks for future maintenance/capture.
	if !s.cleanupMu.TryLock() {
		t.Fatal("cleanup lock leaked")
	}
	s.cleanupMu.Unlock()
	if !s.segmentMu.TryLock() {
		t.Fatal("capture lock leaked")
	}
	s.segmentMu.Unlock()
}
func TestCleanupRechecksProtectionBetweenBatches(t *testing.T) {
	s := openWriter(t, t.TempDir())
	root := t.TempDir()
	var ids []int64
	for i := 0; i < 96; i++ {
		_, id := seedCleanupSegment(t, s, root, i, 1000)
		ids = append(ids, id)
	}
	protected := false
	got, err := s.cleanupRecordings(context.Background(), root, 80000, func(ctx context.Context) error {
		if protected {
			return nil
		}
		protected = true
		if _, err := s.Analysis().CreateBatch(ctx, []AnalysisFrame{{ID: ids[32], CapturedAt: time.Unix(132, 0)}}, BatchPending, time.Now()); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Captures().Begin(ctx, "segments/fixture-0033.mp4", 1, time.Now(), nil, 16, 16, false); err != nil {
			t.Fatal(err)
		}
		return nil
	})
	if err != nil || got.Deleted != 56 {
		t.Fatalf("cleanup=%+v err=%v", got, err)
	}
	for _, i := range []int{32, 33} {
		if _, err := os.Stat(filepath.Join(root, fmt.Sprintf("segments/fixture-%04d.mp4", i))); err != nil {
			t.Fatalf("protected segment %d lost: %v", i, err)
		}
	}
}
func TestCleanupOrphanSweepYields(t *testing.T) {
	s := openWriter(t, t.TempDir())
	root := t.TempDir()
	for i := 0; i < 65; i++ {
		writeFileAt(t, filepath.Join(root, fmt.Sprintf("orphan-%03d.jpg", i)), 10, time.Now().Add(-2*time.Hour))
	}
	pauses := 0
	_, err := s.cleanupRecordings(context.Background(), root, 3<<30, func(context.Context) error {
		pauses++
		if !s.segmentMu.TryLock() {
			t.Fatal("orphan pause holds capture lock")
		}
		s.segmentMu.Unlock()
		return nil
	})
	if err != nil || pauses != 2 {
		t.Fatalf("pauses=%d err=%v", pauses, err)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatalf("orphans left=%d err=%v", len(entries), err)
	}
}

func TestCleanupBatchWaitCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := waitCleanupBatch(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("wait error=%v", err)
	}
}
