package analysis

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Jwz-git/Daygo/internal/ai"
	"github.com/Jwz-git/Daygo/internal/storage"
)

type segmentReaderFixture struct {
	read     func(string, int) ([]byte, error)
	jpegSize int
}

func (f segmentReaderFixture) ReadAnalysisSegment(_ context.Context, path string, count, _ int) ([]byte, error) {
	return f.read(path, count)
}

func (f segmentReaderFixture) FrameBytes(_ context.Context, _ string, index int) ([]byte, error) {
	data := make([]byte, max(1, f.jpegSize))
	data[0] = byte(index)
	return data, nil
}

type segmentProviderFixture func(ai.Request) (ai.Result, error)

func (f segmentProviderFixture) Generate(_ context.Context, req ai.Request) (ai.Result, error) {
	return f(req)
}

type imageCappedChainSource struct {
	fakeChainSource
	cap int
}

func (s imageCappedChainSource) ImageCap(context.Context) int { return s.cap }

func TestImageTranscriptionPreservesSamplesWhenSplittingRequests(t *testing.T) {
	frames := framesAt(base, 91, 10*time.Second, nil)
	for _, tc := range []struct {
		name         string
		cap          int
		jpegSize     int
		wantRequests []int
	}{
		{name: "default", wantRequests: []int{15}},
		{name: "five per request", cap: 5, wantRequests: []int{5, 5, 5}},
		{name: "one per request", cap: 1, wantRequests: []int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}},
		{name: "decoded data exceeds byte budget", jpegSize: 2 << 20, wantRequests: []int{10, 5}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests []int
			fixture := segmentProviderFixture(func(req ai.Request) (ai.Result, error) {
				if err := req.Validate(); err != nil {
					return ai.Result{}, err
				}
				if req.MaxOutputTokens != 3072 {
					t.Errorf("image output budget = %d, want 3072", req.MaxOutputTokens)
				}
				requests = append(requests, len(req.Parts)-1)
				return ai.Result{Text: `{"observations":[{"from_frame":0,"to_frame":14,"observation":"fixture","apps":[]}]}`}, nil
			})
			chain := ai.NewChain([]ai.ChainEntry{{ID: "images", Provider: fixture}}, 0)
			service := &Service{cfg: Config{
				Media: segmentReaderFixture{jpegSize: tc.jpegSize}, Workers: 1,
				Providers: imageCappedChainSource{cap: tc.cap},
				Language:  func(context.Context) string { return "en" },
			}}
			observations, err := service.transcribe(t.Context(), chain, storage.Batch{}, frames)
			if err != nil || !slices.Equal(requests, tc.wantRequests) {
				t.Fatalf("image requests = %v, err = %v; want %v", requests, err, tc.wantRequests)
			}
			if len(observations) != len(requests) || observations[0].Start != frames[0].CapturedAt ||
				observations[len(observations)-1].End != frames[len(frames)-1].CapturedAt {
				t.Fatalf("observations do not cover the first and last frames: %+v", observations)
			}
		})
	}
}

func TestTranscribeOriginalVideoAndImageFallback(t *testing.T) {
	first := time.Date(2026, 11, 7, 10, 0, 0, 0, time.UTC)
	frames := []storage.AnalysisFrame{
		{SegmentPath: "segments/fixture.mp4", FrameIndex: 0, CapturedAt: first},
		{SegmentPath: "segments/fixture.mp4", FrameIndex: 1, CapturedAt: first.Add(time.Minute)},
		{SegmentPath: "segments/fixture.mp4", FrameIndex: 2, CapturedAt: first.Add(3 * time.Minute)},
	}
	for _, mode := range []string{"video", "fallback", "partial"} {
		t.Run(mode, func(t *testing.T) {
			source := segmentReaderFixture{read: func(path string, count int) ([]byte, error) {
				if path != frames[0].SegmentPath || count != len(frames) {
					t.Fatalf("unexpected segment request %s, %d", path, count)
				}
				if mode == "partial" {
					return nil, fmt.Errorf("fixture has extra samples")
				}
				return []byte("original-fixture-mp4"), nil
			}}
			s := &Service{cfg: Config{Media: source, SegmentVideo: source, Language: func(context.Context) string { return "en" }}}
			response := ai.Result{Text: `{"observations":[{"from_frame":0,"to_frame":1,"observation":"fixture","apps":[]}]}`}
			calls := 0
			gemini := segmentProviderFixture(func(req ai.Request) (ai.Result, error) {
				calls++
				if mode == "partial" {
					if req.Parts[1].Kind() != ai.PartImage || !strings.Contains(req.Parts[0].Text(), "independent screenshots") {
						t.Fatal("partial segment must use screenshots")
					}
					return response, nil
				}
				if len(req.Parts) != 2 || req.Parts[1].Kind() != ai.PartVideo || string(req.Parts[1].Bytes()) != "original-fixture-mp4" {
					t.Fatal("Gemini must receive the original video bytes")
				}
				if !strings.Contains(req.Parts[0].Text(), "playback 1s: frame 1, captured at 10:01 AM") {
					t.Fatal("video request is missing the playback-to-capture mapping")
				}
				if mode == "fallback" {
					return ai.Result{}, ai.NewError(ai.ErrorInvalidRequest, "fixture rejection", 400, nil)
				}
				return response, nil
			})
			images := segmentProviderFixture(func(req ai.Request) (ai.Result, error) {
				calls++
				if len(req.Parts) != 3 || req.Parts[1].Kind() != ai.PartImage || req.Parts[2].Kind() != ai.PartImage ||
					!strings.Contains(req.Parts[0].Text(), "frame 1: captured at 10:03 AM") {
					t.Fatal("fallback must receive screenshots only")
				}
				return response, nil
			})
			chain := ai.NewChain([]ai.ChainEntry{
				{ID: "gemini", Provider: gemini, PrefersVideo: true}, {ID: "images", Provider: images},
			}, 0)
			obs, imagesUsed, err := s.transcribeGroupWithVideo(context.Background(), chain, []storage.AnalysisFrame{frames[0], frames[2]}, frames)
			wantEnd := frames[1].CapturedAt
			wantCalls := 1
			wantImagesUsed := 0
			if mode != "video" {
				wantEnd = frames[2].CapturedAt
				wantImagesUsed = 2
			}
			if mode == "fallback" {
				wantCalls = 2
			}
			if err != nil || len(obs) != 1 || obs[0].End != wantEnd || calls != wantCalls || imagesUsed != wantImagesUsed {
				t.Fatalf("unexpected observations or routing: %+v, %v, calls=%d, images used=%d", obs, err, calls, imagesUsed)
			}
		})
	}
}

func TestTranscribeCompleteSegmentWithDefaultImageCap(t *testing.T) {
	frames := make([]storage.AnalysisFrame, 60)
	for i := range frames {
		frames[i] = storage.AnalysisFrame{SegmentPath: "segments/fixture.mp4", FrameIndex: i,
			CapturedAt: time.Unix(int64(i*10), 0).UTC(), FileSize: 1024}
	}
	const response = `{"observations":[{"from_frame":0,"to_frame":59,"observation":"fixture","apps":[]}]}`
	for _, tc := range []struct {
		name       string
		unreadable bool
		rejected   bool
		jpegSize   int
		wantVideo  int
		wantImages []int
	}{
		{name: "video", wantVideo: 1},
		{name: "unreadable", unreadable: true, wantImages: []int{15}},
		{name: "rejected", rejected: true, wantVideo: 1, wantImages: []int{15}},
		{name: "rejected with oversized screenshots", rejected: true, jpegSize: 2 << 20, wantVideo: 1, wantImages: []int{10, 5}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var reads, videoCalls int
			var imageRequests []int
			source := segmentReaderFixture{read: func(path string, count int) ([]byte, error) {
				reads++
				if path != frames[0].SegmentPath || count != len(frames) {
					t.Errorf("unexpected segment request %q, %d", path, count)
				}
				if tc.unreadable {
					return nil, fmt.Errorf("fixture has extra samples")
				}
				return []byte("original-fixture-mp4"), nil
			}}
			source.jpegSize = tc.jpegSize
			service := &Service{cfg: Config{
				Media: source, SegmentVideo: source, Workers: 1, Providers: fakeChainSource{},
				Language: func(context.Context) string { return "en" },
			}}
			images := segmentProviderFixture(func(req ai.Request) (ai.Result, error) {
				if err := req.Validate(); err != nil {
					return ai.Result{}, err
				}
				for _, part := range req.Parts[1:] {
					if part.Kind() != ai.PartImage {
						return ai.Result{}, fmt.Errorf("fallback received non-image media")
					}
				}
				imageRequests = append(imageRequests, len(req.Parts)-1)
				return ai.Result{Text: response}, nil
			})
			gemini := segmentProviderFixture(func(req ai.Request) (ai.Result, error) {
				if req.Parts[1].Kind() != ai.PartVideo {
					return images.Generate(context.Background(), req)
				}
				videoCalls++
				if len(req.Parts) != 2 || string(req.Parts[1].Bytes()) != "original-fixture-mp4" {
					return ai.Result{}, fmt.Errorf("expected one original video")
				}
				if req.MaxOutputTokens != 3072 {
					t.Errorf("video output budget = %d, want 3072", req.MaxOutputTokens)
				}
				if tc.rejected {
					return ai.Result{}, ai.NewError(ai.ErrorInvalidRequest, "fixture rejection", 400, nil)
				}
				return ai.Result{Text: response}, nil
			})
			chain := ai.NewChain([]ai.ChainEntry{
				{ID: "gemini", Provider: gemini, PrefersVideo: true}, {ID: "images", Provider: images},
			}, 0)
			observations, err := service.transcribe(context.Background(), chain, storage.Batch{}, frames)
			if err != nil || reads != 1 || videoCalls != tc.wantVideo || !slices.Equal(imageRequests, tc.wantImages) {
				t.Fatalf("reads=%d video=%d image requests=%v err=%v; want video=%d image requests=%v", reads, videoCalls, imageRequests, err, tc.wantVideo, tc.wantImages)
			}
			if len(observations) != max(len(tc.wantImages), 1) || !observations[0].Start.Equal(frames[0].CapturedAt) ||
				!observations[len(observations)-1].End.Equal(frames[len(frames)-1].CapturedAt) {
				t.Fatalf("observations must cover first through last frame: %+v", observations)
			}
		})
	}
}

func TestTranscriptionFramesStayDistinctAcrossFallback(t *testing.T) {
	frames := []storage.AnalysisFrame{
		{SegmentPath: "segments/fixture.mp4", FrameIndex: 0, CapturedAt: base},
		{SegmentPath: "segments/fixture.mp4", FrameIndex: 2, CapturedAt: base.Add(time.Minute)},
	}
	calls := 0
	check := segmentProviderFixture(func(req ai.Request) (ai.Result, error) {
		calls++
		if len(req.Parts) != 3 {
			t.Fatalf("got %d parts, want prompt and two images", len(req.Parts))
		}
		for i, frame := range frames {
			part := req.Parts[i+1]
			want := []byte{byte(frame.FrameIndex)}
			data := part.Bytes()
			if !slices.Equal(data, want) {
				t.Fatalf("attempt %d frame %d has wrong pixels", calls, i)
			}
			data[0] ^= 0xff
			encoded, err := io.ReadAll(part.OpenBase64())
			if err != nil || string(encoded) != base64.StdEncoding.EncodeToString(want) {
				t.Fatalf("attempt %d frame %d changed when reading: %v", calls, i, err)
			}
		}
		if calls == 1 {
			return ai.Result{}, ai.NewError(ai.ErrorUnavailable, "unavailable", 503, nil)
		}
		return ai.Result{Text: `{"observations":[{"from_frame":0,"to_frame":1,"observation":"fixture","apps":[]}]}`}, nil
	})
	chain := ai.NewChain([]ai.ChainEntry{{ID: "first", Provider: check}, {ID: "second", Provider: check}}, 0)
	s := &Service{cfg: Config{Media: segmentReaderFixture{jpegSize: 1}, Language: func(context.Context) string { return "en" }}}
	_, used, err := s.transcribeGroupWithVideo(t.Context(), chain, frames, nil)
	if err != nil || calls != 2 || used != 2 {
		t.Fatalf("used=%d calls=%d err=%v", used, calls, err)
	}
}
