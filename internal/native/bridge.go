// Generated with AI assistance (Gemini Helium (Medium)).
package native

/*
#cgo CXXFLAGS: -std=c++17 -O2 -DUNICODE -D_UNICODE
#cgo LDFLAGS: -ld2d1 -ldwrite -lwindowscodecs -lole32 -luuid -lshell32 -lshlwapi -lgdi32 -luser32 -static -static-libstdc++ -static-libgcc
#include "win_bridge.h"
#include <stdlib.h>
*/
import "C"
import (
	"unsafe"
)

// Context menu command IDs mirroring win_bridge.h.
const (
	CmdOpenFile         = int(C.CMD_OPEN_FILE)
	CmdOpenFolder       = int(C.CMD_OPEN_FOLDER)
	CmdRename           = int(C.CMD_RENAME)
	CmdTrash            = int(C.CMD_TRASH)
	CmdCopyTo           = int(C.CMD_COPY_TO)
	CmdMoveTo           = int(C.CMD_MOVE_TO)
	CmdCopyImage        = int(C.CMD_COPY_IMAGE)
	CmdCopyPath         = int(C.CMD_COPY_PATH)
	CmdOpenExplorer     = int(C.CMD_OPEN_EXPLORER)
	CmdOpenEditor       = int(C.CMD_OPEN_EDITOR)
	CmdToggleFilmstrip  = int(C.CMD_TOGGLE_FILMSTRIP)
	CmdToggleGrid       = int(C.CMD_TOGGLE_GRID)
	CmdToggleInfo       = int(C.CMD_TOGGLE_INFO)
	CmdToggleChecker    = int(C.CMD_TOGGLE_CHECKER)
	CmdToggleSmooth     = int(C.CMD_TOGGLE_SMOOTH)
	CmdToggleFullscreen = int(C.CMD_TOGGLE_FULLSCREEN)
	CmdSortName         = int(C.CMD_SORT_NAME)
	CmdSortMTime        = int(C.CMD_SORT_MTIME)
	CmdSortSize         = int(C.CMD_SORT_SIZE)
	CmdSortDesc         = int(C.CMD_SORT_DESC)
	CmdFitContain       = int(C.CMD_FIT_CONTAIN)
	CmdFitWidth         = int(C.CMD_FIT_WIDTH)
	CmdFitHeight        = int(C.CMD_FIT_HEIGHT)
	CmdFitCover         = int(C.CMD_FIT_COVER)
	CmdFitNoUpscale     = int(C.CMD_FIT_NO_UPSCALE)
	CmdActualSize       = int(C.CMD_ACTUAL_SIZE)
	CmdZoomIn           = int(C.CMD_ZOOM_IN)
	CmdZoomOut          = int(C.CMD_ZOOM_OUT)
	CmdSettings         = int(C.CMD_SETTINGS)
)

// Callbacks receives Win32/UI events from the native bridge.
type Callbacks struct {
	OnPaint       func()
	OnResize      func(w, h int)
	OnKeyDown     func(vk int, ctrl, shift, alt bool)
	OnWheel       func(delta, x, y int, ctrl, shift, alt bool)
	OnMouseButton func(button int, down bool, x, y int, ctrl, shift, alt bool)
	OnMouseMove   func(x, y int)
	OnDropFile    func(path string)
	OnTimer       func(id int)
	OnCommand     func(id int)
}

var activeCallbacks Callbacks

// DecodedImage holds a decoded PBGRA32 image buffer allocated in C heap.
type DecodedImage struct {
	Pixels     unsafe.Pointer
	Width      int
	Height     int
	Stride     int
	FrameCount int
	DelayMs    int
	ErrorCode  int // 0=OK, 1=decode error, 2=codec missing (e.g. AVIF)
}

// Free releases the C pixel buffer.
func (d *DecodedImage) Free() {
	if d.Pixels != nil {
		C.imgv_free_pixels(d.Pixels)
		d.Pixels = nil
	}
}

// Bitmap represents an opaque ID2D1Bitmap pointer owned by the UI thread.
type Bitmap uintptr

// Init initializes COM, Direct2D, DirectWrite, and WIC.
func Init() int { return int(C.imgv_init()) }

// Shutdown releases native resources.
func Shutdown() { C.imgv_shutdown() }

// SetCallbacks installs event handlers.
func SetCallbacks(cb Callbacks) { activeCallbacks = cb }

// CreateWindow creates and shows the main window.
func CreateWindow(title string, w, h int) int {
	cs := C.CString(title)
	defer C.free(unsafe.Pointer(cs))
	return int(C.imgv_create_window(cs, C.int(w), C.int(h)))
}

// RunLoop blocks on the Win32 message loop.
func RunLoop() { C.imgv_run_loop() }

// RequestRepaint invalidates the window client area.
func RequestRepaint() { C.imgv_request_repaint() }

// SetTitle updates the window title.
func SetTitle(title string) {
	cs := C.CString(title)
	defer C.free(unsafe.Pointer(cs))
	C.imgv_set_title(cs)
}

// SetFullscreen toggles borderless fullscreen.
func SetFullscreen(full bool) {
	v := 0
	if full {
		v = 1
	}
	C.imgv_set_fullscreen(C.int(v))
}

// IsFullscreen reports whether fullscreen is active.
func IsFullscreen() bool { return C.imgv_is_fullscreen() != 0 }

// GetClientSize returns the window client dimensions.
func GetClientSize() (int, int) {
	var w, h C.int
	C.imgv_get_client_size(&w, &h)
	return int(w), int(h)
}

// SetTimer starts a Win32 timer.
func SetTimer(id, ms int) { C.imgv_set_timer(C.int(id), C.int(ms)) }

// KillTimer stops a Win32 timer.
func KillTimer(id int) { C.imgv_kill_timer(C.int(id)) }

// GetHWND returns the native window handle.
func GetHWND() uintptr { return uintptr(C.imgv_get_hwnd()) }

// Quit closes the window.
func Quit() { C.imgv_quit() }

// ShowContextMenu displays the native Win32 popup menu at client coordinates (x,y).
func ShowContextMenu(x, y int, isArchive, showFilmstrip, showInfo, showChecker, smooth bool, sortBy string, sortDesc bool, fitKind int) {
	b := func(v bool) C.int {
		if v {
			return 1
		}
		return 0
	}
	sb := 0
	switch sortBy {
	case "mtime":
		sb = 1
	case "size":
		sb = 2
	}
	C.imgv_show_context_menu(C.int(x), C.int(y), b(isArchive), b(showFilmstrip), b(showInfo), b(showChecker), b(smooth), C.int(sb), b(sortDesc), C.int(fitKind))
}

// DecodeMemory decodes image bytes with WIC. maxSide=0 keeps full resolution.
func DecodeMemory(data []byte, maxSide, frameIndex int) DecodedImage {
	if len(data) == 0 {
		return DecodedImage{ErrorCode: 1}
	}
	r := C.imgv_decode_memory(unsafe.Pointer(&data[0]), C.int(len(data)), C.int(maxSide), C.int(frameIndex))
	return DecodedImage{
		Pixels:     r.pixels,
		Width:      int(r.width),
		Height:     int(r.height),
		Stride:     int(r.stride),
		FrameCount: int(r.frame_count),
		DelayMs:    int(r.delay_ms),
		ErrorCode:  int(r.error_code),
	}
}

// CreateBitmap uploads a decoded image to Direct2D (UI thread only).
func CreateBitmap(d *DecodedImage) Bitmap {
	if d == nil || d.Pixels == nil {
		return 0
	}
	p := C.imgv_d2d_create_bitmap(d.Pixels, C.int(d.Width), C.int(d.Height), C.int(d.Stride))
	return Bitmap(uintptr(p))
}

// ReleaseBitmap releases an ID2D1Bitmap.
func ReleaseBitmap(b Bitmap) {
	if b != 0 {
		C.imgv_d2d_release_bitmap(unsafe.Pointer(b))
	}
}

func BeginDraw() bool { return C.imgv_d2d_begin_draw() == 0 }
func EndDraw()        { C.imgv_d2d_end_draw() }
func Clear(argb uint32) {
	C.imgv_d2d_clear(C.uint32_t(argb))
}
func FillRect(x, y, w, h float32, argb uint32) {
	C.imgv_d2d_fill_rect(C.float(x), C.float(y), C.float(w), C.float(h), C.uint32_t(argb))
}
func DrawRect(x, y, w, h float32, argb uint32, stroke float32) {
	C.imgv_d2d_draw_rect(C.float(x), C.float(y), C.float(w), C.float(h), C.uint32_t(argb), C.float(stroke))
}
func FillRoundedRect(x, y, w, h, r float32, argb uint32) {
	C.imgv_d2d_fill_rounded_rect(C.float(x), C.float(y), C.float(w), C.float(h), C.float(r), C.uint32_t(argb))
}
func DrawCheckerboard(x, y, w, h, tile float32, c1, c2 uint32) {
	C.imgv_d2d_draw_checkerboard(C.float(x), C.float(y), C.float(w), C.float(h), C.float(tile), C.uint32_t(c1), C.uint32_t(c2))
}
func PushClip(x, y, w, h float32) {
	C.imgv_d2d_push_clip(C.float(x), C.float(y), C.float(w), C.float(h))
}
func PopClip() { C.imgv_d2d_pop_clip() }

func DrawBitmapTransformed(b Bitmap, cx, cy, drawW, drawH, rotateDeg float32, flipH, flipV, smooth bool, opacity float32) {
	if b == 0 {
		return
	}
	fh, fv, sm := 0, 0, 0
	if flipH {
		fh = 1
	}
	if flipV {
		fv = 1
	}
	if smooth {
		sm = 1
	}
	C.imgv_d2d_draw_bitmap_transformed(unsafe.Pointer(b), C.float(cx), C.float(cy), C.float(drawW), C.float(drawH),
		C.float(rotateDeg), C.int(fh), C.int(fv), C.int(sm), C.float(opacity))
}

func DrawBitmapFit(b Bitmap, x, y, w, h float32, cropFill, smooth bool, opacity float32) {
	if b == 0 {
		return
	}
	cf, sm := 0, 0
	if cropFill {
		cf = 1
	}
	if smooth {
		sm = 1
	}
	C.imgv_d2d_draw_bitmap_fit(unsafe.Pointer(b), C.float(x), C.float(y), C.float(w), C.float(h), C.int(cf), C.int(sm), C.float(opacity))
}

func DrawText(text string, x, y, w, h, fontSize float32, argb uint32, align, valign int, wrap, bold bool) {
	if text == "" {
		return
	}
	cs := C.CString(text)
	defer C.free(unsafe.Pointer(cs))
	wr, bd := 0, 0
	if wrap {
		wr = 1
	}
	if bold {
		bd = 1
	}
	C.imgv_d2d_draw_text(cs, C.float(x), C.float(y), C.float(w), C.float(h), C.float(fontSize),
		C.uint32_t(argb), C.int(align), C.int(valign), C.int(wr), C.int(bd))
}

//export goOnPaint
func goOnPaint() {
	if activeCallbacks.OnPaint != nil {
		activeCallbacks.OnPaint()
	}
}

//export goOnResize
func goOnResize(w, h C.int) {
	if activeCallbacks.OnResize != nil {
		activeCallbacks.OnResize(int(w), int(h))
	}
}

//export goOnKeyDown
func goOnKeyDown(vk, ctrl, shift, alt C.int) {
	if activeCallbacks.OnKeyDown != nil {
		activeCallbacks.OnKeyDown(int(vk), ctrl != 0, shift != 0, alt != 0)
	}
}

//export goOnWheel
func goOnWheel(delta, x, y, ctrl, shift, alt C.int) {
	if activeCallbacks.OnWheel != nil {
		activeCallbacks.OnWheel(int(delta), int(x), int(y), ctrl != 0, shift != 0, alt != 0)
	}
}

//export goOnMouseButton
func goOnMouseButton(button, down, x, y, ctrl, shift, alt C.int) {
	if activeCallbacks.OnMouseButton != nil {
		activeCallbacks.OnMouseButton(int(button), down != 0, int(x), int(y), ctrl != 0, shift != 0, alt != 0)
	}
}

//export goOnMouseMove
func goOnMouseMove(x, y C.int) {
	if activeCallbacks.OnMouseMove != nil {
		activeCallbacks.OnMouseMove(int(x), int(y))
	}
}

//export goOnDropFile
func goOnDropFile(path *C.char) {
	if activeCallbacks.OnDropFile != nil && path != nil {
		activeCallbacks.OnDropFile(C.GoString(path))
	}
}

//export goOnTimer
func goOnTimer(id C.int) {
	if activeCallbacks.OnTimer != nil {
		activeCallbacks.OnTimer(int(id))
	}
}

//export goOnCommand
func goOnCommand(id C.int) {
	if activeCallbacks.OnCommand != nil {
		activeCallbacks.OnCommand(int(id))
	}
}
