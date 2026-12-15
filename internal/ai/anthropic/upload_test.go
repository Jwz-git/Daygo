package anthropic

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	anthropicsdk "github.com/anthropics/anthropic-sdk-go"

	daygoai "github.com/Jwz-git/Daygo/internal/ai"
)

type uploadTransport func(*http.Request) error

func (f uploadTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return nil, f(r)
}

// legacyBody is the whole-body SDK encoding that newUpload replaces. The
// streamed body must stay byte-identical to it.
func legacyBody(t *testing.T, req daygoai.Request, model string, maxTokens int64) []byte {
	t.Helper()
	blocks := make([]anthropicsdk.ContentBlockParamUnion, 0, len(req.Parts))
	for _, part := range req.Parts {
		switch part.Kind() {
		case daygoai.PartText:
			blocks = append(blocks, anthropicsdk.NewTextBlock(part.Text()))
		case daygoai.PartImage:
			blocks = append(blocks, anthropicsdk.NewImageBlockBase64(string(part.MediaType()), part.Base64()))
		}
	}
	params := anthropicsdk.MessageNewParams{
		MaxTokens: maxTokens,
		Messages:  []anthropicsdk.MessageParam{anthropicsdk.NewUserMessage(blocks...)},
		Model:     anthropicsdk.Model(model),
	}
	if req.Output != nil {
		schema, err := outputSchema(req.Output.Schema)
		if err != nil {
			t.Fatal(err)
		}
		params.OutputConfig = anthropicsdk.OutputConfigParam{Format: anthropicsdk.JSONOutputFormatParam{Schema: schema}}
	}
	body, err := json.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestUploadMatchesLegacySDKBody(t *testing.T) {
	image := func(mediaType daygoai.MediaType, size int) daygoai.Part {
		data := make([]byte, size)
		for i := range data {
			data[i] = byte(i*31 + size)
		}
		part, err := daygoai.ImagePart(mediaType, data)
		if err != nil {
			t.Fatal(err)
		}
		return part
	}
	schema := &daygoai.OutputSchema{Name: "fixture", Strict: true, Schema: []byte(`{
		"type":"object","properties":{"items":{"type":"array","minItems":2,"maxItems":5,
		"items":{"type":"string","maxLength":9}}},"required":["items"],"additionalProperties":false}`)}
	// cardsOutput keeps minItems=1 on the wire. Larger limits in the mixed
	// fixture move to description before the SDK sees them.
	cards := &daygoai.OutputSchema{Name: "daygo_cards", Strict: true, Schema: []byte(`{
		"type":"object","properties":{"cards":{"type":"array","minItems":1,"items":{"type":"object"}}},
		"required":["cards"],"additionalProperties":false}`)}
	numbers := &daygoai.OutputSchema{Name: "numbers", Strict: true, Schema: []byte(`{
		"type":"object","properties":{"n":{"type":"number","enum":[0,-1,2.5,1e-9]}}}`)}
	cases := map[string]struct {
		req       daygoai.Request
		maxTokens int64
	}{
		"cards":                   {daygoai.Request{Purpose: daygoai.PurposeCards, Parts: []daygoai.Part{daygoai.TextPart("cards")}, Output: cards}, 8192},
		"numeric enum with image": {daygoai.Request{Parts: []daygoai.Part{image(daygoai.MediaJPEG, 2)}, Output: numbers}, 3072},
		"text only":               {daygoai.Request{Parts: []daygoai.Part{daygoai.TextPart("plain")}}, 4096},
		"escapes":                 {daygoai.Request{Parts: []daygoai.Part{daygoai.TextPart("<a & \"b\">\n \\")}}, 1},
		"mixed and schema":        {daygoai.Request{Parts: []daygoai.Part{daygoai.TextPart("before"), image(daygoai.MediaJPEG, 1), daygoai.TextPart("between"), image(daygoai.MediaPNG, 2), image(daygoai.MediaWebP, 4097)}, Output: schema}, 8192},
		"images back to back":     {daygoai.Request{Parts: []daygoai.Part{image(daygoai.MediaJPEG, 3072), image(daygoai.MediaJPEG, 3073)}}, 100},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if err := tc.req.Validate(); err != nil {
				t.Fatal(err)
			}
			body, err := newUpload(tc.req, "fixture-model", tc.maxTokens)
			if err != nil {
				t.Fatal(err)
			}
			first, err := io.ReadAll(body.open(context.Background()))
			if err != nil {
				t.Fatal(err)
			}
			if int64(len(first)) != body.length {
				t.Fatalf("length = %d, read %d", body.length, len(first))
			}
			second, err := io.ReadAll(body.open(context.Background()))
			if err != nil || !bytes.Equal(first, second) {
				t.Fatalf("replay differs: %v", err)
			}
			if want := legacyBody(t, tc.req, "fixture-model", tc.maxTokens); !bytes.Equal(first, want) {
				t.Fatalf("body mismatch: got %d bytes, want %d", len(first), len(want))
			}
		})
	}
}

func TestGenerateStreamsKnownLengthReplayableBody(t *testing.T) {
	data := bytes.Repeat([]byte{0xa5}, 64<<10)
	frame, err := daygoai.ImagePart(daygoai.MediaJPEG, data)
	if err != nil {
		t.Fatal(err)
	}
	req := daygoai.Request{Parts: []daygoai.Part{daygoai.TextPart("fixture"), frame, frame}}
	var seen bool
	client, err := NewClient(&http.Client{Transport: uploadTransport(func(r *http.Request) error {
		seen = true
		first, err := io.ReadAll(r.Body)
		if err != nil || int64(len(first)) != r.ContentLength || r.GetBody == nil {
			t.Fatalf("body len=%d content-length=%d getBody=%v err=%v", len(first), r.ContentLength, r.GetBody != nil, err)
		}
		replay, err := r.GetBody()
		if err != nil {
			t.Fatal(err)
		}
		second, err := io.ReadAll(replay)
		if err != nil || !bytes.Equal(first, second) {
			t.Fatalf("replay differs: %v", err)
		}
		if r.Header.Get("Content-Type") != "application/json" || r.Header.Get("X-Api-Key") != "fixture-secret" {
			t.Fatal("unexpected content type or authentication header")
		}
		if !bytes.Equal(first, legacyBody(t, req, "fixture-model", 4096)) {
			t.Fatal("streamed body differs from SDK encoding")
		}
		return context.Canceled
	})}, "https://api.anthropic.com", "fixture-model", "fixture-secret")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Generate(context.Background(), req); err == nil {
		t.Fatal("transport error was not returned")
	}
	if !seen {
		t.Fatal("request was not sent")
	}
}

func TestUploadStopsReadingAfterCancel(t *testing.T) {
	frame, err := daygoai.ImagePart(daygoai.MediaJPEG, make([]byte, 64<<10))
	if err != nil {
		t.Fatal(err)
	}
	body, err := newUpload(daygoai.Request{Parts: []daygoai.Part{frame}}, "fixture", 1)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	reader := body.open(ctx)
	if _, err := reader.Read(make([]byte, 16)); err != nil {
		t.Fatal(err)
	}
	cancel()
	if _, err := io.ReadAll(reader); !errors.Is(err, context.Canceled) {
		t.Fatalf("read after cancel = %v", err)
	}
}

func TestUploadRejectsVideoAndInvalidSchema(t *testing.T) {
	video, err := daygoai.VideoPart([]byte{1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		req  daygoai.Request
		want daygoai.ErrorKind
	}{
		{daygoai.Request{Parts: []daygoai.Part{video}}, daygoai.ErrorUnsupportedFeature},
		{daygoai.Request{Parts: []daygoai.Part{daygoai.TextPart("fixture")}, Output: &daygoai.OutputSchema{Name: "fixture", Schema: []byte(`[]`)}}, daygoai.ErrorInvalidRequest},
	} {
		_, err := newUpload(tc.req, "fixture", 1)
		var got *daygoai.Error
		if !errors.As(err, &got) || got.Kind != tc.want {
			t.Fatalf("newUpload error = %v, want %s", err, tc.want)
		}
		if strings.Contains(err.Error(), "fixture") {
			t.Fatalf("error leaks request content: %v", err)
		}
	}
}

func BenchmarkUpload(b *testing.B) {
	frame, err := daygoai.ImagePart(daygoai.MediaJPEG, make([]byte, 400<<10))
	if err != nil {
		b.Fatal(err)
	}
	req := daygoai.Request{Parts: []daygoai.Part{daygoai.TextPart("fixture")}, Output: &daygoai.OutputSchema{Name: "fixture", Schema: []byte(`{"type":"object"}`), Strict: true}}
	for range 15 {
		req.Parts = append(req.Parts, frame)
	}
	uploads := 0
	client, err := NewClient(&http.Client{Transport: uploadTransport(func(r *http.Request) error {
		uploads++
		n, err := io.Copy(io.Discard, r.Body)
		if err != nil || n != r.ContentLength || n < int64(15*frame.Base64Len()) {
			b.Fatal("incomplete upload")
		}
		return context.Canceled
	})}, "https://api.anthropic.com", "fixture", "fixture")
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		before := uploads
		if _, err := client.Generate(b.Context(), req); err == nil || uploads != before+1 {
			b.Fatal("expected one full upload and a transport error")
		}
	}
}
