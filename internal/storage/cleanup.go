package storage

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"time"
)

// CleanupResult reports what one recordings-cleanup pass did.
type CleanupResult struct {
	// Deleted counts screenshots whose soft-delete committed. File removal is best-effort.
	Deleted int
	// FreedBytes is the logical file_size removed from live rows, not confirmed disk reclamation.
	FreedBytes int64
	// SkippedRented counts all live frames when a completed pass remains above
	// target. This legacy field includes protected frames and recordings added
	// after the candidate snapshot; it is not an exact rental count.
	SkippedRented int
}

// cleanupStaleFileAge gates the orphan sweep. A file under the recordings root
// that no database row references is a crash leftover of the two-phase delete;
// one hour of age keeps the sweep away from any window where the recorder is
// still writing a frame whose pending intent has not landed yet.
const (
	cleanupStaleFileAge        = time.Hour
	cleanupHeadroomBytes int64 = 1 << 30
	cleanupBatchBytes    int64 = 64 << 20
	cleanupBatchSegments       = 32
	cleanupBatchDelay          = 100 * time.Millisecond
)

// Small quotas retain at least half their limit before whole-segment rounding.
func cleanupTarget(limit int64) int64 {
	if limit <= 0 {
		return 0
	}
	return limit - min(cleanupHeadroomBytes, limit/2)
}

func waitCleanupBatch(ctx context.Context) error {
	timer := time.NewTimer(cleanupBatchDelay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return ctx.Err()
	}
}

// CleanupRecordings starts above limitBytes and falls to cleanupTarget(limitBytes) by
// deleting the oldest frames first — the DB-9 boundary (docs/08 §8.4) and the
// rules of docs/03 §3.6:
//
//   - usage is SUM(file_size) over live screenshots rows, never a directory
//     scan (03 §3.4: file_size is the per-frame share of storage);
//   - pending/blocked capture files and open MP4 containers are never candidates,
//     nor is any frame rented by a pending or processing batch;
//   - deletion is two-phase so a crash cannot leave a live row pointing at a
//     missing file: the rows are soft-deleted first (the intent), then the
//     files go outside any transaction;
//   - timeline cards are untouched — after cleanup the user still sees what
//     they did in that span, just with no frames to view.
//
// Cleanup groups all frames by segment_path. limitBytes <= 0 is a no-op.
func (s *Store) CleanupRecordings(ctx context.Context, root string, limitBytes int64) (CleanupResult, error) {
	return s.cleanupRecordings(ctx, root, limitBytes, waitCleanupBatch)
}

// pause implements the batch delay; fixtures can exercise interleavings
// deterministically at the same lock-free boundary without wall-clock sleeps.
func (s *Store) cleanupRecordings(ctx context.Context, root string, limitBytes int64, pause func(context.Context) error) (CleanupResult, error) {
	var result CleanupResult
	if err := ctx.Err(); err != nil {
		return result, err
	}
	if s == nil {
		return result, newError(KindEnvironment, "cleanup: no store")
	}
	if err := s.requireWritable("cleanup"); err != nil {
		return result, err
	}
	if limitBytes <= 0 {
		// 0 is the documented "no limit": nothing to enforce.
		return result, nil
	}
	// A second caller must not perform a second headroom reduction while a
	// previous pass is yielded. This mutex never serializes recording itself.
	if !s.cleanupMu.TryLock() {
		return result, newError(KindBusy, "recording cleanup already running")
	}
	defer s.cleanupMu.Unlock()
	result, err := s.cleanupSegments(ctx, root, limitBytes, pause)
	if err != nil {
		return result, err
	}
	// A failed removal or an abandoned capture can leave files unreferenced
	// even while usage is below the limit. Walk without the capture lock.
	return result, s.sweepOrphanFiles(ctx, root, pause)
}

func (s *Store) cleanupSegments(ctx context.Context, root string, limitBytes int64, pause func(context.Context) error) (CleanupResult, error) {
	var result CleanupResult
	// Query candidates once. New recordings are not pulled into this pass.
	s.segmentMu.Lock()
	usage, err := s.recordingsUsage(ctx)
	var candidates []cleanupSegment
	if err == nil && usage > limitBytes {
		candidates, err = s.cleanupCandidates(ctx)
	}
	s.segmentMu.Unlock()
	if err != nil || usage <= limitBytes {
		return result, err
	}
	target := cleanupTarget(limitBytes)
	for len(candidates) > 0 {
		batch, consumed, reached, err := s.cleanupSegmentBatch(ctx, root, candidates, target)
		result.Deleted += batch.Deleted
		result.FreedBytes += batch.FreedBytes
		if err != nil {
			return result, err
		}
		candidates = candidates[consumed:]
		if reached || len(candidates) == 0 {
			break
		}
		if err := pause(ctx); err != nil {
			return result, err
		}
	}
	usage, err = s.recordingsUsage(ctx)
	if err != nil {
		return result, err
	}
	if usage > target {
		result.SkippedRented, err = s.remainingOverLimit(ctx)
	}
	return result, err
}

// Hold the capture lock only for one bounded batch. Revalidate open segments
// here, and DB leases in softDeleteSegments, because the snapshot can be stale.
func (s *Store) cleanupSegmentBatch(ctx context.Context, root string, candidates []cleanupSegment, target int64) (result CleanupResult, consumed int, reached bool, err error) {
	s.segmentMu.Lock()
	defer s.segmentMu.Unlock()
	if err := ctx.Err(); err != nil {
		return result, 0, false, err
	}
	usage, err := s.recordingsUsage(ctx)
	if err != nil {
		return result, 0, false, err
	}
	if usage <= target {
		return result, 0, true, nil
	}
	var selected []cleanupSegment
	var planned int64
	for _, seg := range candidates {
		if len(selected) >= cleanupBatchSegments || planned >= usage-target {
			break
		}
		if _, open := s.openSegments[seg.segmentPath]; open {
			consumed++
			continue
		}
		if len(selected) > 0 && seg.fileSize > cleanupBatchBytes-planned {
			break
		}
		consumed++
		selected = append(selected, seg)
		planned += seg.fileSize
	}
	if len(selected) > 0 {
		deleted, freed, removed, err := s.softDeleteSegments(ctx, selected)
		if err != nil {
			return result, consumed, false, err
		}
		result.Deleted, result.FreedBytes = deleted, freed
		// Commit deletion intent before filesystem I/O. A canceled or failed removal
		// leaves a recoverable orphan, never a live reference to a removed file.
		for _, seg := range removed {
			if err := ctx.Err(); err != nil {
				return result, consumed, false, err
			}
			if seg.segmentPath != "" {
				_ = os.Remove(filepath.Join(root, filepath.FromSlash(seg.segmentPath)))
			}
		}
	}
	usage, err = s.recordingsUsage(ctx)
	return result, consumed, usage <= target, err
}

// remainingOverLimit counts all live frames when the cleanup target is unmet.
func (s *Store) remainingOverLimit(ctx context.Context) (int, error) {
	var n int
	err := s.Read(ctx, "cleanup remaining", func(ctx context.Context, tx *sql.Tx) error {
		return tx.QueryRowContext(ctx,
			"SELECT COUNT(*) FROM screenshots WHERE is_deleted = 0").Scan(&n)
	})
	return n, err
}

type cleanupSegment struct {
	segmentPath string
	oldestAt    int64
	fileSize    int64
}

// recordingsUsage mirrors Stats.RecordingsBytes: SUM over live rows.
func (s *Store) recordingsUsage(ctx context.Context) (int64, error) {
	var usage int64
	err := s.Read(ctx, "cleanup usage", func(ctx context.Context, tx *sql.Tx) error {
		return tx.QueryRowContext(ctx,
			"SELECT COALESCE(SUM(file_size), 0) FROM screenshots WHERE is_deleted = 0",
		).Scan(&usage)
	})
	return usage, err
}

// cleanupCandidates lists deletable segments oldest-first: live rows grouped by
// segment_path that are neither a pending capture's active segment nor rented by
// a pending or processing analysis batch.
func (s *Store) cleanupCandidates(ctx context.Context) ([]cleanupSegment, error) {
	var out []cleanupSegment
	err := s.Read(ctx, "cleanup candidates", func(ctx context.Context, tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `
			WITH protected(path) AS (
			    SELECT relative_path FROM pending_captures WHERE state IN ('pending', 'blocked')
			    UNION
			    SELECT s2.segment_path FROM analysis_batches b
			    JOIN batch_screenshots bs ON bs.batch_id = b.id
			    JOIN screenshots s2 ON s2.id = bs.screenshot_id
			    WHERE b.status IN ('pending', 'processing')
			)
			SELECT s.segment_path, MIN(s.captured_at) AS oldest_at, SUM(s.file_size) AS total_size
			FROM screenshots s
			WHERE s.is_deleted = 0
			  AND s.file_size IS NOT NULL
			  AND s.segment_path NOT IN (SELECT path FROM protected)
			GROUP BY s.segment_path
			ORDER BY oldest_at ASC, s.segment_path ASC`)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var seg cleanupSegment
			if err := rows.Scan(&seg.segmentPath, &seg.oldestAt, &seg.fileSize); err != nil {
				return wrap("scan cleanup candidate", err)
			}
			if _, open := s.openSegments[seg.segmentPath]; open {
				continue
			}
			out = append(out, seg)
		}
		return rows.Err()
	})
	return out, err
}

func (s *Store) softDeleteSegments(ctx context.Context, segments []cleanupSegment) (deleted int, freed int64, removed []cleanupSegment, err error) {
	err = s.Write(ctx, "cleanup soft-delete segments", func(ctx context.Context, tx *sql.Tx) error {
		for _, seg := range segments {
			// Batch membership may change after candidate discovery. Recheck in
			// the same write transaction that deletes rows, and return only paths
			// actually deleted to the physical-removal phase.
			var protected bool
			if err := tx.QueryRowContext(ctx, `SELECT
				EXISTS(SELECT 1 FROM pending_captures WHERE relative_path=? AND state IN ('pending','blocked'))
				OR EXISTS(SELECT 1 FROM batch_screenshots bs
					JOIN analysis_batches b ON b.id=bs.batch_id
					JOIN screenshots s ON s.id=bs.screenshot_id
					WHERE s.segment_path=? AND b.status IN ('pending','processing'))`,
				seg.segmentPath, seg.segmentPath).Scan(&protected); err != nil {
				return wrap("recheck segment protection", err)
			}
			if protected {
				continue
			}
			var segFreed int64
			if err := tx.QueryRowContext(ctx,
				"SELECT COALESCE(SUM(file_size), 0) FROM screenshots WHERE segment_path = ? AND is_deleted = 0", seg.segmentPath).Scan(&segFreed); err != nil {
				return wrap("sum segment file size", err)
			}
			res, execErr := tx.ExecContext(ctx,
				"UPDATE screenshots SET is_deleted = 1 WHERE segment_path = ? AND is_deleted = 0", seg.segmentPath)
			if execErr != nil {
				return wrap("soft-delete segment", execErr)
			}
			if n, rowsErr := res.RowsAffected(); rowsErr == nil && n > 0 {
				deleted += int(n)
				freed += segFreed
				removed = append(removed, seg)
			}
		}
		return nil
	})
	return deleted, freed, removed, err
}

// sweepOrphanFiles removes files under root that no database row claims
// anymore — crash leftovers from a cleanup that died between its phases, or
// from a deleted row whose file removal never ran. Files a pending capture
// may still be writing, and anything young, are left alone. Best-effort: one
// unreadable entry never fails the pass, the next one retries.
func (s *Store) sweepOrphanFiles(ctx context.Context, root string, pause func(context.Context) error) error {
	referenced := make(map[string]bool)
	s.segmentMu.Lock()
	for segment := range s.openSegments {
		referenced[segment] = true
	}
	s.segmentMu.Unlock()
	if err := s.Read(ctx, "cleanup sweep refs", func(ctx context.Context, tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `
			SELECT segment_path FROM screenshots WHERE is_deleted = 0
			UNION
			SELECT relative_path FROM pending_captures WHERE state IN ('pending', 'blocked')`)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var p string
			if err := rows.Scan(&p); err != nil {
				return wrap("scan sweep refs", err)
			}
			referenced[p] = true
		}
		return rows.Err()
	}); err != nil {
		return err
	}

	staleBefore := s.now().Add(-cleanupStaleFileAge)
	attempts := 0
	return filepath.WalkDir(root, func(p string, entry os.DirEntry, walkErr error) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if walkErr != nil || entry.IsDir() {
			return nil
		}
		rel, relErr := filepath.Rel(root, p)
		if relErr != nil {
			return nil
		}
		segment := filepath.ToSlash(rel)
		if referenced[segment] {
			return nil
		}
		info, infoErr := entry.Info()
		if infoErr != nil || info.ModTime().After(staleBefore) {
			return nil
		}
		if attempts == cleanupBatchSegments {
			if err := pause(ctx); err != nil {
				return err
			}
			attempts = 0
		}
		attempts++
		return s.removeStaleOrphan(ctx, p, segment, info, staleBefore)
	})
}

func (s *Store) removeStaleOrphan(ctx context.Context, path, segment string, seen os.FileInfo, staleBefore time.Time) error {
	// Capture may register a segment after the snapshot. Recheck before
	// removal under the same lock that protects Begin and AmortizeSegment.
	s.segmentMu.Lock()
	defer s.segmentMu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, open := s.openSegments[segment]; open {
		return nil
	}
	var referenced bool
	if err := s.Read(ctx, "recheck orphan references", func(ctx context.Context, tx *sql.Tx) error {
		return tx.QueryRowContext(ctx, `SELECT
			EXISTS(SELECT 1 FROM screenshots WHERE segment_path = ? AND is_deleted = 0)
			OR EXISTS(SELECT 1 FROM pending_captures WHERE relative_path = ? AND state IN ('pending', 'blocked'))`,
			segment, segment).Scan(&referenced)
	}); err != nil || referenced {
		return err
	}
	if current, err := os.Lstat(path); err == nil && os.SameFile(seen, current) && !current.ModTime().After(staleBefore) {
		_ = os.Remove(path)
	}
	return nil
}
