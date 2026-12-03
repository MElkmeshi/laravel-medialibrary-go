package medialibrary

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	temporarydirectory "github.com/spatie/temporary-directory-go"
)

// Generator turns a source file into image bytes before image manipulations run.
// Register generators in priority order. The first supported generator wins.
type Generator interface {
	Supports(Media) bool
	Generate(context.Context, []byte, Media, Conversion) ([]byte, error)
}

func DefaultGenerators() []Generator {
	return []Generator{PDFGenerator{}, VideoGenerator{}, RasterGenerator{}}
}

type RasterGenerator struct{}

func (RasterGenerator) Supports(m Media) bool {
	return strings.HasPrefix(m.MIMEType, "image/") || slices.Contains([]string{"jpg", "jpeg", "png", "gif", "webp", "avif", "svg", "tif", "tiff", "heic", "heif", "bmp"}, strings.TrimPrefix(strings.ToLower(filepath.Ext(m.FileName)), "."))
}
func (RasterGenerator) Generate(ctx context.Context, data []byte, _ Media, _ Conversion) ([]byte, error) {
	return data, ctx.Err()
}

type PDFGenerator struct {
	Binary  string
	Timeout time.Duration
}

func (PDFGenerator) Supports(m Media) bool {
	return m.MIMEType == "application/pdf" || strings.EqualFold(filepath.Ext(m.FileName), ".pdf")
}

func (g PDFGenerator) Generate(ctx context.Context, data []byte, _ Media, c Conversion) ([]byte, error) {
	page := c.PDFPage
	if page == 0 {
		page = 1
	}
	if page < 1 {
		return nil, fmt.Errorf("medialibrary: PDF page must be positive")
	}
	binary := g.Binary
	if binary == "" {
		binary = "magick"
	}
	timeout := g.Timeout
	if timeout == 0 {
		timeout = 5 * time.Minute
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return runGenerator(ctx, data, binary, "-density", "144", fmt.Sprintf("pdf:-[%d]", page-1), "-background", "white", "-alpha", "remove", "png:-")
}

type VideoGenerator struct {
	FFmpegBinary, FFprobeBinary string
	Timeout                     time.Duration
	Threads                     int
}

func (VideoGenerator) Supports(m Media) bool {
	return strings.HasPrefix(m.MIMEType, "video/") || slices.Contains([]string{".mp4", ".m4v", ".mov", ".webm"}, strings.ToLower(filepath.Ext(m.FileName)))
}

func (g VideoGenerator) Generate(ctx context.Context, data []byte, _ Media, c Conversion) (output []byte, err error) {
	if math.IsNaN(c.VideoSecond) || math.IsInf(c.VideoSecond, 0) || g.Threads < 0 {
		return nil, fmt.Errorf("medialibrary: invalid video settings")
	}
	ffmpeg, ffprobe := g.FFmpegBinary, g.FFprobeBinary
	if ffmpeg == "" {
		ffmpeg = "ffmpeg"
	}
	if ffprobe == "" {
		ffprobe = "ffprobe"
	}
	timeout := g.Timeout
	if timeout == 0 {
		timeout = 15 * time.Minute
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	dir, err := temporarydirectory.New()
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, dir.Close()) }()
	source := filepath.Join(dir.Path(), "source")
	if err := os.WriteFile(source, data, 0o600); err != nil {
		return nil, err
	}
	durationBytes, err := runGenerator(ctx, nil, ffprobe, "-v", "error", "-show_entries", "format=duration", "-of", "default=noprint_wrappers=1:nokey=1", source)
	if err != nil {
		return nil, err
	}
	duration, err := strconv.ParseFloat(strings.TrimSpace(string(durationBytes)), 64)
	if err != nil || math.IsNaN(duration) || math.IsInf(duration, 0) || duration <= 0 {
		return nil, fmt.Errorf("medialibrary: video has no finite positive duration")
	}
	second := max(0, c.VideoSecond)
	if second >= duration {
		second = max(0, duration-1)
	}
	output, err = runGenerator(ctx, nil, ffmpeg, "-v", "error", "-nostdin", "-ss", strconv.FormatFloat(second, 'f', -1, 64), "-i", source, "-threads", strconv.Itoa(g.Threads), "-frames:v", "1", "-f", "image2pipe", "-vcodec", "png", "pipe:1")
	if err == nil && len(output) == 0 {
		err = fmt.Errorf("medialibrary: video produced no frame")
	}
	return output, err
}

func runGenerator(ctx context.Context, input []byte, binary string, args ...string) ([]byte, error) {
	command := exec.CommandContext(ctx, binary, args...)
	command.WaitDelay = time.Second
	command.Stdin = bytes.NewReader(input)
	var output, stderr bytes.Buffer
	command.Stdout, command.Stderr = &output, &stderr
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("medialibrary: %s: %w: %s", filepath.Base(binary), err, strings.TrimSpace(stderr.String()))
	}
	return output.Bytes(), nil
}
