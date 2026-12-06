package linux

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	_ "image/jpeg"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/Jwz-git/Daygo/internal/platform"
	"github.com/Jwz-git/Daygo/internal/platform/mediafile"
)

var errMedia = errors.New("linux media: frame or codec unavailable")

type Media struct{ root string }

func NewMedia(root string) *Media { return &Media{root: root} }

func (m *Media) open(segment string) (*os.File, error) {
	if !platform.ValidSegmentPath(segment) {
		return nil, errMedia
	}
	ext := strings.ToLower(filepath.Ext(segment))
	if ext != ".mp4" && ext != ".jpg" && ext != ".jpeg" {
		return nil, errMedia
	}
	root, err := os.OpenRoot(m.root)
	if err != nil {
		return nil, errMedia
	}
	defer root.Close()
	f, err := root.OpenFile(filepath.FromSlash(segment), os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, errMedia
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		_ = f.Close()
		return nil, errMedia
	}
	return f, nil
}

type boundedMediaOutput struct {
	bytes.Buffer
	limit int
}

func (b *boundedMediaOutput) Write(p []byte) (int, error) {
	if len(p) > b.limit-b.Len() {
		return 0, errMedia
	}
	return b.Buffer.Write(p)
}
func mediaOutput(ctx context.Context, binary string, file *os.File, limit int, args ...string) ([]byte, error) {
	name, err := exec.LookPath(binary)
	if err != nil {
		return nil, errMedia
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	cmd := mediaCommand(name, args...)
	cmd.ExtraFiles = []*os.File{file}
	out := &boundedMediaOutput{limit: limit}
	cmd.Stdout = out
	if err := runMediaCommand(ctx, cmd); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errMedia
	}
	return out.Bytes(), nil
}
func probeVideo(ctx context.Context, file *os.File) (platform.SegmentInfo, error) {
	data, err := mediaOutput(ctx, "ffprobe", file, 16384, "-v", "error", "-protocol_whitelist", "file,pipe", "-f", "mov", "-select_streams", "v:0", "-show_entries", "stream=width,height,nb_frames", "-of", "json", "/proc/self/fd/3")
	if err != nil {
		return platform.SegmentInfo{}, err
	}
	var response struct {
		Streams []struct {
			Width, Height int
			Frames        string `json:"nb_frames"`
		}
	}
	if json.Unmarshal(data, &response) != nil || len(response.Streams) != 1 {
		return platform.SegmentInfo{}, errMedia
	}
	s := response.Streams[0]
	count, err := strconv.Atoi(s.Frames)
	if err != nil || count < 1 || count > 600 || s.Width < 1 || s.Height < 1 || int64(s.Width)*int64(s.Height) > maxCapturePixels {
		return platform.SegmentInfo{}, errMedia
	}
	return platform.SegmentInfo{FrameCount: count, Width: s.Width, Height: s.Height, Readable: true}, nil
}
func (m *Media) ProbeSegment(ctx context.Context, path string) (platform.SegmentInfo, error) {
	if err := ctx.Err(); err != nil {
		return platform.SegmentInfo{}, err
	}
	f, err := m.open(path)
	if err != nil {
		return platform.SegmentInfo{}, err
	}
	defer f.Close()
	if strings.EqualFold(filepath.Ext(path), ".mp4") {
		return probeVideo(ctx, f)
	}
	cfg, _, err := image.DecodeConfig(io.LimitReader(f, 64<<20))
	if err != nil {
		return platform.SegmentInfo{Readable: false}, nil
	}
	return platform.SegmentInfo{Readable: true, Width: cfg.Width, Height: cfg.Height, FrameCount: 1}, nil
}
func (m *Media) DecodeFrame(ctx context.Context, req platform.DecodeRequest) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.FrameIndex < 0 || req.MaxPixelSize < 0 {
		return nil, errMedia
	}
	f, err := m.open(req.SegmentPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if !strings.EqualFold(filepath.Ext(req.SegmentPath), ".mp4") {
		if req.FrameIndex != 0 {
			return nil, errMedia
		}
		data, err := io.ReadAll(io.LimitReader(f, (64<<20)+1))
		if err != nil || len(data) > 64<<20 {
			return nil, errMedia
		}
		return data, nil
	}
	probe, err := probeVideo(ctx, f)
	if err != nil {
		return nil, err
	}
	if req.FrameIndex >= probe.FrameCount {
		return nil, errMedia
	}
	filter := "select=eq(n\\," + strconv.Itoa(req.FrameIndex) + ")"
	if max := req.MaxPixelSize; max > 0 && (probe.Width > max || probe.Height > max) {
		width, height := probe.Width, probe.Height
		if width >= height {
			height = max * height / width
			width = max
		} else {
			width = max * width / height
			height = max
		}
		if width < 1 {
			width = 1
		}
		if height < 1 {
			height = 1
		}
		filter += ",scale=" + strconv.Itoa(width) + ":" + strconv.Itoa(height)
	}
	data, err := mediaOutput(ctx, "ffmpeg", f, 64<<20, "-hide_banner", "-loglevel", "error", "-nostdin", "-threads", "2", "-filter_threads", "1", "-protocol_whitelist", "file,pipe", "-f", "mov", "-i", "/proc/self/fd/3", "-vf", filter, "-frames:v", "1", "-fps_mode", "vfr", "-c:v", "mjpeg", "-threads", "1", "-q:v", "3", "-f", "image2pipe", "pipe:1")
	if err != nil {
		return nil, err
	}
	if _, _, err := image.DecodeConfig(bytes.NewReader(data)); err != nil {
		return nil, errMedia
	}
	return data, nil
}
func (m *Media) DecodeFrames(ctx context.Context, reqs []platform.DecodeRequest) ([][]byte, error) {
	frames := make([][]byte, 0, len(reqs))
	for _, req := range reqs {
		data, err := m.DecodeFrame(ctx, req)
		if err != nil {
			return nil, err
		}
		frames = append(frames, data)
	}
	return frames, nil
}
func (m *Media) EncodeVideo(ctx context.Context, req platform.EncodeRequest) (platform.EncodeResult, error) {
	return mediafile.New(m.root).EncodeVideo(ctx, req)
}
func (m *Media) ReadAnalysisSegment(ctx context.Context, path string, count, max int) ([]byte, error) {
	return mediafile.ReadAnalysisSegment(ctx, m.root, path, count, max)
}
