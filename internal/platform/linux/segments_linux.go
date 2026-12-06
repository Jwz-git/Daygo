package linux

import (
	"context"
	"fmt"
	"image"
	"image/draw"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/Jwz-git/Daygo/internal/platform"
)

type segmentCodec struct{ name, device string }
type segmentProcess struct {
	cmd                   *exec.Cmd
	input                 io.WriteCloser
	file                  *os.File
	done                  chan struct{}
	err                   error
	path, root            string
	width, height, frames int
	started               time.Time
}

type segmentWriter struct {
	disabled                bool // deterministic JPEG-only fixtures
	checked                 bool
	probeWidth, probeHeight int
	binary                  string
	codec                   segmentCodec
	active                  *segmentProcess
	failure                 error
}

func mediaCommand(binary string, args ...string) *exec.Cmd {
	cmd := exec.Command(binary, args...)
	// No shell, inherited capture descriptors, logs, or orphan encoder on host death.
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
	return cmd
}

func (c segmentCodec) options() []string {
	if c.device != "" {
		return []string{"-vf", "format=nv12,hwupload", "-c:v", c.name, "-qp", "24", "-bf", "0"}
	}
	return []string{"-vf", "format=yuv420p", "-c:v", "libx264", "-preset", "veryfast", "-tune", "zerolatency", "-crf", "23", "-threads", "2", "-bf", "0"}
}
func (c segmentCodec) prefix() []string {
	args := []string{"-hide_banner", "-loglevel", "error", "-nostdin", "-filter_threads", "1"}
	if c.device != "" {
		args = append(args, "-vaapi_device", c.device)
	}
	return args
}

// Probe actual encoding, not just an encoder name compiled into FFmpeg. Cache
// the result for this adapter lifetime; a restart retries changed installations.
func (s *segmentWriter) discover(ctx context.Context, width, height int) {
	if s.disabled || (s.checked && s.probeWidth == width && s.probeHeight == height) {
		return
	}
	s.checked = true
	s.probeWidth, s.probeHeight = width, height
	defer func() {
		if ctx.Err() != nil {
			s.checked = false
		}
	}()
	s.binary = ""
	binary, err := exec.LookPath("ffmpeg")
	if err != nil {
		return
	}
	if _, err = exec.LookPath("ffprobe"); err != nil {
		return
	}
	devices, _ := filepath.Glob("/dev/dri/renderD*")
	var codecs []segmentCodec
	for _, name := range []string{"hevc_vaapi", "h264_vaapi"} {
		for _, device := range devices {
			codecs = append(codecs, segmentCodec{name, device})
		}
	}
	codecs = append(codecs, segmentCodec{name: "libx264"})
	hardwareDeadline := time.Now().Add(4 * time.Second)
	for _, codec := range codecs {
		if ctx.Err() != nil {
			s.checked = false
			return
		}
		budget := 2 * time.Second
		if codec.device != "" {
			remaining := time.Until(hardwareDeadline)
			if remaining <= 0 {
				continue
			}
			if remaining < budget {
				budget = remaining
			}
		}
		probeCtx, cancel := context.WithTimeout(ctx, budget)
		args := append(codec.prefix(), "-f", "lavfi", "-i", fmt.Sprintf("color=c=black:s=%dx%d:r=1", width, height), "-frames:v", "1")
		args = append(args, codec.options()...)
		args = append(args, "-f", "null", "-")
		cmd := mediaCommand(binary, args...)
		err = runMediaCommand(probeCtx, cmd)
		cancel()
		if err == nil {
			s.binary = binary
			s.codec = codec
			return
		}
	}
}

// runMediaCommand bounds even hung native codecs and waits for process reaping.
func runMediaCommand(ctx context.Context, cmd *exec.Cmd) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, func() { _ = cmd.Process.Kill() })
	defer stop()
	err := cmd.Wait()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

func (s *segmentWriter) append(ctx context.Context, root string, img image.Image, now time.Time) (platform.CaptureResult, bool, error) {
	if s.failure != nil {
		return platform.CaptureResult{}, true, s.failure
	}
	if err := ctx.Err(); err != nil {
		return platform.CaptureResult{}, false, err
	}
	bounds := img.Bounds()
	// YUV420 encoders require even dimensions. Keep exact pixels for unusual
	// geometries using JPEG rather than silently cropping screenshot content.
	if bounds.Dx()%2 != 0 || bounds.Dy()%2 != 0 {
		if err := s.close(context.WithoutCancel(ctx)); err != nil {
			return platform.CaptureResult{}, true, err
		}
		return platform.CaptureResult{}, false, nil
	}
	if p := s.active; p != nil && (p.root != root || p.width != bounds.Dx() || p.height != bounds.Dy() || p.frames >= 600 || now.Sub(p.started) >= 600*time.Second) {
		if p.width != bounds.Dx() || p.height != bounds.Dy() {
			s.checked = false
		}
		if err := s.close(context.WithoutCancel(ctx)); err != nil {
			return platform.CaptureResult{}, true, err
		}
	}
	s.discover(ctx, bounds.Dx(), bounds.Dy())
	if err := ctx.Err(); err != nil {
		return platform.CaptureResult{}, true, err
	}
	if s.binary == "" || s.disabled {
		return platform.CaptureResult{}, false, nil
	}
	if s.active == nil {
		if err := s.start(root, bounds.Dx(), bounds.Dy(), now); err != nil {
			return platform.CaptureResult{}, true, err
		}
	}
	p := s.active
	select {
	case <-p.done:
		s.failure = captureFailure(platform.CaptureIO)
		return platform.CaptureResult{}, true, s.failure
	default:
	}
	// Borrow contiguous RGBA where possible. Only one frame is live; no segment
	// queue accumulates while the encoder is slow.
	rgba, ok := img.(*image.RGBA)
	if !ok {
		rgba = image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
		draw.Draw(rgba, rgba.Bounds(), img, bounds.Min, draw.Src)
	}
	// Once bytes enter rawvideo, finish this frame even if recorder.Stop cancels
	// its loop. A partial frame would corrupt the active segment. Keep the
	// original deadline and an independent ceiling so blocked I/O still ends.
	budget := 8 * time.Second
	if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) < budget {
		budget = time.Until(deadline)
	}
	writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), budget)
	defer cancel()
	stop := context.AfterFunc(writeCtx, func() { _ = p.cmd.Process.Kill() })
	var err error
	for y := 0; y < bounds.Dy(); y++ {
		off := rgba.PixOffset(rgba.Rect.Min.X, rgba.Rect.Min.Y+y)
		_, err = p.input.Write(rgba.Pix[off : off+bounds.Dx()*4])
		if err != nil {
			break
		}
	}
	stop()
	if err != nil || writeCtx.Err() != nil {
		s.failure = captureFailure(platform.CaptureIO)
		_ = p.cmd.Process.Kill()
		return platform.CaptureResult{}, true, s.failure
	}
	info, err := p.file.Stat()
	if err != nil {
		return platform.CaptureResult{}, true, captureFailure(platform.CaptureIO)
	}
	result := platform.CaptureResult{CapturedAt: now, Width: bounds.Dx(), Height: bounds.Dy(), SegmentPath: p.path, FrameIndex: p.frames, FileSize: info.Size()}
	p.frames++
	return result, true, nil
}

func (s *segmentWriter) start(root string, width, height int, now time.Time) error {
	dir := filepath.Join(root, "segments")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return captureFailure(platform.CaptureIO)
	}
	file, err := os.CreateTemp(dir, "linux-*.mp4")
	if err != nil {
		return captureFailure(platform.CaptureIO)
	}
	args := append(s.codec.prefix(), "-probesize", "32", "-analyzeduration", "0", "-fpsprobesize", "0", "-protocol_whitelist", "pipe", "-f", "rawvideo", "-pixel_format", "rgba", "-video_size", fmt.Sprintf("%dx%d", width, height), "-framerate", "1", "-i", "pipe:0", "-an")
	args = append(args, s.codec.options()...)
	args = append(args, "-g", strconv.Itoa(30), "-flush_packets", "1", "-f", "mp4", "-y", "/proc/self/fd/3")
	cmd := mediaCommand(s.binary, args...)
	cmd.ExtraFiles = []*os.File{file}
	input, err := cmd.StdinPipe()
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		if input != nil {
			_ = input.Close()
		}
		_ = file.Close()
		_ = os.Remove(file.Name())
		return captureFailure(platform.CaptureIO)
	}
	p := &segmentProcess{cmd: cmd, input: input, file: file, done: make(chan struct{}), root: root, path: "segments/" + filepath.Base(file.Name()), width: width, height: height, started: now}
	go func() { p.err = cmd.Wait(); close(p.done) }()
	s.active = p
	return nil
}

func (s *segmentWriter) close(ctx context.Context) error {
	if s.active == nil {
		return s.failure
	}
	p := s.active
	_ = p.input.Close()
	closeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	select {
	case <-p.done:
	case <-closeCtx.Done():
		_ = p.cmd.Process.Kill()
		<-p.done
		s.failure = captureFailure(platform.CaptureIO)
	}
	if p.err != nil {
		s.failure = captureFailure(platform.CaptureIO)
	}
	if err := p.file.Sync(); err != nil {
		s.failure = captureFailure(platform.CaptureIO)
	}
	_ = p.file.Close()
	s.active = nil
	// Sticky failure: never tell recorder an unfinalized segment is safe to
	// release. Restart reconciliation owns damaged segments.
	return s.failure
}
