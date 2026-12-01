package analysis

import (
	"context"
	"strings"

	"github.com/Jwz-git/Daygo/internal/ai"
	"github.com/Jwz-git/Daygo/internal/storage"
)

type transcriptionGroup struct {
	imageGroups  [][]storage.AnalysisFrame
	video        []storage.AnalysisFrame
	limit        int
	observations []storage.Observation
}

// A video candidate must contain the original indices 0..n-1 in order.
// Reading the sealed MP4 also verifies n against its exact sample count.
func planTranscriptionGroups(frames []storage.AnalysisFrame, imageCap int, useVideo bool) []transcriptionGroup {
	var plans []transcriptionGroup
	addImages := func(group []storage.AnalysisFrame) {
		for _, images := range groupFrames(sampleFrames(group, DefaultSampledFrames), imageCap) {
			plans = append(plans, transcriptionGroup{imageGroups: [][]storage.AnalysisFrame{images}})
		}
	}
	if !useVideo {
		addImages(frames)
		return plans
	}
	nextImages := 0
	for start := 0; start < len(frames); {
		end := start + 1
		segment := frames[start].SegmentPath
		for end < len(frames) && frames[end].SegmentPath == segment {
			end++
		}
		if strings.HasSuffix(strings.ToLower(segment), ".mp4") && contiguousSegmentFrames(frames[start:end]) {
			group := frames[start:end]
			addImages(frames[nextImages:start])
			plans = append(plans, transcriptionGroup{
				imageGroups: groupFrames(sampleFrames(group, DefaultSampledFrames), imageCap),
				video:       group,
			})
			nextImages = end
		}
		start = end
	}
	addImages(frames[nextImages:])
	return plans
}

func (s *Service) transcribePlannedGroup(ctx context.Context, chain *ai.Chain, group *transcriptionGroup) error {
	for len(group.imageGroups) > 0 {
		images := group.imageGroups[0]
		if group.limit > 0 && group.limit < len(images) {
			images = images[:group.limit]
		}
		next, imagesUsed, err := s.transcribeGroupWithVideo(ctx, chain, images, group.video)
		if err != nil {
			if ctx.Err() == nil && ai.InputTooLarge(err) {
				switch {
				case imagesUsed > 1:
					group.limit = (imagesUsed + 1) / 2
					group.video = nil
					continue
				case imagesUsed == 0 && len(group.video) != 0:
					group.video = nil
					continue
				}
			}
			return err
		}
		group.observations = append(group.observations, next...)
		group.video = nil
		if imagesUsed == 0 {
			// The video covered the whole segment.
			group.imageGroups = nil
			break
		}
		remaining := group.imageGroups[0][imagesUsed:]
		if len(remaining) == 0 {
			group.imageGroups = group.imageGroups[1:]
		} else {
			group.imageGroups[0] = remaining
		}
	}
	return nil
}

func contiguousSegmentFrames(group []storage.AnalysisFrame) bool {
	for index, frame := range group {
		if frame.FrameIndex != index {
			return false
		}
	}
	return true
}
