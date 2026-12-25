// Generated with AI assistance (Gemini Helium (Medium)).
package tests

import (
	"math"
	"path/filepath"
	"testing"

	"imgv/internal/editor"
	"imgv/internal/media"
)

func TestEditorResizeAndAspectRatio(t *testing.T) {
	// Percent
	w, h := editor.ComputeResizeDimensions(1200, 800, editor.Options{ResizeMode: editor.ResizePercent, Percent: 25})
	if w != 300 || h != 200 {
		t.Fatalf("percent 25: got %dx%d", w, h)
	}
	// LongEdge (downscale and no-upscale)
	w, h = editor.ComputeResizeDimensions(2400, 1200, editor.Options{ResizeMode: editor.ResizeLongEdge, LongEdge: 1200})
	if w != 1200 || h != 600 {
		t.Fatalf("long edge: got %dx%d", w, h)
	}
	w, h = editor.ComputeResizeDimensions(600, 400, editor.Options{ResizeMode: editor.ResizeLongEdge, LongEdge: 1200})
	if w != 600 || h != 400 {
		t.Fatalf("long edge no upscale: got %dx%d", w, h)
	}
	// Pixels keep aspect (width only)
	w, h = editor.ComputeResizeDimensions(1000, 500, editor.Options{ResizeMode: editor.ResizePixels, Width: 400, KeepAspect: true})
	if w != 400 || h != 200 {
		t.Fatalf("width-only keep aspect: got %dx%d", w, h)
	}
	// Aspect ratio crop clamping
	_, _, cw, ch := editor.ApplyAspectRatio(0, 0, 1000, 800, 1000, 800, 16.0/9.0)
	if cw <= 0 || ch <= 0 || cw > 1000 || ch > 800 {
		t.Fatalf("crop out of bounds: %dx%d", cw, ch)
	}
	if math.Abs(float64(cw)/float64(ch)-(16.0/9.0)) > 0.02 {
		t.Fatalf("crop ratio mismatch: %dx%d", cw, ch)
	}
}

func TestEditorOutputPathRules(t *testing.T) {
	in := filepath.Join("D:\\photos", "shot.png")
	if got := editor.ComputeOutputPath(in, editor.Options{SaveMode: editor.SaveSuffix, Suffix: "", Format: editor.FormatJPEG}); got != filepath.Join("D:\\photos", "shot_edited.jpg") {
		t.Fatalf("default suffix failed: %q", got)
	}
	if got := editor.ComputeOutputPath(in, editor.Options{SaveMode: editor.SaveOverwrite, Format: editor.FormatTIFF}); got != filepath.Join("D:\\photos", "shot.tif") {
		t.Fatalf("overwrite format failed: %q", got)
	}
	if got := editor.ComputeOutputPath(in, editor.Options{SaveMode: editor.SaveFolder, OutFolder: "D:\\out", Suffix: "_web", Format: editor.FormatWebP}); got != filepath.Join("D:\\out", "shot_web.webp") {
		t.Fatalf("folder rule failed: %q", got)
	}
}

func TestEditorExifPreserveStripAndBigEndianReset(t *testing.T) {
	src := buildFakeExifJPEG(true, 6, true) // Big Endian, Orientation=6, with APP0 JFIF
	seg := editor.ExtractJPEGExifSegment(src)
	if len(seg) == 0 {
		t.Fatal("failed to extract EXIF segment")
	}

	stripped := editor.StripJPEGExif(src)
	if len(editor.ExtractJPEGExifSegment(stripped)) != 0 {
		t.Fatal("EXIF segment was not stripped")
	}

	injected := editor.InjectJPEGExif(stripped, seg)
	info := media.ParseExif(injected)
	if info.Make != "TestMaker" || info.Orientation != 1 {
		t.Fatalf("expected Make=TestMaker and Orientation=1 after inject, got %+v", info)
	}
}
