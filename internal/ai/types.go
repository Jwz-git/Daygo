package ai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

const (
	MaxImages     = 15
	MaxVideoBytes = 8 << 20
	MaxImageBytes = 5 << 20
	MaxTotalBytes = 20 << 20
)

// ClampMaxImages turns a configured per-provider image cap into a usable
// request limit: 0 (and anything out of range) means the MaxImages default.
func ClampMaxImages(configured int) int {
	if configured <= 0 || configured > MaxImages {
		return MaxImages
	}
	return configured
}

type Purpose string

const (
	PurposeTest       Purpose = "test"
	PurposeTranscribe Purpose = "transcribe"
	PurposeCards      Purpose = "cards"
	PurposeChat       Purpose = "chat"
	PurposeStandup    Purpose = "standup"
)

type PartKind string

const (
	PartText  PartKind = "text"
	PartImage PartKind = "image"
	PartVideo PartKind = "video"
)

type MediaType string

const (
	MediaMP4  MediaType = "video/mp4"
	MediaJPEG MediaType = "image/jpeg"
	MediaPNG  MediaType = "image/png"
	MediaWebP MediaType = "image/webp"
)

type Part struct {
	kind      PartKind
	text      string
	mediaType MediaType
	data      []byte
}

func TextPart(text string) Part {
	return Part{kind: PartText, text: text}
}

// ImagePart copies data, so the caller may keep using its slice.
func ImagePart(mediaType MediaType, data []byte) (Part, error) {
	part, err := AdoptImagePart(mediaType, data)
	if err != nil {
		return Part{}, err
	}
	part.data = append([]byte(nil), data...)
	return part, nil
}

// AdoptImagePart is ImagePart without the defensive copy. The caller hands
// over a freshly read slice and must not modify it afterwards; Part itself
// never writes to it.
func AdoptImagePart(mediaType MediaType, data []byte) (Part, error) {
	if !mediaType.valid() {
		return Part{}, NewError(ErrorInvalidRequest, "unsupported image type", 0, nil)
	}
	if len(data) == 0 || len(data) > MaxImageBytes {
		return Part{}, NewError(ErrorInvalidRequest, "image size is outside the allowed range", 0, nil)
	}
	return Part{kind: PartImage, mediaType: mediaType, data: data}, nil
}

// VideoPart copies data, so the caller may keep using its slice.
func VideoPart(data []byte) (Part, error) {
	part, err := AdoptVideoPart(data)
	if err != nil {
		return Part{}, err
	}
	part.data = append([]byte(nil), data...)
	return part, nil
}

// AdoptVideoPart is VideoPart without the defensive copy, with the same
// ownership rule as AdoptImagePart.
func AdoptVideoPart(data []byte) (Part, error) {
	if len(data) == 0 || len(data) > MaxVideoBytes {
		return Part{}, NewError(ErrorInvalidRequest, "video size is outside the allowed range", 0, nil)
	}
	return Part{kind: PartVideo, mediaType: MediaMP4, data: data}, nil
}

func (p Part) Kind() PartKind       { return p.kind }
func (p Part) Text() string         { return p.text }
func (p Part) MediaType() MediaType { return p.mediaType }

// Base64 encodes the immutable media payload without making a raw copy.
func (p Part) Base64() string { return base64.StdEncoding.EncodeToString(p.data) }

func (p Part) Bytes() []byte { return append([]byte(nil), p.data...) }

func (m MediaType) valid() bool {
	return m == MediaJPEG || m == MediaPNG || m == MediaWebP
}

type OutputSchema struct {
	Name   string
	Schema json.RawMessage
	Strict bool
}

type Request struct {
	Purpose Purpose
	Parts   []Part
	Output  *OutputSchema
	// MaxImages caps the image parts of this request; 0 means MaxImages. The
	// caller derives it from the provider chain so a gateway with a lower
	// limit never receives an over-sized request.
	MaxImages int
	// Zero uses the provider default where the protocol allows omission.
	// Protocols requiring a positive limit supply a purpose-specific default.
	MaxOutputTokens int
}

func (r Request) Validate() error {
	if len(r.Parts) == 0 {
		return NewError(ErrorInvalidRequest, "request must contain at least one part", 0, nil)
	}
	images, videos := 0, 0
	totalBytes := 0
	for _, part := range r.Parts {
		switch part.kind {
		case PartText:
			if part.text == "" {
				return NewError(ErrorInvalidRequest, "text part must not be empty", 0, nil)
			}
		case PartImage:
			if !part.mediaType.valid() || len(part.data) == 0 || len(part.data) > MaxImageBytes {
				return NewError(ErrorInvalidRequest, "invalid image part", 0, nil)
			}
			images++
			totalBytes += len(part.data)
		case PartVideo:
			if part.mediaType != MediaMP4 || len(part.data) == 0 || len(part.data) > MaxVideoBytes {
				return NewError(ErrorInvalidRequest, "invalid video part", 0, nil)
			}
			videos++
			totalBytes += len(part.data)
		default:
			return NewError(ErrorInvalidRequest, "unknown part kind", 0, nil)
		}
	}
	if videos > 1 || (videos == 1 && images > 0) {
		return NewError(ErrorInvalidRequest, "a video request must contain one video and no images", 0, nil)
	}
	if images > ClampMaxImages(r.MaxImages) || totalBytes > MaxTotalBytes {
		return NewError(ErrorInvalidRequest, "image limits exceeded", 0, nil)
	}
	if r.Output != nil {
		if r.Output.Name == "" || len(r.Output.Schema) == 0 || !json.Valid(r.Output.Schema) {
			return NewError(ErrorInvalidRequest, "invalid output schema", 0, nil)
		}
	}
	if r.MaxOutputTokens < 0 {
		return NewError(ErrorInvalidRequest, "max output tokens must not be negative", 0, nil)
	}
	return nil
}

type Usage struct {
	InputTokens      *int64
	OutputTokens     *int64
	CacheReadTokens  *int64
	CacheWriteTokens *int64
}

// Protocol clients expose Text/JSON/Model only on success. A non-empty
// JSON field has already been validated against the requested output schema.
// An unusable response can still return measured Usage for attempt auditing.
type Result struct {
	Text  string
	JSON  json.RawMessage
	Model string
	Usage Usage
}

type Provider interface {
	Generate(context.Context, Request) (Result, error)
}

type ErrorKind string

// ErrTokenLimit marks an explicit protocol token/context limit, rather than
// inferring truncation from usage or treating it as a transient parse error.
// Replaying an unchanged request is not a provider-level recovery strategy.
var ErrSubscriptionLimit = errors.New("ChatGPT subscription usage limit reached")

var ErrTokenLimit = errors.New("provider generation reached a token limit")

var ErrInputTooLarge = errors.New("provider request exceeds an input size limit")

const (
	ErrorAuthentication     ErrorKind = "authentication"
	ErrorRateLimited        ErrorKind = "rate_limited"
	ErrorTimeout            ErrorKind = "timeout"
	ErrorUnavailable        ErrorKind = "unavailable"
	ErrorInvalidRequest     ErrorKind = "invalid_request"
	ErrorUnsupportedFeature ErrorKind = "unsupported_feature"
	ErrorInvalidOutput      ErrorKind = "invalid_output"
	ErrorCanceled           ErrorKind = "canceled"
)

type Error struct {
	Kind       ErrorKind
	HTTPStatus int
	Message    string
	RetryAfter time.Duration
	err        error
}

func NewError(kind ErrorKind, message string, status int, err error) *Error {
	return &Error{Kind: kind, HTTPStatus: status, Message: message, err: err}
}

func (e *Error) Error() string {
	return fmt.Sprintf("ai: %s: %s", e.Kind, e.Message)
}

func (e *Error) Unwrap() error { return e.err }

func ErrorKindOf(err error) ErrorKind {
	if err == nil {
		return ""
	}
	if errors.Is(err, context.Canceled) {
		return ErrorCanceled
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return ErrorTimeout
	}
	var aiErr *Error
	if errors.As(err, &aiErr) {
		return aiErr.Kind
	}
	return ErrorUnavailable
}

func HTTPStatusOf(err error) int {
	var aiErr *Error
	if errors.As(err, &aiErr) {
		return aiErr.HTTPStatus
	}
	return 0
}

// InputTooLarge recognizes explicit provider limits eligible for a smaller request.
func InputTooLarge(err error) bool {
	return errors.Is(err, ErrInputTooLarge) || HTTPStatusOf(err) == http.StatusRequestEntityTooLarge
}

func RetryAfterOf(err error) time.Duration {
	var aiErr *Error
	if errors.As(err, &aiErr) && aiErr.RetryAfter > 0 {
		return aiErr.RetryAfter
	}
	return 0
}

func Retryable(err error) bool {
	if errors.Is(err, ErrTokenLimit) || errors.Is(err, ErrSubscriptionLimit) || InputTooLarge(err) {
		return false
	}
	switch ErrorKindOf(err) {
	case ErrorRateLimited, ErrorTimeout, ErrorUnavailable, ErrorInvalidOutput:
		return true
	default:
		return false
	}
}
