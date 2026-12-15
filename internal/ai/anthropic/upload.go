package anthropic

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	anthropicsdk "github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"

	daygoai "github.com/Jwz-git/Daygo/internal/ai"
)

// Each image split sits inside the base64 "data" string. Keep the validated
// Part immutable so every attempt opens a fresh encoder without copying it.
type uploadFragment struct {
	json  []byte
	image daygoai.Part
}

type upload struct {
	fragments []uploadFragment
	length    int64
}

// newUpload builds the Messages body that MessageNewParams would marshal to,
// without materialising base64 strings or the whole JSON document. Called
// only after Request.Validate.
func newUpload(req daygoai.Request, model string, maxTokens int64) (*upload, error) {
	var body upload
	// Same sorted key order as the SDK's MessageNewParams encoding.
	meta := []byte(`{"max_tokens":`)
	meta = strconv.AppendInt(meta, maxTokens, 10)
	meta = append(meta, `,"messages":[{"content":[`...)
	for i, part := range req.Parts {
		if i > 0 {
			meta = append(meta, ',')
		}
		switch part.Kind() {
		case daygoai.PartVideo:
			return nil, daygoai.NewError(daygoai.ErrorUnsupportedFeature, "provider protocol does not support video", 0, nil)
		case daygoai.PartText:
			text, err := json.Marshal(map[string]string{"type": "text", "text": part.Text()})
			if err != nil {
				return nil, daygoai.NewError(daygoai.ErrorInvalidRequest, "cannot encode provider request", 0, err)
			}
			meta = append(meta, text...)
		case daygoai.PartImage:
			// The media type comes from the closed JPEG / PNG / WebP set.
			// Standard base64 contains no characters requiring JSON escapes.
			meta = append(meta, `{"source":{"data":"`...)
			body.fragments = append(body.fragments, uploadFragment{json: meta, image: part})
			body.length += int64(len(meta)) + int64(part.Base64Len())
			meta = []byte(`","media_type":"`)
			meta = append(meta, part.MediaType()...)
			meta = append(meta, `","type":"base64"},"type":"image"}`...)
		}
	}

	rest := map[string]any{"model": model}
	if req.Output != nil {
		schema, err := outputSchema(req.Output.Schema)
		if err != nil {
			return nil, err
		}
		// Keep the SDK's encoding of json.Number values left in the wire
		// schema (e.g. cards.minItems), even when no images are present.
		rest["output_config"] = anthropicsdk.OutputConfigParam{
			Format: anthropicsdk.JSONOutputFormatParam{Schema: schema},
		}
	}
	fields, err := json.Marshal(rest)
	if err != nil {
		return nil, daygoai.NewError(daygoai.ErrorInvalidRequest, "cannot encode provider request", 0, err)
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
		if fragment.image.Kind() == daygoai.PartImage {
			readers = append(readers, fragment.image.OpenBase64())
		}
	}
	return io.NopCloser(&uploadReader{ctx: ctx, src: io.MultiReader(readers...)})
}

// middleware swaps the SDK's serialised placeholder body for the streamed
// one on every attempt, keeping a known length and a replayable GetBody.
func (body *upload) middleware() option.Middleware {
	return func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		ctx := req.Context()
		if req.Body != nil {
			_ = req.Body.Close()
		}
		req.Body = body.open(ctx)
		req.ContentLength = body.length
		req.GetBody = func() (io.ReadCloser, error) { return body.open(ctx), nil }
		req.Header.Set("Content-Type", "application/json")
		return next(req)
	}
}
