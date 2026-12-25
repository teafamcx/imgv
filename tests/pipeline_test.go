// Generated with AI assistance (Gemini Helium (Medium)).
package tests

import (
	"os"
	"path/filepath"
	"testing"

	"imgv/internal/editor"
	"imgv/internal/native"
)

func TestPipelineTransformAndFormatConversion(t *testing.T) {
	dir := t.TempDir()
	src := createTestPNG(t, dir, "source.png", 200, 120)

	formats := []struct {
		fmt editor.OutputFormat
		ext string
	}{
		{editor.FormatJPEG, ".jpg"},
		{editor.FormatPNG, ".png"},
		{editor.FormatBMP, ".bmp"},
		{editor.FormatTIFF, ".tif"},
	}

	for _, tc := range formats {
		dst := filepath.Join(dir, "out"+tc.ext)
		opt := editor.Options{
			RotateDeg:  90, // 200x120 -> 120x200
			FlipH:      true,
			CropX:      10,
			CropY:      20,
			CropW:      100,
			CropH:      160,
			ResizeMode: editor.ResizePixels,
			Width:      50,
			Height:     80,
			KeepAspect: false,
			Interp:     editor.InterpHigh,
			Format:     tc.fmt,
			Quality:    88,
			KeepExif:   false,
		}
		if err := editor.ProcessFile(src, dst, opt); err != nil {
			t.Fatalf("ProcessFile(%s) failed: %v", tc.fmt, err)
		}
		raw, err := os.ReadFile(dst)
		if err != nil || len(raw) == 0 {
			t.Fatalf("output missing or empty for %s: err=%v", tc.fmt, err)
		}
		dec := native.DecodeMemory(raw, 0, 0)
		defer dec.Free()
		if dec.ErrorCode != 0 {
			t.Fatalf("re-decode failed for %s (code=%d)", tc.fmt, dec.ErrorCode)
		}
		if dec.Width != 50 || dec.Height != 80 {
			t.Fatalf("format %s: got %dx%d, want 50x80", tc.fmt, dec.Width, dec.Height)
		}
	}
}

func TestPipelineRunBatchAndCancel(t *testing.T) {
	dir := t.TempDir()
	outDir := filepath.Join(dir, "batch_out")
	f1 := createTestPNG(t, dir, "one.png", 100, 80)
	f2 := createTestPNG(t, dir, "two.png", 120, 90)
	bad := filepath.Join(dir, "missing.png")

	opt := editor.Options{
		ResizeMode: editor.ResizePercent,
		Percent:    50,
		Format:     editor.FormatJPEG,
		Quality:    85,
		SaveMode:   editor.SaveFolder,
		OutFolder:  outDir,
		Suffix:     "_s",
	}

	var calls int
	prog := editor.RunBatch([]string{f1, f2, bad}, opt, nil, func(_ editor.BatchProgress) {
		calls++
	})
	if prog.Total != 3 || prog.Done != 3 || prog.Succeeded != 2 || prog.Failed != 1 || calls != 3 {
		t.Fatalf("unexpected batch result: %+v calls=%d", prog, calls)
	}
	if _, err := os.Stat(filepath.Join(outDir, "one_s.jpg")); err != nil {
		t.Fatalf("expected batch output one_s.jpg missing: %v", err)
	}

	// Pre-cancelled channel should stop immediately.
	cancel := make(chan struct{})
	close(cancel)
	progCancel := editor.RunBatch([]string{f1, f2}, opt, cancel, nil)
	if progCancel.Done != 0 {
		t.Fatalf("expected 0 done when cancelled before start, got %+v", progCancel)
	}
}
