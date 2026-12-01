package analysis

import (
	"slices"

	"github.com/Jwz-git/Daygo/internal/storage"
)

// Cache only local transcription results and group boundaries. Complete batch
// observations still become visible in the repository in one transaction.
type pendingTranscription struct {
	batch    storage.Batch
	frames   []storage.AnalysisFrame
	groups   []transcriptionGroup
	imageCap int
	language string
}

func (s *Service) resumeTranscription(batch storage.Batch, frames []storage.AnalysisFrame, imageCap int, language string) []transcriptionGroup {
	s.queueMu.Lock()
	defer s.queueMu.Unlock()
	saved, ok := s.pendingTranscriptions[batch.ID]
	delete(s.pendingTranscriptions, batch.ID)
	if !ok || saved.imageCap != imageCap || saved.language != language || !saved.batch.CreatedAt.Equal(batch.CreatedAt) {
		return nil
	}
	// Manual retries reset the attempt counter. Rate limits can requeue a
	// still-running attempt without incrementing it.
	resumed := batch.Attempts == saved.batch.Attempts+1 ||
		(batch.Attempts == saved.batch.Attempts && s.rateLimitCount[batch.ID] > 0)
	if !resumed || !slices.EqualFunc(frames, saved.frames, func(a, b storage.AnalysisFrame) bool {
		return a.ID == b.ID && a.SegmentPath == b.SegmentPath && a.FrameIndex == b.FrameIndex && a.CapturedAt.Equal(b.CapturedAt)
	}) {
		return nil
	}
	return saved.groups
}

func (s *Service) saveTranscription(batch storage.Batch, frames []storage.AnalysisFrame, groups []transcriptionGroup, imageCap int, language string) {
	const maxPendingBatches = 16
	const maxTextBytesPerBatch = 1 << 20
	if batch.ID == 0 {
		return
	}
	textBytes := 0
	resumable := false
	for _, group := range groups {
		resumable = resumable || len(group.observations) > 0 || group.limit > 0
		for _, obs := range group.observations {
			textBytes += len(obs.Observation) + len(obs.Metadata)
		}
	}
	if !resumable || textBytes > maxTextBytesPerBatch {
		return
	}
	s.queueMu.Lock()
	defer s.queueMu.Unlock()
	if s.pendingTranscriptions == nil {
		s.pendingTranscriptions = make(map[int64]pendingTranscription)
	}
	if len(s.pendingTranscriptions) == maxPendingBatches {
		for id := range s.pendingTranscriptions {
			delete(s.pendingTranscriptions, id)
			break
		}
	}
	s.pendingTranscriptions[batch.ID] = pendingTranscription{batch: batch, frames: frames, groups: groups, imageCap: imageCap, language: language}
}
