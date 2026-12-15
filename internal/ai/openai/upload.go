package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/Jwz-git/Daygo/internal/ai"
)

type uploadFormat uint8

const (
	chatCompletions uploadFormat = iota
	responsesAPI
	subscriptionAPI
)

// Each split is inside a data URL. Keep the validated Part immutable so a
// replay can start a fresh encoder without copying the image or its base64.
type uploadFragment struct {
	json  []byte
	image ai.Part
}

type upload struct {
	fragments []uploadFragment
	length    int64
}

// Called only after Request.Validate. Keep the original json.Marshal field
// order, including Chat's budget before "messages" and Responses' after "input".
func newUpload(req ai.Request, model string, format uploadFormat) (*upload, error) {
	var body upload
	rest := map[string]any{"model": model}
	meta := []byte{'{'}
	textType := "input_text"
	if format == chatCompletions {
		textType = "text"
		if req.MaxOutputTokens > 0 {
			meta = append(meta, `"max_completion_tokens":`...)
			meta = strconv.AppendInt(meta, int64(req.MaxOutputTokens), 10)
			meta = append(meta, ',')
		}
		meta = append(meta, `"messages":[{"content":[`...)
	} else {
		meta = append(meta, `"input":[{"content":[`...)
		if format == subscriptionAPI {
			rest["store"] = false
			rest["stream"] = true
		} else if req.MaxOutputTokens > 0 {
			rest["max_output_tokens"] = req.MaxOutputTokens
		}
	}

	for i, part := range req.Parts {
		if i > 0 {
			meta = append(meta, ',')
		}
		switch part.Kind() {
		case ai.PartVideo:
			return nil, ai.NewError(ai.ErrorUnsupportedFeature, "provider protocol does not support video", 0, nil)
		case ai.PartText:
			text, err := json.Marshal(map[string]string{"type": textType, "text": part.Text()})
			if err != nil {
				return nil, ai.NewError(ai.ErrorInvalidRequest, "cannot encode provider request", 0, err)
			}
			meta = append(meta, text...)
		case ai.PartImage:
			// The media type comes from the closed JPEG / PNG / WebP set.
			// Standard base64 contains no characters requiring JSON escapes.
			if format == chatCompletions {
				meta = append(meta, `{"image_url":{"url":"data:`...)
			} else {
				meta = append(meta, `{"image_url":"data:`...)
			}
			meta = append(meta, part.MediaType()...)
			meta = append(meta, `;base64,`...)
			body.fragments = append(body.fragments, uploadFragment{json: meta, image: part})
			body.length += int64(len(meta)) + int64(part.Base64Len())
			if format == chatCompletions {
				meta = []byte(`"},"type":"image_url"}`)
			} else {
				meta = []byte(`","type":"input_image"}`)
			}
		}
	}

	if req.Output != nil {
		var schema any
		if err := json.Unmarshal(req.Output.Schema, &schema); err != nil {
			return nil, ai.NewError(ai.ErrorInvalidRequest, "output schema is invalid", 0, err)
		}
		spec := map[string]any{"name": req.Output.Name, "strict": req.Output.Strict, "schema": schema}
		if format == chatCompletions {
			rest["response_format"] = map[string]any{"type": "json_schema", "json_schema": spec}
		} else {
			spec["type"] = "json_schema"
			rest["text"] = map[string]any{"format": spec}
		}
	}
	fields, err := json.Marshal(rest)
	if err != nil {
		return nil, ai.NewError(ai.ErrorInvalidRequest, "cannot encode provider request", 0, err)
	}
	meta = append(meta, `],"role":"user"}],`...)
	meta = append(meta, fields[1:]...) // The outer object is already open.
	body.fragments = append(body.fragments, uploadFragment{json: meta})
	body.length += int64(len(meta))
	return &body, nil
}

type uploadReader struct {
	ctx context.Context
	src io.Reader
}

func (r *uploadReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.src.Read(p)
}

func (body *upload) open(ctx context.Context) io.ReadCloser {
	readers := make([]io.Reader, 0, len(body.fragments)*2)
	for _, fragment := range body.fragments {
		readers = append(readers, bytes.NewReader(fragment.json))
		if fragment.image.Kind() == ai.PartImage {
			readers = append(readers, fragment.image.OpenBase64())
		}
	}
	return io.NopCloser(&uploadReader{ctx: ctx, src: io.MultiReader(readers...)})
}

func (body *upload) post(ctx context.Context, endpoint string) (*http.Request, error) {
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, body.open(ctx))
	if err != nil {
		return nil, err
	}
	r.ContentLength = body.length
	r.GetBody = func() (io.ReadCloser, error) { return body.open(ctx), nil }
	r.Header.Set("Content-Type", "application/json")
	return r, nil
}
