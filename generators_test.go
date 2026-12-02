package medialibrary_test

import (
	"bytes"
	"context"
	"errors"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	ml "github.com/spatie/laravel-medialibrary-go"
)

func TestPDFGeneratorSelectsPage(t *testing.T) {
	for _, binary := range []string{"magick", "gs"} {
		if _, err := exec.LookPath(binary); err != nil {
			t.Skipf("PDF integration requires %s", binary)
		}
	}
	data, err := exec.CommandContext(t.Context(), "magick", "-size", "96x48", "xc:red", "xc:blue", "pdf:-").Output()
	noError(t, err)
	generator := ml.PDFGenerator{}
	for _, tc := range []struct {
		page int
		blue bool
	}{{0, false}, {2, true}} {
		output, err := generator.Generate(t.Context(), data, ml.Media{}, ml.Conversion{PDFPage: tc.page})
		noError(t, err)
		assertFrame(t, output, 192, 96, tc.blue)
	}
	if _, err := generator.Generate(t.Context(), data, ml.Media{}, ml.Conversion{PDFPage: -1}); err == nil {
		t.Fatal("negative PDF page accepted")
	}
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := generator.Generate(cancelled, data, ml.Media{}, ml.Conversion{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled PDF generation: %v", err)
	}
}

func TestVideoGeneratorSelectsFrameAndClampsTimestamp(t *testing.T) {
	for _, binary := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(binary); err != nil {
			t.Skipf("video integration requires %s", binary)
		}
	}
	filename := filepath.Join(t.TempDir(), "fixture.mkv")
	output, err := exec.CommandContext(t.Context(), "ffmpeg", "-v", "error",
		"-f", "lavfi", "-i", "color=c=red:s=96x48:d=1:r=10",
		"-f", "lavfi", "-i", "color=c=blue:s=96x48:d=1:r=10",
		"-filter_complex", "[0:v][1:v]concat=n=2:v=1:a=0", "-threads", "1", "-c:v", "ffv1", filename).CombinedOutput()
	if err != nil {
		t.Fatalf("create video fixture: %v: %s", err, output)
	}
	data, err := os.ReadFile(filename)
	noError(t, err)
	generator := ml.VideoGenerator{Threads: 1}
	for _, tc := range []struct {
		second float64
		blue   bool
	}{{-1, false}, {1.25, true}, {99, true}} {
		output, err := generator.Generate(t.Context(), data, ml.Media{}, ml.Conversion{VideoSecond: tc.second})
		noError(t, err)
		assertFrame(t, output, 96, 48, tc.blue)
	}
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := generator.Generate(cancelled, data, ml.Media{}, ml.Conversion{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled video generation: %v", err)
	}
}

func assertFrame(t *testing.T, data []byte, width, height int, blue bool) {
	t.Helper()
	image, err := png.Decode(bytes.NewReader(data))
	noError(t, err)
	if image.Bounds().Dx() != width || image.Bounds().Dy() != height {
		t.Fatalf("frame bounds %v, want %dx%d", image.Bounds(), width, height)
	}
	r, g, b, _ := image.At(width/2, height/2).RGBA()
	if blue && (b < 60000 || r > 1000 || g > 1000) || !blue && (r < 60000 || b > 1000 || g > 1000) {
		t.Fatalf("wrong frame color: red=%d green=%d blue=%d, want blue=%v", r, g, b, blue)
	}
}
