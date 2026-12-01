package analysis

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/Jwz-git/Daygo/internal/ai"
	"github.com/Jwz-git/Daygo/internal/ai/openai"
	"github.com/Jwz-git/Daygo/internal/storage"
)

const recoveryObservation = `{"observations":[{"from_frame":0,"to_frame":14,"observation":"fixture","apps":[]}]}`

func TestTranscriptionSplitsAfterExplicitRequestLimit(t *testing.T) {
	for _, tc := range []struct {
		status int
		code   string
		calls  int
	}{
		{413, "", 3},
		{400, "terminal_error_too_many_images", 3},
		{429, "terminal_error_too_many_images", 3},
		{400, "invalid_argument", 1},
	} {
		t.Run(fmt.Sprintf("%d-%s", tc.status, tc.code), func(t *testing.T) {
			sizes := make(chan int64, 20)
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if _, err := io.Copy(io.Discard, r.Body); err != nil {
					t.Errorf("read fixture request: %v", err)
				}
				sizes <- r.ContentLength
				if r.ContentLength > 10<<20 {
					w.WriteHeader(tc.status)
					_, _ = fmt.Fprintf(w, `{"error":{"code":%q}}`, tc.code)
					return
				}
				_, _ = fmt.Fprintf(w, `{"status":"completed","output":[{"type":"message","content":[{"type":"output_text","text":%q}]}]}`, recoveryObservation)
			}))
			defer server.Close()
			client, err := openai.NewResponsesClient(server.Client(), server.URL+"/v1", "fixture-model", "")
			if err != nil {
				t.Fatal(err)
			}
			entries := []ai.ChainEntry{{ID: "gateway", Provider: ai.WithRetry(client, ai.DefaultRetryPolicy())}}
			if tc.calls > 1 {
				// A general error from a later route must not erase the earlier size signal.
				entries = append(entries, ai.ChainEntry{ID: "backup", Provider: segmentProviderFixture(func(ai.Request) (ai.Result, error) {
					return ai.Result{}, ai.NewError(ai.ErrorAuthentication, "fixture unavailable", 401, nil)
				})})
			}
			chain := ai.NewChain(entries, 0)
			frames := framesAt(base, 91, 10*time.Second, nil)
			s := &Service{cfg: Config{
				Media: segmentReaderFixture{jpeg: make([]byte, 768<<10)}, Workers: 1, Providers: fakeChainSource{},
				Language: func(context.Context) string { return "en" },
			}}
			observations, err := s.transcribe(t.Context(), chain, storage.Batch{}, frames)
			if (err != nil) != (tc.calls == 1) || len(sizes) != tc.calls {
				t.Fatalf("HTTP calls = %d, err = %v; want %d calls", len(sizes), err, tc.calls)
			}
			if tc.calls > 1 && (len(observations) != 2 || !observations[0].Start.Equal(frames[0].CapturedAt) ||
				!observations[1].End.Equal(frames[len(frames)-1].CapturedAt)) {
				t.Fatalf("split observations = %+v, want coverage of original endpoints", observations)
			}
		})
	}
}

func TestImagePrimaryKeepsOneSampleWithVideoBackup(t *testing.T) {
	frames := framesAt(base, 91, 10*time.Second, nil)
	for i := range frames {
		frames[i].SegmentPath = fmt.Sprintf("fixture_%d.mp4", i/46)
		frames[i].FrameIndex = i % 46
	}
	var imageCounts []int
	primary := segmentProviderFixture(func(req ai.Request) (ai.Result, error) {
		imageCounts = append(imageCounts, len(req.Parts)-1)
		return ai.Result{Text: recoveryObservation}, nil
	})
	backup := segmentProviderFixture(func(ai.Request) (ai.Result, error) {
		t.Error("unused backup was called")
		return ai.Result{}, nil
	})
	chain := ai.NewChain([]ai.ChainEntry{{ID: "images", Provider: primary}, {ID: "gemini", Provider: backup, PrefersVideo: true}}, 0)
	source := segmentReaderFixture{read: func(string, int) ([]byte, error) {
		t.Error("unused video was read")
		return nil, nil
	}}
	s := &Service{cfg: Config{
		Media: source, SegmentVideo: source, Workers: 1, Providers: fakeChainSource{},
		Language: func(context.Context) string { return "en" },
	}}
	if _, err := s.transcribe(t.Context(), chain, storage.Batch{}, frames); err != nil || !slices.Equal(imageCounts, []int{15}) {
		t.Fatalf("image counts = %v, err = %v; want one 15-image request", imageCounts, err)
	}
}

type recoveryChainSource struct {
	chain *ai.Chain
	cap   int
}

func (s recoveryChainSource) AnalysisChain(context.Context) (*ai.Chain, error) { return s.chain, nil }
func (s recoveryChainSource) ImageCap(context.Context) int                     { return s.cap }

func TestTranscriptionReusesCompletedGroupsOnAutomaticRetry(t *testing.T) {
	for _, tc := range []struct {
		name       string
		cap        int
		firstCalls int
		wantCalls  int
		rateLimit  bool
		manual     bool
	}{
		{name: "automatic", cap: 1, firstCalls: 15, wantCalls: 16},
		{name: "manual", cap: 1, firstCalls: 15, wantCalls: 30, manual: true},
		{name: "rate limit", cap: 1, firstCalls: 15, wantCalls: 16, rateLimit: true},
		{name: "size fallback", firstCalls: 3, wantCalls: 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, nil)
			ctx := t.Context()
			h.commitFrames(t, base, 91, 10*time.Second, func(int) *int { return nil })
			calls := 0
			provider := segmentProviderFixture(func(req ai.Request) (ai.Result, error) {
				if req.Purpose == ai.PurposeCards {
					return ai.Result{Text: `{"cards":[{"start":"10:00 AM","end":"10:15 AM","category":"Coding","subcategory":"","title":"fixture","summary":"fixture","detailed_summary":"","appSites":[],"distractions":[],"activityPoints":[]}]}`}, nil
				}
				calls++
				if tc.cap == 0 && len(req.Parts)-1 > 8 {
					return ai.Result{}, ai.NewError(ai.ErrorInvalidRequest, "fixture size limit", 413, nil)
				}
				if calls == tc.firstCalls {
					if tc.rateLimit {
						return ai.Result{}, ai.NewError(ai.ErrorRateLimited, "fixture rate limit", 429, nil)
					}
					return ai.Result{}, ai.NewError(ai.ErrorInvalidRequest, "fixture failure", 400, nil)
				}
				return ai.Result{Text: recoveryObservation}, nil
			})
			h.service.cfg.Providers = recoveryChainSource{chain: ai.NewChain([]ai.ChainEntry{{ID: "fixture", Provider: provider}}, 0), cap: tc.cap}
			now := testNow
			h.service.cfg.Now = func() time.Time { return now }
			h.service.tick(ctx)
			batches := mustBatches(t, h.store)
			wantStatus := storage.BatchFailed
			if tc.rateLimit {
				wantStatus = storage.BatchPending
			}
			if len(batches) != 1 || batches[0].Status != wantStatus || calls != tc.firstCalls {
				t.Fatalf("first pass: batches=%+v, calls=%d", batches, calls)
			}
			now = now.Add(FailureRetryCooldown + time.Second)
			if tc.manual {
				if _, err := h.store.Analysis().RetryBatches(ctx, []int64{batches[0].ID}, now); err != nil {
					t.Fatal(err)
				}
			}
			h.service.tick(ctx)
			batches = mustBatches(t, h.store)
			if calls != tc.wantCalls || batches[0].Status != storage.BatchSucceeded {
				t.Fatalf("retry got %d calls and %s; want %d calls and succeeded", calls, batches[0].Status, tc.wantCalls)
			}
		})
	}
}
