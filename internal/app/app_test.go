// Generated with AI assistance (Gemini Helium (Medium)).
package app

import (
	"math"
	"testing"

	"imgv/internal/config"
	"imgv/internal/media"
)

func makeDummyItems(n int) []media.Item {
	items := make([]media.Item, n)
	for i := range items {
		items[i] = media.Item{Name: "img.png", FullPath: "C:\\dummy\\img.png"}
	}
	return items
}

func TestCanvasRect(t *testing.T) {
	a := New()
	a.winW, a.winH = 1000, 800
	a.src.Items = makeDummyItems(5)
	a.cfg.ShowFilmstrip = true
	a.cfg.ShowInfo = false
	a.gridMode = false

	_, _, w, h := a.canvasRect()
	if w != 1000 || h != float32(800-filmstripHeight) {
		t.Fatalf("filmstrip only: got %vx%v, want 1000x%d", w, h, 800-filmstripHeight)
	}

	a.cfg.ShowInfo = true
	_, _, w, h = a.canvasRect()
	if w != float32(1000-infoPanelWidth) || h != float32(800-filmstripHeight) {
		t.Fatalf("filmstrip+info: got %vx%v", w, h)
	}

	a.gridMode = true
	_, _, w, h = a.canvasRect()
	if w != 1000 || h != 800 {
		t.Fatalf("gridMode: got %vx%v, want 1000x800", w, h)
	}

	// Minimum size clamp
	a.winW, a.winH = 50, 50
	a.gridMode = false
	_, _, w, h = a.canvasRect()
	if w < 1 || h < 1 {
		t.Fatalf("minimum clamp failed: %vx%v", w, h)
	}
}

func TestEffectiveZoomAndRotation(t *testing.T) {
	a := New()
	a.winW, a.winH = 1000, 500
	a.cfg.ShowFilmstrip = false
	a.cfg.ShowInfo = false
	a.curW, a.curH = 2000, 1000
	a.fitMode = true
	a.rotateDeg = 0

	z := a.effectiveZoom()
	if math.Abs(float64(z-0.5)) > 1e-4 {
		t.Fatalf("0deg fit zoom: got %v, want 0.5", z)
	}

	// 90deg swaps width/height -> 1000x2000 inside 1000x500 -> zoom 0.25
	a.rotateDeg = 90
	z = a.effectiveZoom()
	if math.Abs(float64(z-0.25)) > 1e-4 {
		t.Fatalf("90deg fit zoom: got %v, want 0.25", z)
	}

	// Manual zoom overrides fitMode
	a.fitMode = false
	a.zoom = 1.75
	if got := a.effectiveZoom(); got != 1.75 {
		t.Fatalf("manual zoom: got %v, want 1.75", got)
	}
}

func TestEffectiveZoomFitModes(t *testing.T) {
	a := New()
	a.winW, a.winH = 1000, 600
	a.cfg.ShowFilmstrip = false
	a.cfg.ShowInfo = false
	a.curW, a.curH = 500, 1000
	a.fitMode = true
	a.rotateDeg = 0

	// Width fit: 1000 / 500 = 2.0
	a.fitKind = fitWidth
	if z := a.effectiveZoom(); math.Abs(float64(z-2.0)) > 1e-4 {
		t.Fatalf("fitWidth: got %v, want 2.0", z)
	}
	// Height fit: 600 / 1000 = 0.6
	a.fitKind = fitHeight
	if z := a.effectiveZoom(); math.Abs(float64(z-0.6)) > 1e-4 {
		t.Fatalf("fitHeight: got %v, want 0.6", z)
	}
	// Cover: max(2.0, 0.6) = 2.0
	a.fitKind = fitCover
	if z := a.effectiveZoom(); math.Abs(float64(z-2.0)) > 1e-4 {
		t.Fatalf("fitCover: got %v, want 2.0", z)
	}
	// No upscale: small image stays at 1.0
	a.curW, a.curH = 200, 100
	a.fitKind = fitNoUpscale
	if z := a.effectiveZoom(); math.Abs(float64(z-1.0)) > 1e-4 {
		t.Fatalf("fitNoUpscale (small): got %v, want 1.0", z)
	}
	// No upscale: large image shrinks to fit (500 / 1000 = 0.5)
	a.curW, a.curH = 2000, 1200
	if z := a.effectiveZoom(); math.Abs(float64(z-0.5)) > 1e-4 {
		t.Fatalf("fitNoUpscale (large): got %v, want 0.5", z)
	}
}

func TestZoomAtAndClamping(t *testing.T) {
	a := New()
	a.winW, a.winH = 800, 600
	a.cfg.ShowFilmstrip = false
	a.cfg.ShowInfo = false
	a.curBmp = 1 // non-zero sentinel; RequestRepaint is no-op without hwnd
	a.curW, a.curH = 800, 600
	a.fitMode = true
	a.panX, a.panY = 0, 0

	// Zoom in 2x at cursor (600, 300) -> dx=+200, ratio=2 -> panX becomes -200
	a.zoomAt(2.0, 600, 300)
	if a.fitMode {
		t.Fatal("zoomAt should disable fitMode")
	}
	if math.Abs(float64(a.zoom-2.0)) > 1e-4 {
		t.Fatalf("zoom got %v, want 2.0", a.zoom)
	}
	if math.Abs(float64(a.panX+200)) > 1e-3 || math.Abs(float64(a.panY)) > 1e-3 {
		t.Fatalf("pan got (%v, %v), want (-200, 0)", a.panX, a.panY)
	}

	// Upper and lower clamps
	a.zoomAt(1000, 400, 300)
	if a.zoom != 32.0 {
		t.Fatalf("upper clamp got %v, want 32.0", a.zoom)
	}
	a.zoomAt(0.0001, 400, 300)
	if a.zoom != 0.05 {
		t.Fatalf("lower clamp got %v, want 0.05", a.zoom)
	}
}

func TestFilmstripScrollAndHitTest(t *testing.T) {
	a := New()
	a.winW, a.winH = 400, 600
	a.cfg.ShowInfo = false
	a.src.Items = makeDummyItems(20)
	a.filmScrollX = 0

	a.ensureFilmstripVisible(10)
	if a.filmScrollX <= 0 {
		t.Fatalf("expected filmScrollX to advance, got %v", a.filmScrollX)
	}

	a.ensureFilmstripVisible(0)
	if a.filmScrollX != 0 {
		t.Fatalf("expected filmScrollX back to 0, got %v", a.filmScrollX)
	}

	if idx := a.hitTestFilmstrip(10); idx != 0 {
		t.Fatalf("hitTestFilmstrip(10) = %d, want 0", idx)
	}
	if idx := a.hitTestFilmstrip(84*2 + 5); idx != 2 {
		t.Fatalf("hitTestFilmstrip(173) = %d, want 2", idx)
	}
	if idx := a.hitTestFilmstrip(-10); idx != -1 {
		t.Fatalf("hitTestFilmstrip(-10) = %d, want -1", idx)
	}
}

func TestGridLayoutAndHitTest(t *testing.T) {
	a := New()
	a.winW, a.winH = 720, 400
	a.src.Items = makeDummyItems(30)
	cols := a.gridColumns()
	if cols < 1 {
		t.Fatalf("expected cols >= 1, got %d", cols)
	}
	a.gridSelected = 25
	a.ensureGridVisible()
	if a.gridScrollY <= 0 {
		t.Fatalf("expected gridScrollY > 0, got %v", a.gridScrollY)
	}

	a.gridScrollY = -999
	a.clampGridScroll()
	if a.gridScrollY != 0 {
		t.Fatalf("expected gridScrollY clamped to 0, got %v", a.gridScrollY)
	}

	if idx := a.hitTestGrid(25, 25); idx != 0 {
		t.Fatalf("hitTestGrid(25,25) = %d, want 0", idx)
	}
	if idx := a.hitTestGrid(5, 5); idx != -1 {
		t.Fatalf("hitTestGrid(5,5) = %d, want -1", idx)
	}
}

func TestFormatBytesAndResetTransform(t *testing.T) {
	cases := []struct {
		in   int64
		want string
	}{
		{512, "512 B"},
		{2048, "2.0 KB"},
		{5 * 1024 * 1024, "5.00 MB"},
		{2 * 1024 * 1024 * 1024, "2.00 GB"},
	}
	for _, tc := range cases {
		if got := formatBytes(tc.in); got != tc.want {
			t.Errorf("formatBytes(%d) = %q, want %q", tc.in, got, tc.want)
		}
	}

	a := New()
	a.fitMode = false
	a.zoom = 3.0
	a.panX, a.panY = 100, -50
	a.rotateDeg = 180
	a.flipH, a.flipV = true, true
	a.resetTransform()
	if !a.fitMode || a.zoom != 1.0 || a.panX != 0 || a.panY != 0 || a.rotateDeg != 0 || a.flipH || a.flipV {
		t.Fatalf("resetTransform did not clear state properly")
	}
}

func TestWrapToFirstConfirmation(t *testing.T) {
	a := New()
	a.src.Items = makeDummyItems(3)
	a.index = 2 // last image

	// First "next" arms confirmation and stays on last image.
	a.executeAction(config.ActionNextImage, 0, 0)
	if !a.wrapNextArmed || a.index != 2 {
		t.Fatalf("expected wrapNextArmed=true and index=2, got armed=%v idx=%d", a.wrapNextArmed, a.index)
	}
	if a.toastText == "" {
		t.Fatal("expected confirmation toast message")
	}

	// Second "next" wraps to index 0 and clears arm flag.
	a.executeAction(config.ActionNextImage, 0, 0)
	if a.wrapNextArmed || a.index != 0 {
		t.Fatalf("expected wrapNextArmed=false and index=0, got armed=%v idx=%d", a.wrapNextArmed, a.index)
	}

	// Reverse direction: first "prev" on index 0 arms confirmation and stays.
	a.src.Items = makeDummyItems(3)
	a.index = 0
	a.executeAction(config.ActionPrevImage, 0, 0)
	if !a.wrapPrevArmed || a.index != 0 {
		t.Fatalf("expected wrapPrevArmed=true and index=0, got armed=%v idx=%d", a.wrapPrevArmed, a.index)
	}
	if a.toastText == "" {
		t.Fatal("expected confirmation toast message for prev wrap")
	}

	// Second "prev" wraps to last image (index 2).
	a.executeAction(config.ActionPrevImage, 0, 0)
	if a.wrapPrevArmed || a.index != 2 {
		t.Fatalf("expected wrapPrevArmed=false and index=2, got armed=%v idx=%d", a.wrapPrevArmed, a.index)
	}

	// Switching direction disarms previous wrap flag.
	a.executeAction(config.ActionNextImage, 0, 0) // arms next
	a.executeAction(config.ActionPrevImage, 0, 0) // moves prev, disarms next
	if a.wrapNextArmed {
		t.Fatal("expected ActionPrevImage to disarm wrapNextArmed")
	}

	// Timer expiry clears both confirmation states.
	a.index = 0
	a.executeAction(config.ActionPrevImage, 0, 0)
	a.onTimer(timerToastID)
	if a.wrapPrevArmed || a.wrapNextArmed {
		t.Fatal("expected toast timer to disarm wrap flags")
	}

	// Single image should not arm wrap in either direction.
	a.src.Items = makeDummyItems(1)
	a.index = 0
	a.executeAction(config.ActionNextImage, 0, 0)
	a.executeAction(config.ActionPrevImage, 0, 0)
	if a.wrapNextArmed || a.wrapPrevArmed {
		t.Fatal("single image should not arm wrap flags")
	}
}
