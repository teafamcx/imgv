// Generated with AI assistance (Gemini Helium (Medium)).
package editor

import (
	"path/filepath"
	"testing"
)

func TestComputeResizeDimensions(t *testing.T) {
	w, h := ComputeResizeDimensions(2000, 1000, Options{ResizeMode: ResizePercent, Percent: 50})
	if w != 1000 || h != 500 {
		t.Fatalf("percent 50%%: got %dx%d, want 1000x500", w, h)
	}
	w, h = ComputeResizeDimensions(2000, 1000, Options{ResizeMode: ResizeLongEdge, LongEdge: 800})
	if w != 800 || h != 400 {
		t.Fatalf("long edge 800: got %dx%d, want 800x400", w, h)
	}
	w, h = ComputeResizeDimensions(400, 300, Options{ResizeMode: ResizeLongEdge, LongEdge: 800})
	if w != 400 || h != 300 {
		t.Fatalf("long edge no upscale: got %dx%d, want 400x300", w, h)
	}
	w, h = ComputeResizeDimensions(1000, 500, Options{ResizeMode: ResizePixels, Width: 500, Height: 500, KeepAspect: true})
	if w != 500 || h != 250 {
		t.Fatalf("pixels keep aspect: got %dx%d, want 500x250", w, h)
	}
	w, h = ComputeResizeDimensions(1000, 500, Options{ResizeMode: ResizePixels, Width: 500, Height: 500, KeepAspect: false})
	if w != 500 || h != 500 {
		t.Fatalf("pixels free: got %dx%d, want 500x500", w, h)
	}
}

func TestComputeOutputPath(t *testing.T) {
	in := filepath.Join("C:\\pics", "photo.png")
	got := ComputeOutputPath(in, Options{SaveMode: SaveSuffix, Suffix: "_sm", Format: FormatJPEG})
	want := filepath.Join("C:\\pics", "photo_sm.jpg")
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	got = ComputeOutputPath(in, Options{SaveMode: SaveOverwrite, Format: FormatPNG})
	want = filepath.Join("C:\\pics", "photo.png")
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	got = ComputeOutputPath(in, Options{SaveMode: SaveFolder, OutFolder: "C:\\out", Suffix: "", Format: FormatWebP})
	want = filepath.Join("C:\\out", "photo.webp")
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestJPEGExifStripAndInject(t *testing.T) {
	// Minimal fake JPEG with SOI + APP1 Exif + EOI
	exifPayload := []byte{
		'E', 'x', 'i', 'f', 0, 0,
		'I', 'I', 0x2A, 0x00, 0x08, 0x00, 0x00, 0x00, // TIFF header
		0x01, 0x00, // 1 IFD entry
		0x12, 0x01, 0x03, 0x00, 0x01, 0x00, 0x00, 0x00, 0x06, 0x00, 0x00, 0x00, // Orientation = 6
		0x00, 0x00, 0x00, 0x00,
	}
	segLen := len(exifPayload) + 2
	src := []byte{0xFF, 0xD8, 0xFF, 0xE1, byte(segLen >> 8), byte(segLen)}
	src = append(src, exifPayload...)
	src = append(src, 0xFF, 0xD9)

	seg := ExtractJPEGExifSegment(src)
	if len(seg) == 0 {
		t.Fatal("expected EXIF segment extracted")
	}

	stripped := StripJPEGExif(src)
	if len(ExtractJPEGExifSegment(stripped)) != 0 {
		t.Fatal("expected EXIF stripped")
	}

	injected := InjectJPEGExif(stripped, seg)
	gotSeg := ExtractJPEGExifSegment(injected)
	if len(gotSeg) == 0 {
		t.Fatal("expected EXIF re-injected")
	}
	// Check Orientation reset to 1 (little-endian at offset 10+8+2+8 = 28)
	if gotSeg[28] != 1 || gotSeg[29] != 0 {
		t.Fatalf("expected orientation reset to 1, got %d %d", gotSeg[28], gotSeg[29])
	}
}
