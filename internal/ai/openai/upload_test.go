package openai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"
	"testing/iotest"

	"github.com/Jwz-git/Daygo/internal/ai"
)

type inspectUpload func(*http.Request) error

func (f inspectUpload) RoundTrip(r *http.Request) (*http.Response, error) {
	defer r.Body.Close()
	return nil, f(r)
}

func TestUploadBytesAndReplay(t *testing.T) {
	// Text, model and schema deliberately look like JSON delimiters and image
	// prefixes. None of them may be treated as a place to insert image bytes.
	const model = "fixture\"<>&\n"
	const prompt = "文字\n\"}]}data:image/jpeg;base64,\u2028\\"
	schema := map[string]any{"description": prompt, "type": "object"}
	raw, err := json.Marshal(schema)
	if err != nil {
		t.Fatal(err)
	}
	for _, protocol := range []string{"chat", "responses", "subscription"} {
		t.Run(protocol, func(t *testing.T) {
			chat := protocol == "chat"
			textType := "input_text"
			if chat {
				textType = "text"
			}
			text := map[string]any{"text": prompt, "type": textType}
			wantParts := []any{text}
			req := ai.Request{Parts: []ai.Part{ai.TextPart(prompt)}, MaxOutputTokens: 99, Output: &ai.OutputSchema{Name: model, Strict: true, Schema: raw}}
			for i, mime := range []ai.MediaType{ai.MediaJPEG, ai.MediaPNG, ai.MediaWebP} {
				data := bytes.Repeat([]byte{0xfb, 0xff, 0x7f}, 1024)
				data = append(data, data[:i]...)
				part, err := ai.ImagePart(mime, data)
				if err != nil {
					t.Fatal(err)
				}
				req.Parts = append(req.Parts, part)
				url := "data:" + string(mime) + ";base64," + base64.StdEncoding.EncodeToString(data)
				if chat {
					wantParts = append(wantParts, map[string]any{"type": "image_url", "image_url": map[string]string{"url": url}})
				} else {
					wantParts = append(wantParts, map[string]any{"type": "input_image", "image_url": url})
				}
				if i != 1 {
					req.Parts = append(req.Parts, ai.TextPart(prompt))
					wantParts = append(wantParts, text)
				}
			}
			messages := []any{map[string]any{"role": "user", "content": wantParts}}
			fields := map[string]any{"model": model}
			format := map[string]any{"name": model, "strict": true, "schema": schema}
			if chat {
				fields["messages"] = messages
				fields["max_completion_tokens"] = 99
				fields["response_format"] = map[string]any{"type": "json_schema", "json_schema": format}
			} else {
				fields["input"] = messages
				format["type"] = "json_schema"
				fields["text"] = map[string]any{"format": format}
				if protocol == "subscription" {
					fields["stream"] = true
					fields["store"] = false
				} else {
					fields["max_output_tokens"] = 99
				}
			}
			want, err := json.Marshal(fields)
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			called := false
			transport := inspectUpload(func(r *http.Request) error {
				called = true
				if r.ContentLength != int64(len(want)) || r.GetBody == nil || len(r.TransferEncoding) != 0 {
					t.Fatal("need a known length and replayable body")
				}
				prefix := make([]byte, 1000)
				if _, err := io.ReadFull(r.Body, prefix); err != nil {
					t.Fatal(err)
				}
				replay, err := r.GetBody()
				if err != nil {
					t.Fatal(err)
				}
				defer replay.Close()
				repeated, err := io.ReadAll(iotest.OneByteReader(replay))
				if err != nil || !bytes.Equal(repeated, want) {
					t.Fatal("replay differs from expected JSON")
				}
				rest, err := io.ReadAll(r.Body)
				if err != nil || !bytes.Equal(append(prefix, rest...), want) {
					t.Fatal("original differs from expected JSON")
				}
				inFlight, err := r.GetBody()
				if err != nil {
					t.Fatal(err)
				}
				defer inFlight.Close()
				if _, err := io.ReadFull(inFlight, prefix); err != nil {
					t.Fatal(err)
				}
				cancel()
				if n, err := inFlight.Read(prefix); n != 0 || !errors.Is(err, context.Canceled) {
					t.Fatal("canceled request kept encoding media")
				}
				return ctx.Err()
			})
			client := &http.Client{Transport: transport}
			var provider ai.Provider
			switch protocol {
			case "chat":
				provider, err = NewClient(client, "https://fixture.invalid/v1", model, "")
			case "responses":
				provider, err = NewResponsesClient(client, "https://fixture.invalid/v1", model, "")
			case "subscription":
				provider, err = NewSubscriptionClient(client, model, func(context.Context) (string, error) { return "fixture", nil })
			}
			if err != nil {
				t.Fatal(err)
			}
			_, err = provider.Generate(ctx, req)
			if !called || !errors.Is(err, context.Canceled) {
				t.Fatalf("request cancellation: %v", err)
			}
		})
	}
}

// Measure just the request path. The same immutable frame can be reused because
// each occurrence must be encoded independently on the wire.
func BenchmarkSubscriptionUpload(b *testing.B) {
	frame, err := ai.ImagePart(ai.MediaJPEG, make([]byte, 400<<10))
	if err != nil {
		b.Fatal(err)
	}
	req := ai.Request{Parts: []ai.Part{ai.TextPart("fixture")}, Output: &ai.OutputSchema{Name: "fixture", Schema: []byte(`{"type":"object"}`), Strict: true}}
	for range 15 {
		req.Parts = append(req.Parts, frame)
	}
	client, err := NewSubscriptionClient(&http.Client{Transport: inspectUpload(func(r *http.Request) error {
		n, err := io.Copy(io.Discard, r.Body)
		if err != nil || n != r.ContentLength {
			b.Fatal("incomplete upload")
		}
		return context.Canceled
	})}, "fixture", func(context.Context) (string, error) { return "fixture", nil })
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := client.Generate(b.Context(), req); !errors.Is(err, context.Canceled) {
			b.Fatal(err)
		}
	}
}

func TestUploadRejectsVideoAndUnencodableSchema(t *testing.T) {
	video, err := ai.VideoPart([]byte{1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	for _, format := range []uploadFormat{chatCompletions, responsesAPI, subscriptionAPI} {
		for _, tc := range []struct {
			req  ai.Request
			want ai.ErrorKind
		}{
			{ai.Request{Parts: []ai.Part{video}}, ai.ErrorUnsupportedFeature},
			{ai.Request{Parts: []ai.Part{ai.TextPart("fixture")}, Output: &ai.OutputSchema{
				Name: "fixture", Schema: []byte(`{"maximum":1e999}`),
			}}, ai.ErrorInvalidRequest},
		} {
			if err := tc.req.Validate(); err != nil {
				t.Fatal(err)
			}
			body, err := newUpload(tc.req, "fixture", format)
			if body != nil || ai.ErrorKindOf(err) != tc.want {
				t.Fatalf("format %d: expected %s before transport, got %v", format, tc.want, err)
			}
		}
	}
}
