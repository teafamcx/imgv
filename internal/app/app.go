// Generated with AI assistance (Gemini Helium (Medium)).
package app

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"imgv/internal/config"
	"imgv/internal/media"
	"imgv/internal/native"
	"imgv/internal/version"
	"imgv/internal/winutil"
)

const (
	timerAnimID     = 1
	timerThumbFlush = 2
	timerToastID    = 3

	filmstripHeight = 96
	infoPanelWidth  = 290
	thumbMaxSide    = 160
	thumbCacheMax   = 200

	fitManual    = 0
	fitContain   = 1
	fitWidth     = 2
	fitHeight    = 3
	fitCover     = 4
	fitNoUpscale = 5
)

type thumbResult struct {
	key string
	img native.DecodedImage
}

// App coordinates Win32 events, image loading, caching, rendering, and actions.
type App struct {
	cfg *config.Config
	src *media.Source

	winW, winH int
	index      int

	// Current image state
	curBmp        native.Bitmap
	curW, curH    int
	curItem       media.Item
	curMeta       media.ExifInfo
	curError      string
	curFrame      int
	curFrameCount int
	curDelayMs    int
	curRawBytes   []byte // Kept only while animated image is playing

	// View transform
	fitMode   bool
	fitKind   int // 0=manual, 1=contain, 2=width, 3=height, 4=cover, 5=no_upscale
	zoom      float32
	panX      float32
	panY      float32
	rotateDeg float32
	flipH     bool
	flipV     bool

	// Overlays & modes
	gridMode     bool
	gridSelected int
	gridScrollY  float32
	filmScrollX  float32

	// Drag state
	dragging     bool
	dragMoved    bool
	dragStartX   int
	dragStartY   int
	dragPanStartX float32
	dragPanStartY float32

	// Mouse wheel accumulator for high-res wheels
	wheelAccum int

	// Toast notification
	toastText     string
	wrapNextArmed bool
	wrapPrevArmed bool

	// Caches & workers
	thumbCache   *media.LRUCache[string, native.Bitmap]
	thumbPending map[string]bool
	thumbMu      sync.Mutex
	thumbReqCh   chan media.Item
	thumbDoneCh  chan thumbResult

	rawCache *media.LRUCache[string, []byte]

	// Deferred bitmap releases (only released on UI thread)
	releaseMu  sync.Mutex
	toRelease  []native.Bitmap
	needReload atomic.Bool
}

// New constructs a new App instance.
func New() *App {
	a := &App{
		cfg:          config.Load(),
		src:          &media.Source{},
		fitMode:      true,
		fitKind:      fitContain,
		zoom:         1.0,
		thumbPending: make(map[string]bool),
		thumbReqCh:   make(chan media.Item, 64),
		thumbDoneCh:  make(chan thumbResult, 32),
		rawCache:     media.NewLRUCache[string, []byte](3, nil),
	}
	a.thumbCache = media.NewLRUCache[string, native.Bitmap](thumbCacheMax, func(k string, b native.Bitmap) {
		a.enqueueRelease(b)
	})
	return a
}

// Run initializes the native window and runs the Win32 event loop.
func (a *App) Run(initialPath string) int {
	runtime.LockOSThread()
	if rc := native.Init(); rc != 0 {
		winutil.InfoDialog(0, "imgv 起動エラー", fmt.Sprintf("Direct2D / WIC の初期化に失敗しました (code=%d)", rc))
		return 1
	}
	defer native.Shutdown()
	defer a.cleanup()

	native.SetCallbacks(native.Callbacks{
		OnPaint:       a.onPaint,
		OnResize:      a.onResize,
		OnKeyDown:     a.onKeyDown,
		OnWheel:       a.onWheel,
		OnMouseButton: a.onMouseButton,
		OnMouseMove:   a.onMouseMove,
		OnDropFile:    a.onDropFile,
		OnTimer:       a.onTimer,
		OnCommand:     a.onCommand,
	})

	if native.CreateWindow(fmt.Sprintf("imgv v%s - 軽量イメージビューア", version.Version), 1200, 820) != 0 {
		return 1
	}
	a.winW, a.winH = native.GetClientSize()

	// Start thumbnail worker goroutine
	go a.thumbWorker()
	native.SetTimer(timerThumbFlush, 35)

	if initialPath != "" {
		a.openPath(initialPath)
	}
	native.RequestRepaint()
	native.RunLoop()
	return 0
}

func (a *App) cleanup() {
	close(a.thumbReqCh)
	if a.curBmp != 0 {
		native.ReleaseBitmap(a.curBmp)
		a.curBmp = 0
	}
	a.thumbCache.Clear()
	a.flushReleases()
	a.src.Close()
}

func (a *App) enqueueRelease(b native.Bitmap) {
	if b == 0 {
		return
	}
	a.releaseMu.Lock()
	a.toRelease = append(a.toRelease, b)
	a.releaseMu.Unlock()
}

func (a *App) flushReleases() {
	a.releaseMu.Lock()
	list := a.toRelease
	a.toRelease = nil
	a.releaseMu.Unlock()
	for _, b := range list {
		native.ReleaseBitmap(b)
	}
}

func (a *App) thumbWorker() {
	for it := range a.thumbReqCh {
		data, err := a.src.ReadBytes(it)
		if err != nil {
			a.thumbMu.Lock()
			delete(a.thumbPending, it.FullPath)
			a.thumbMu.Unlock()
			continue
		}
		img := native.DecodeMemory(data, thumbMaxSide, 0)
		if img.ErrorCode != 0 {
			img.Free()
			a.thumbMu.Lock()
			delete(a.thumbPending, it.FullPath)
			a.thumbMu.Unlock()
			continue
		}
		a.thumbDoneCh <- thumbResult{key: it.FullPath, img: img}
	}
}

func (a *App) requestThumb(it media.Item) {
	if _, ok := a.thumbCache.Get(it.FullPath); ok {
		return
	}
	a.thumbMu.Lock()
	if a.thumbPending[it.FullPath] {
		a.thumbMu.Unlock()
		return
	}
	a.thumbPending[it.FullPath] = true
	a.thumbMu.Unlock()
	select {
	case a.thumbReqCh <- it:
	default:
		a.thumbMu.Lock()
		delete(a.thumbPending, it.FullPath)
		a.thumbMu.Unlock()
	}
}

func (a *App) flushThumbs() {
	if a.needReload.Swap(false) && a.src.Count() > 0 && !a.src.IsArchive() {
		a.thumbCache.Clear()
		a.rawCache.Clear()
		newIdx, _ := a.src.Refresh(a.curItem.FullPath)
		a.loadIndex(newIdx)
		a.showToast("フォルダを再読み込みしました")
	}
	changed := false
	for {
		select {
		case res := <-a.thumbDoneCh:
			bmp := native.CreateBitmap(&res.img)
			res.img.Free()
			a.thumbMu.Lock()
			delete(a.thumbPending, res.key)
			a.thumbMu.Unlock()
			if bmp != 0 {
				a.thumbCache.Put(res.key, bmp)
				changed = true
			}
		default:
			a.flushReleases()
			if changed && (a.cfg.ShowFilmstrip || a.gridMode) {
				native.RequestRepaint()
			}
			return
		}
	}
}

func (a *App) showToast(msg string) {
	a.toastText = msg
	native.SetTimer(timerToastID, 2200)
	native.RequestRepaint()
}

func (a *App) openPath(path string) {
	idx, err := a.src.OpenPath(path, a.cfg.SortBy, a.cfg.SortDesc)
	if err != nil {
		a.showToast("開けません: " + err.Error())
		return
	}
	a.thumbCache.Clear()
	a.rawCache.Clear()
	a.flushReleases()
	a.gridMode = false
	a.gridScrollY = 0
	a.filmScrollX = 0

	if a.src.Count() == 0 {
		a.clearCurrentImage()
		a.curError = "対応する画像が見つかりませんでした。"
		a.updateTitle()
		native.RequestRepaint()
		return
	}
	a.loadIndex(idx)
}

func (a *App) clearCurrentImage() {
	native.KillTimer(timerAnimID)
	if a.curBmp != 0 {
		native.ReleaseBitmap(a.curBmp)
		a.curBmp = 0
	}
	a.curW, a.curH = 0, 0
	a.curRawBytes = nil
	a.curFrame = 0
	a.curFrameCount = 0
	a.curDelayMs = 0
	a.curError = ""
	a.curMeta = media.ExifInfo{}
}

func (a *App) readItemBytesCached(it media.Item) ([]byte, error) {
	if b, ok := a.rawCache.Get(it.FullPath); ok {
		return b, nil
	}
	data, err := a.src.ReadBytes(it)
	if err != nil {
		return nil, err
	}
	// Only cache reasonably sized files (<= 16 MB) to keep RAM low.
	if len(data) <= 16*1024*1024 {
		a.rawCache.Put(it.FullPath, data)
	}
	return data, nil
}

func (a *App) preloadNeighbors(idx int) {
	for _, off := range []int{1, -1} {
		ni := idx + off
		if it, ok := a.src.Get(ni); ok {
			go func(item media.Item) {
				_, _ = a.readItemBytesCached(item)
			}(it)
		}
	}
}

func (a *App) loadIndex(idx int) {
	a.wrapNextArmed = false
	a.wrapPrevArmed = false
	count := a.src.Count()
	if count == 0 {
		a.clearCurrentImage()
		a.updateTitle()
		native.RequestRepaint()
		return
	}
	if idx < 0 {
		idx = 0
	}
	if idx >= count {
		idx = count - 1
	}

	it, ok := a.src.Get(idx)
	if !ok {
		return
	}
	a.index = idx
	a.gridSelected = idx
	a.curItem = it
	a.resetTransform()
	a.clearCurrentImage()

	data, err := a.readItemBytesCached(it)
	if err != nil {
		a.curError = "読み込みに失敗しました: " + err.Error()
		a.updateTitle()
		native.RequestRepaint()
		return
	}

	a.curMeta = media.ParseExif(data)
	img := native.DecodeMemory(data, 0, 0)
	if img.ErrorCode != 0 {
		img.Free()
		if img.ErrorCode == 2 {
			a.curError = "この形式のコーデックが見つかりません。\nAVIF の場合は Microsoft Store の「AV1 Video Extension」を導入してください。"
		} else {
			a.curError = "画像をデコードできませんでした。"
		}
		a.updateTitle()
		native.RequestRepaint()
		return
	}

	a.curBmp = native.CreateBitmap(&img)
	a.curW = img.Width
	a.curH = img.Height
	a.curFrame = 0
	a.curFrameCount = img.FrameCount
	a.curDelayMs = img.DelayMs
	img.Free()

	if a.curFrameCount > 1 {
		a.curRawBytes = data
		delay := a.curDelayMs
		if delay < 20 {
			delay = 100
		}
		native.SetTimer(timerAnimID, delay)
	}

	a.ensureFilmstripVisible(idx)
	a.updateTitle()
	a.preloadNeighbors(idx)
	native.RequestRepaint()
}

func (a *App) stepAnimation() {
	if a.curFrameCount <= 1 || len(a.curRawBytes) == 0 {
		native.KillTimer(timerAnimID)
		return
	}
	next := (a.curFrame + 1) % a.curFrameCount
	img := native.DecodeMemory(a.curRawBytes, 0, next)
	if img.ErrorCode != 0 {
		img.Free()
		native.KillTimer(timerAnimID)
		return
	}
	bmp := native.CreateBitmap(&img)
	delay := img.DelayMs
	img.Free()
	if bmp != 0 {
		if a.curBmp != 0 {
			native.ReleaseBitmap(a.curBmp)
		}
		a.curBmp = bmp
		a.curFrame = next
		if delay >= 20 && delay != a.curDelayMs {
			a.curDelayMs = delay
			native.SetTimer(timerAnimID, delay)
		}
		native.RequestRepaint()
	}
}

func (a *App) resetTransform() {
	a.fitMode = true
	a.fitKind = fitContain
	a.zoom = 1.0
	a.panX = 0
	a.panY = 0
	a.rotateDeg = 0
	a.flipH = false
	a.flipV = false
}

func (a *App) updateTitle() {
	if a.src.Count() == 0 {
		native.SetTitle(fmt.Sprintf("imgv v%s - 軽量イメージビューア", version.Version))
		return
	}
	prefix := ""
	if a.curItem.IsArchive {
		prefix = "[" + filepath.Base(a.curItem.ArchivePath) + "] "
	}
	native.SetTitle(fmt.Sprintf("%s%s (%d/%d) - imgv v%s", prefix, a.curItem.Name, a.index+1, a.src.Count(), version.Version))
}

func (a *App) canvasRect() (x, y, w, h float32) {
	w = float32(a.winW)
	h = float32(a.winH)
	if a.cfg.ShowInfo && !a.gridMode {
		w -= infoPanelWidth
	}
	if a.cfg.ShowFilmstrip && !a.gridMode && a.src.Count() > 0 {
		h -= filmstripHeight
	}
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	return 0, 0, w, h
}

func (a *App) effectiveZoom() float32 {
	if !a.fitMode || a.curW <= 0 || a.curH <= 0 {
		return a.zoom
	}
	_, _, cw, ch := a.canvasRect()
	iw, ih := float32(a.curW), float32(a.curH)
	if int(a.rotateDeg)%180 != 0 {
		iw, ih = ih, iw
	}
	sx := cw / iw
	sy := ch / ih
	var z float32
	switch a.fitKind {
	case fitWidth:
		z = sx
	case fitHeight:
		z = sy
	case fitCover:
		z = sx
		if sy > z {
			z = sy
		}
	case fitNoUpscale:
		z = sx
		if sy < z {
			z = sy
		}
		if z > 1.0 {
			z = 1.0
		}
	default: // fitContain
		z = sx
		if sy < z {
			z = sy
		}
	}
	if z < 0.01 {
		z = 0.01
	}
	return z
}

func (a *App) zoomAt(factor float32, mx, my int) {
	if a.curBmp == 0 {
		return
	}
	_, _, cw, ch := a.canvasRect()
	oldZ := a.effectiveZoom()
	newZ := oldZ * factor
	if newZ < 0.05 {
		newZ = 0.05
	}
	if newZ > 32.0 {
		newZ = 32.0
	}
	cx := cw * 0.5
	cy := ch * 0.5
	dx := float32(mx) - cx - a.panX
	dy := float32(my) - cy - a.panY
	ratio := newZ / oldZ
	a.panX -= dx * (ratio - 1)
	a.panY -= dy * (ratio - 1)
	a.zoom = newZ
	a.fitMode = false
	a.fitKind = fitManual
	native.RequestRepaint()
}

func (a *App) ensureFilmstripVisible(idx int) {
	if a.winW <= 0 {
		return
	}
	const itemW = float32(84)
	availW := float32(a.winW)
	if a.cfg.ShowInfo && !a.gridMode {
		availW -= infoPanelWidth
	}
	if availW < itemW {
		return
	}
	left := float32(idx) * itemW
	right := left + itemW
	if left < a.filmScrollX {
		a.filmScrollX = left
	} else if right > a.filmScrollX+availW {
		a.filmScrollX = right - availW
	}
	if a.filmScrollX < 0 {
		a.filmScrollX = 0
	}
}

// ---------- Events ----------
func (a *App) onResize(w, h int) {
	a.winW = w
	a.winH = h
	a.ensureFilmstripVisible(a.index)
	native.RequestRepaint()
}

func (a *App) onDropFile(path string) {
	a.openPath(path)
}

func (a *App) onTimer(id int) {
	switch id {
	case timerAnimID:
		a.stepAnimation()
	case timerThumbFlush:
		a.flushThumbs()
	case timerToastID:
		native.KillTimer(timerToastID)
		a.toastText = ""
		a.wrapNextArmed = false
		a.wrapPrevArmed = false
		native.RequestRepaint()
	}
}

func (a *App) onKeyDown(vk int, ctrl, shift, alt bool) {
	// Grid navigation override for arrows / Enter when grid is open.
	if a.gridMode {
		cols := a.gridColumns()
		switch vk {
		case 0x25: // Left
			if a.gridSelected > 0 {
				a.gridSelected--
				a.ensureGridVisible()
				native.RequestRepaint()
			}
			return
		case 0x27: // Right
			if a.gridSelected < a.src.Count()-1 {
				a.gridSelected++
				a.ensureGridVisible()
				native.RequestRepaint()
			}
			return
		case 0x26: // Up
			if a.gridSelected-cols >= 0 {
				a.gridSelected -= cols
				a.ensureGridVisible()
				native.RequestRepaint()
			}
			return
		case 0x28: // Down
			if a.gridSelected+cols < a.src.Count() {
				a.gridSelected += cols
				a.ensureGridVisible()
				native.RequestRepaint()
			}
			return
		case 0x0D: // Enter
			a.gridMode = false
			a.loadIndex(a.gridSelected)
			return
		}
	}

	trig := config.FormatVKTrigger(vk, ctrl, shift, alt)
	if trig == "" {
		return
	}
	if act, ok := a.cfg.ResolveTrigger(trig); ok {
		a.executeAction(act, a.winW/2, a.winH/2)
	}
}

func (a *App) onWheel(delta, x, y int, ctrl, shift, alt bool) {
	if a.gridMode {
		a.gridScrollY -= float32(delta) * 0.6
		a.clampGridScroll()
		native.RequestRepaint()
		return
	}
	// If cursor is over filmstrip, scroll filmstrip horizontally.
	if a.cfg.ShowFilmstrip && a.src.Count() > 0 && y >= a.winH-filmstripHeight {
		a.filmScrollX -= float32(delta) * 0.9
		maxS := float32(a.src.Count()*84) - float32(a.winW)
		if a.cfg.ShowInfo {
			maxS += infoPanelWidth
		}
		if maxS < 0 {
			maxS = 0
		}
		if a.filmScrollX < 0 {
			a.filmScrollX = 0
		}
		if a.filmScrollX > maxS {
			a.filmScrollX = maxS
		}
		native.RequestRepaint()
		return
	}

	a.wheelAccum += delta
	for a.wheelAccum >= 120 {
		a.wheelAccum -= 120
		a.dispatchMouseTrigger("WheelUp", ctrl, shift, alt, x, y)
	}
	for a.wheelAccum <= -120 {
		a.wheelAccum += 120
		a.dispatchMouseTrigger("WheelDown", ctrl, shift, alt, x, y)
	}
}

func (a *App) dispatchMouseTrigger(base string, ctrl, shift, alt bool, x, y int) {
	var parts []string
	if ctrl {
		parts = append(parts, "Ctrl")
	}
	if shift {
		parts = append(parts, "Shift")
	}
	if alt {
		parts = append(parts, "Alt")
	}
	parts = append(parts, base)
	trig := config.NormalizeTrigger(strings.Join(parts, "+"))
	if act, ok := a.cfg.ResolveTrigger(trig); ok {
		a.executeAction(act, x, y)
	}
}

func (a *App) onMouseButton(button int, down bool, x, y int, ctrl, shift, alt bool) {
	switch button {
	case 0: // Left
		if down {
			if a.gridMode {
				if idx := a.hitTestGrid(x, y); idx >= 0 {
					a.gridSelected = idx
					a.gridMode = false
					a.loadIndex(idx)
				}
				return
			}
			if a.cfg.ShowFilmstrip && a.src.Count() > 0 && y >= a.winH-filmstripHeight {
				if idx := a.hitTestFilmstrip(x); idx >= 0 {
					a.loadIndex(idx)
				}
				return
			}
			a.dragging = true
			a.dragMoved = false
			a.dragStartX = x
			a.dragStartY = y
			a.dragPanStartX = a.panX
			a.dragPanStartY = a.panY
		} else {
			a.dragging = false
		}
	case 1: // Right up -> context menu
		if !down {
			fk := a.fitKind
			if !a.fitMode {
				fk = fitManual
			}
			native.ShowContextMenu(x, y,
				a.src.IsArchive(),
				a.cfg.ShowFilmstrip,
				a.cfg.ShowInfo,
				a.cfg.ShowCheckerBG,
				a.cfg.SmoothScaling,
				a.cfg.SortBy,
				a.cfg.SortDesc,
				fk,
			)
		}
	case 2: // Middle
		if down {
			a.dispatchMouseTrigger("MouseMiddle", ctrl, shift, alt, x, y)
		}
	case 3: // Mouse 4 (XBUTTON1)
		if down {
			a.dispatchMouseTrigger("MouseX1", ctrl, shift, alt, x, y)
		}
	case 4: // Mouse 5 (XBUTTON2)
		if down {
			a.dispatchMouseTrigger("MouseX2", ctrl, shift, alt, x, y)
		}
	case 5: // Double click -> toggle fit / 100%
		if down && !a.gridMode {
			if a.fitMode {
				a.executeAction(config.ActionActualSize, x, y)
			} else {
				a.executeAction(config.ActionFit, x, y)
			}
		}
	}
}

func (a *App) onMouseMove(x, y int) {
	if !a.dragging || a.gridMode {
		return
	}
	dx := x - a.dragStartX
	dy := y - a.dragStartY
	if dx*dx+dy*dy > 4 {
		a.dragMoved = true
	}
	a.panX = a.dragPanStartX + float32(dx)
	a.panY = a.dragPanStartY + float32(dy)
	native.RequestRepaint()
}

func (a *App) onCommand(id int) {
	switch id {
	case native.CmdOpenFile:
		a.executeAction(config.ActionOpenFile, 0, 0)
	case native.CmdOpenFolder:
		a.executeAction(config.ActionOpenFolder, 0, 0)
	case native.CmdRename:
		a.executeAction(config.ActionRename, 0, 0)
	case native.CmdTrash:
		a.executeAction(config.ActionTrash, 0, 0)
	case native.CmdCopyTo:
		a.executeAction(config.ActionCopyTo, 0, 0)
	case native.CmdMoveTo:
		a.executeAction(config.ActionMoveTo, 0, 0)
	case native.CmdCopyImage:
		a.executeAction(config.ActionCopyImage, 0, 0)
	case native.CmdCopyPath:
		a.executeAction(config.ActionCopyPath, 0, 0)
	case native.CmdOpenExplorer:
		a.executeAction(config.ActionOpenExplorer, 0, 0)
	case native.CmdOpenEditor:
		a.executeAction(config.ActionOpenEditor, 0, 0)
	case native.CmdToggleFilmstrip:
		a.executeAction(config.ActionToggleFilmstrip, 0, 0)
	case native.CmdToggleGrid:
		a.executeAction(config.ActionToggleGrid, 0, 0)
	case native.CmdToggleInfo:
		a.executeAction(config.ActionToggleInfo, 0, 0)
	case native.CmdToggleChecker:
		a.executeAction(config.ActionToggleBG, 0, 0)
	case native.CmdToggleSmooth:
		a.executeAction(config.ActionToggleSmooth, 0, 0)
	case native.CmdToggleFullscreen:
		a.executeAction(config.ActionToggleFullscreen, 0, 0)
	case native.CmdSortName:
		a.setSort("name", a.cfg.SortDesc)
	case native.CmdSortMTime:
		a.setSort("mtime", a.cfg.SortDesc)
	case native.CmdSortSize:
		a.setSort("size", a.cfg.SortDesc)
	case native.CmdSortDesc:
		a.setSort(a.cfg.SortBy, !a.cfg.SortDesc)
	case native.CmdFitContain:
		a.executeAction(config.ActionFit, 0, 0)
	case native.CmdFitWidth:
		a.executeAction(config.ActionFitWidth, 0, 0)
	case native.CmdFitHeight:
		a.executeAction(config.ActionFitHeight, 0, 0)
	case native.CmdFitCover:
		a.executeAction(config.ActionFitCover, 0, 0)
	case native.CmdFitNoUpscale:
		a.executeAction(config.ActionFitNoUpscale, 0, 0)
	case native.CmdActualSize:
		a.executeAction(config.ActionActualSize, 0, 0)
	case native.CmdZoomIn:
		a.executeAction(config.ActionZoomIn, a.winW/2, a.winH/2)
	case native.CmdZoomOut:
		a.executeAction(config.ActionZoomOut, a.winW/2, a.winH/2)
	case native.CmdSettings:
		a.executeAction(config.ActionOpenSettings, 0, 0)
	}
}

func (a *App) setSort(by string, desc bool) {
	a.cfg.SortBy = by
	a.cfg.SortDesc = desc
	_ = a.cfg.Save()
	if a.src.Count() > 0 {
		newIdx := a.src.Resort(by, desc, a.curItem.FullPath)
		a.index = newIdx
		a.gridSelected = newIdx
		a.ensureFilmstripVisible(newIdx)
		a.updateTitle()
		native.RequestRepaint()
	}
}

func (a *App) executeAction(act config.Action, mx, my int) {
	hwnd := native.GetHWND()
	switch act {
	case config.ActionPrevImage:
		a.wrapNextArmed = false
		if a.src.Count() > 0 {
			if a.index > 0 {
				a.wrapPrevArmed = false
				a.loadIndex(a.index - 1)
			} else if a.src.Count() > 1 {
				if a.wrapPrevArmed {
					a.wrapPrevArmed = false
					a.loadIndex(a.src.Count() - 1)
					a.showToast("最後の画像に移動しました")
				} else {
					a.wrapPrevArmed = true
					a.showToast("最初の画像です。もう一度入力すると最後の画像に移動します")
				}
			}
		}
	case config.ActionNextImage:
		a.wrapPrevArmed = false
		if a.src.Count() > 0 {
			if a.index < a.src.Count()-1 {
				a.wrapNextArmed = false
				a.loadIndex(a.index + 1)
			} else if a.src.Count() > 1 {
				if a.wrapNextArmed {
					a.wrapNextArmed = false
					a.loadIndex(0)
					a.showToast("最初の画像に戻りました")
				} else {
					a.wrapNextArmed = true
					a.showToast("最後の画像です。もう一度入力すると最初の画像に戻ります")
				}
			}
		}
	case config.ActionFirstImage:
		if a.src.Count() > 0 {
			a.loadIndex(0)
		}
	case config.ActionLastImage:
		if a.src.Count() > 0 {
			a.loadIndex(a.src.Count() - 1)
		}
	case config.ActionZoomIn:
		a.zoomAt(float32(a.cfg.ZoomStep), mx, my)
	case config.ActionZoomOut:
		a.zoomAt(1.0/float32(a.cfg.ZoomStep), mx, my)
	case config.ActionFit:
		a.fitMode = true
		a.fitKind = fitContain
		a.panX, a.panY = 0, 0
		native.RequestRepaint()
	case config.ActionFitWidth:
		a.fitMode = true
		a.fitKind = fitWidth
		a.panX, a.panY = 0, 0
		a.showToast("ズーム: 描画領域の幅にフィット")
	case config.ActionFitHeight:
		a.fitMode = true
		a.fitKind = fitHeight
		a.panX, a.panY = 0, 0
		a.showToast("ズーム: 描画領域の高さにフィット")
	case config.ActionFitCover:
		a.fitMode = true
		a.fitKind = fitCover
		a.panX, a.panY = 0, 0
		a.showToast("ズーム: 描画領域を埋める (カバー)")
	case config.ActionFitNoUpscale:
		a.fitMode = true
		a.fitKind = fitNoUpscale
		a.panX, a.panY = 0, 0
		a.showToast("ズーム: 縮小のみフィット (等倍上限)")
	case config.ActionActualSize:
		a.fitMode = false
		a.fitKind = fitManual
		a.zoom = 1.0
		a.panX, a.panY = 0, 0
		native.RequestRepaint()
	case config.ActionRotateCW:
		a.rotateDeg = float32((int(a.rotateDeg) + 90) % 360)
		native.RequestRepaint()
	case config.ActionRotateCCW:
		a.rotateDeg = float32((int(a.rotateDeg) + 270) % 360)
		native.RequestRepaint()
	case config.ActionFlipH:
		a.flipH = !a.flipH
		native.RequestRepaint()
	case config.ActionFlipV:
		a.flipV = !a.flipV
		native.RequestRepaint()
	case config.ActionToggleBG:
		a.cfg.ShowCheckerBG = !a.cfg.ShowCheckerBG
		_ = a.cfg.Save()
		native.RequestRepaint()
	case config.ActionToggleSmooth:
		a.cfg.SmoothScaling = !a.cfg.SmoothScaling
		_ = a.cfg.Save()
		if a.cfg.SmoothScaling {
			a.showToast("補間: 滑らか (Linear)")
		} else {
			a.showToast("補間: ニアレストネイバー")
		}
	case config.ActionToggleFullscreen:
		native.SetFullscreen(!native.IsFullscreen())
	case config.ActionToggleFilmstrip:
		a.cfg.ShowFilmstrip = !a.cfg.ShowFilmstrip
		_ = a.cfg.Save()
		a.ensureFilmstripVisible(a.index)
		native.RequestRepaint()
	case config.ActionToggleGrid:
		a.gridMode = !a.gridMode
		if a.gridMode {
			a.gridSelected = a.index
			a.ensureGridVisible()
		}
		native.RequestRepaint()
	case config.ActionToggleInfo:
		a.cfg.ShowInfo = !a.cfg.ShowInfo
		_ = a.cfg.Save()
		native.RequestRepaint()
	case config.ActionCloseOverlay:
		if a.gridMode {
			a.gridMode = false
			native.RequestRepaint()
		} else if native.IsFullscreen() {
			native.SetFullscreen(false)
		} else if a.cfg.ShowInfo {
			a.cfg.ShowInfo = false
			native.RequestRepaint()
		}
	case config.ActionOpenFile:
		if p, ok := winutil.OpenFileDialog(hwnd); ok {
			a.openPath(p)
		}
	case config.ActionOpenFolder:
		if p, ok := winutil.OpenFolderDialog(hwnd, "開くフォルダを選択"); ok {
			a.openPath(p)
		}
	case config.ActionOpenSettings:
		if updated, ok := winutil.OpenKeymapDialog(hwnd, a.cfg); ok {
			a.cfg.ReplaceBindings(updated)
			if err := a.cfg.Save(); err != nil {
				a.showToast("設定保存失敗: " + err.Error())
			} else {
				a.showToast("キー・マウス割り当てを保存しました")
			}
		}
	case config.ActionRename:
		a.doRename()
	case config.ActionTrash:
		a.doTrash()
	case config.ActionCopyTo:
		a.doCopyOrMove(false)
	case config.ActionMoveTo:
		a.doCopyOrMove(true)
	case config.ActionCopyImage:
		a.doCopyImage()
	case config.ActionCopyPath:
		if a.src.Count() > 0 {
			p := a.curItem.FullPath
			if a.curItem.IsArchive {
				p = a.curItem.ArchivePath
			}
			if winutil.CopyTextClipboard(hwnd, p) {
				a.showToast("パスをコピーしました")
			}
		}
	case config.ActionOpenExplorer:
		if a.src.Count() > 0 && !a.curItem.IsArchive {
			winutil.RevealInExplorer(a.curItem.FullPath)
		}
	case config.ActionOpenEditor:
		a.openEditor()
	}
}

func (a *App) openEditor() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	editorPath := filepath.Join(filepath.Dir(exe), "imgv-edit.exe")
	if _, err := os.Stat(editorPath); err != nil {
		winutil.InfoDialog(native.GetHWND(), "imgv-edit が見つかりません",
			"同じフォルダに imgv-edit.exe を配置してください。\n("+editorPath+")")
		return
	}

	var args []string
	if a.src.Count() > 0 {
		targetPath := a.curItem.FullPath
		if a.curItem.IsArchive {
			data, err := a.readItemBytesCached(a.curItem)
			if err != nil {
				a.showToast("書庫内画像の抽出に失敗しました")
				return
			}
			ext := filepath.Ext(a.curItem.Name)
			tf, err := os.CreateTemp("", "imgv-edit-*"+ext)
			if err != nil {
				return
			}
			_, _ = tf.Write(data)
			_ = tf.Close()
			targetPath = tf.Name()
		}
		if a.rotateDeg != 0 {
			args = append(args, "--rotate", strconv.Itoa(int(a.rotateDeg)))
		}
		if a.flipH {
			args = append(args, "--flip-h")
		}
		if a.flipV {
			args = append(args, "--flip-v")
		}
		args = append(args, targetPath)
	}

	cmd := exec.Command(editorPath, args...)
	if err := cmd.Start(); err != nil {
		a.showToast("imgv-edit 起動失敗: " + err.Error())
		return
	}
	go func() {
		_ = cmd.Wait()
		if !a.src.IsArchive() {
			a.needReload.Store(true)
		}
	}()
	a.showToast("imgv-edit を起動しました")
}

func (a *App) doRename() {
	if a.src.Count() == 0 || a.curItem.IsArchive {
		return
	}
	newName, ok := winutil.InputTextDialog(native.GetHWND(), "リネーム", "新しいファイル名:", a.curItem.Name)
	if !ok {
		return
	}
	newName = strings.TrimSpace(newName)
	if newName == "" || newName == a.curItem.Name {
		return
	}
	dst := filepath.Join(filepath.Dir(a.curItem.FullPath), newName)
	if err := os.Rename(a.curItem.FullPath, dst); err != nil {
		winutil.InfoDialog(native.GetHWND(), "リネーム失敗", err.Error())
		return
	}
	a.thumbCache.Remove(a.curItem.FullPath)
	a.rawCache.Remove(a.curItem.FullPath)
	newIdx, _ := a.src.Refresh(dst)
	a.loadIndex(newIdx)
	a.showToast("リネームしました: " + newName)
}

func (a *App) doTrash() {
	if a.src.Count() == 0 || a.curItem.IsArchive {
		return
	}
	if a.cfg.ConfirmDelete {
		if !winutil.ConfirmDialog(native.GetHWND(), "ゴミ箱へ移動", fmt.Sprintf("「%s」をゴミ箱へ移動しますか？", a.curItem.Name)) {
			return
		}
	}
	target := a.curItem.FullPath
	name := a.curItem.Name
	oldIdx := a.index
	if !winutil.MoveToTrash(native.GetHWND(), target) {
		winutil.InfoDialog(native.GetHWND(), "削除失敗", "ファイルをゴミ箱へ移動できませんでした。")
		return
	}
	a.thumbCache.Remove(target)
	a.rawCache.Remove(target)
	_, _ = a.src.Refresh("")
	if a.src.Count() == 0 {
		a.clearCurrentImage()
		a.curError = "フォルダ内に画像がありません。"
		a.updateTitle()
		native.RequestRepaint()
	} else {
		if oldIdx >= a.src.Count() {
			oldIdx = a.src.Count() - 1
		}
		a.loadIndex(oldIdx)
	}
	a.showToast("ゴミ箱へ移動: " + name)
}

func (a *App) doCopyOrMove(move bool) {
	if a.src.Count() == 0 || a.curItem.IsArchive {
		return
	}
	title := "コピー先フォルダを選択"
	if move {
		title = "移動先フォルダを選択"
	}
	dir, ok := winutil.OpenFolderDialog(native.GetHWND(), title)
	if !ok {
		return
	}
	dst := filepath.Join(dir, a.curItem.Name)
	if strings.EqualFold(dst, a.curItem.FullPath) {
		return
	}
	if move {
		if err := os.Rename(a.curItem.FullPath, dst); err != nil {
			if cerr := copyFile(a.curItem.FullPath, dst); cerr != nil {
				winutil.InfoDialog(native.GetHWND(), "移動失敗", cerr.Error())
				return
			}
			_ = os.Remove(a.curItem.FullPath)
		}
		oldIdx := a.index
		a.thumbCache.Remove(a.curItem.FullPath)
		a.rawCache.Remove(a.curItem.FullPath)
		_, _ = a.src.Refresh("")
		if a.src.Count() == 0 {
			a.clearCurrentImage()
			a.updateTitle()
			native.RequestRepaint()
		} else {
			if oldIdx >= a.src.Count() {
				oldIdx = a.src.Count() - 1
			}
			a.loadIndex(oldIdx)
		}
		a.showToast("移動しました: " + dir)
	} else {
		if err := copyFile(a.curItem.FullPath, dst); err != nil {
			winutil.InfoDialog(native.GetHWND(), "コピー失敗", err.Error())
			return
		}
		a.showToast("コピーしました: " + dir)
	}
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}

func (a *App) doCopyImage() {
	if a.src.Count() == 0 {
		return
	}
	data, err := a.readItemBytesCached(a.curItem)
	if err != nil {
		return
	}
	img := native.DecodeMemory(data, 0, a.curFrame)
	if img.ErrorCode != 0 {
		img.Free()
		return
	}
	defer img.Free()
	if winutil.CopyImageClipboard(native.GetHWND(), img.Pixels, img.Width, img.Height, img.Stride) {
		a.showToast("画像をクリップボードへコピーしました")
	}
}

// ---------- Grid helpers ----------
func (a *App) gridColumns() int {
	cols := (a.winW - 32) / 172
	if cols < 1 {
		cols = 1
	}
	return cols
}

func (a *App) clampGridScroll() {
	cols := a.gridColumns()
	rows := (a.src.Count() + cols - 1) / cols
	totalH := float32(rows*164 + 32)
	maxS := totalH - float32(a.winH)
	if maxS < 0 {
		maxS = 0
	}
	if a.gridScrollY < 0 {
		a.gridScrollY = 0
	}
	if a.gridScrollY > maxS {
		a.gridScrollY = maxS
	}
}

func (a *App) ensureGridVisible() {
	cols := a.gridColumns()
	row := a.gridSelected / cols
	top := float32(16 + row*164)
	bot := top + 156
	if top < a.gridScrollY {
		a.gridScrollY = top - 16
	} else if bot > a.gridScrollY+float32(a.winH) {
		a.gridScrollY = bot - float32(a.winH) + 16
	}
	a.clampGridScroll()
}

func (a *App) hitTestGrid(mx, my int) int {
	cols := a.gridColumns()
	cellW := float32(a.winW-32) / float32(cols)
	fx := float32(mx) - 16
	fy := float32(my) + a.gridScrollY - 16
	if fx < 0 || fy < 0 {
		return -1
	}
	c := int(fx / cellW)
	r := int(fy / 164)
	if c < 0 || c >= cols {
		return -1
	}
	idx := r*cols + c
	if idx < 0 || idx >= a.src.Count() {
		return -1
	}
	return idx
}

func (a *App) hitTestFilmstrip(mx int) int {
	fx := float32(mx) + a.filmScrollX
	if fx < 0 {
		return -1
	}
	idx := int(fx / 84)
	if idx < 0 || idx >= a.src.Count() {
		return -1
	}
	return idx
}

// ---------- Rendering ----------
func (a *App) onPaint() {
	if !native.BeginDraw() {
		return
	}
	defer native.EndDraw()

	native.Clear(0xFF121212)

	if a.gridMode {
		a.renderGrid()
	} else {
		a.renderCanvas()
		if a.cfg.ShowFilmstrip && a.src.Count() > 0 {
			a.renderFilmstrip()
		}
		if a.cfg.ShowInfo {
			a.renderInfoPanel()
		}
		if a.cfg.ShowStatusBar && a.src.Count() > 0 {
			a.renderStatusBar()
		}
	}

	if a.toastText != "" {
		tw := float32(len([]rune(a.toastText))*13 + 36)
		if tw > float32(a.winW-40) {
			tw = float32(a.winW - 40)
		}
		tx := (float32(a.winW) - tw) * 0.5
		ty := float32(20)
		native.FillRoundedRect(tx, ty, tw, 36, 6, 0xE625252A)
		native.DrawRect(tx, ty, tw, 36, 0xFF4A4A55, 1)
		native.DrawText(a.toastText, tx+12, ty, tw-24, 36, 13, 0xFFF2F2F5, 1, 1, false, false)
	}
}

func (a *App) renderCanvas() {
	cx, cy, cw, ch := a.canvasRect()
	native.PushClip(cx, cy, cw, ch)
	defer native.PopClip()

	if a.src.Count() == 0 {
		msg := "画像ファイル、フォルダ、または ZIP / CBZ をドラッグ＆ドロップ\n\nCtrl+O: ファイルを開く   Ctrl+Shift+O: フォルダを開く\nCtrl+,: キー・マウス割り当て設定"
		if a.curError != "" {
			msg = a.curError
		}
		native.DrawText(msg, cx+24, cy, cw-48, ch, 15, 0xFF9A9AA5, 1, 1, true, false)
		return
	}

	if a.curBmp == 0 {
		msg := a.curError
		if msg == "" {
			msg = "読み込み中..."
		}
		native.DrawText(msg, cx+24, cy, cw-48, ch, 15, 0xFFE07A7A, 1, 1, true, false)
		return
	}

	z := a.effectiveZoom()
	drawW := float32(a.curW) * z
	drawH := float32(a.curH) * z
	centerX := cx + cw*0.5 + a.panX
	centerY := cy + ch*0.5 + a.panY

	if a.cfg.ShowCheckerBG {
		bw, bh := drawW, drawH
		if int(a.rotateDeg)%180 != 0 {
			bw, bh = bh, bw
		}
		native.DrawCheckerboard(centerX-bw*0.5, centerY-bh*0.5, bw, bh, 12, 0xFF2B2B2E, 0xFF3A3A3F)
	}

	native.DrawBitmapTransformed(a.curBmp, centerX, centerY, drawW, drawH, a.rotateDeg, a.flipH, a.flipV, a.cfg.SmoothScaling, 1.0)
}

func (a *App) renderStatusBar() {
	_, _, cw, ch := a.canvasRect()
	z := int(a.effectiveZoom()*100 + 0.5)
	text := fmt.Sprintf(" %s   |   %d / %d   |   %d × %d   |   %s   |   %d%% ",
		a.curItem.Name, a.index+1, a.src.Count(), a.curW, a.curH, formatBytes(a.curItem.Size), z)
	if a.curFrameCount > 1 {
		text += fmt.Sprintf("  |  ANIM %d/%d ", a.curFrame+1, a.curFrameCount)
	}
	w := float32(len([]rune(text))*7 + 20)
	if w > cw-24 {
		w = cw - 24
	}
	by := ch - 36
	native.FillRoundedRect(12, by, w, 26, 4, 0xC818181C)
	native.DrawText(text, 16, by, w-8, 26, 12, 0xFFE6E6EC, 0, 1, false, false)
}

func (a *App) renderFilmstrip() {
	w := float32(a.winW)
	if a.cfg.ShowInfo {
		w -= infoPanelWidth
	}
	y := float32(a.winH - filmstripHeight)
	native.FillRect(0, y, w, filmstripHeight, 0xFF18181B)
	native.FillRect(0, y, w, 1, 0xFF2E2E35)

	native.PushClip(0, y, w, filmstripHeight)
	defer native.PopClip()

	const itemW = float32(84)
	startIdx := int(a.filmScrollX / itemW)
	if startIdx < 0 {
		startIdx = 0
	}
	endIdx := startIdx + int(w/itemW) + 2
	if endIdx > a.src.Count() {
		endIdx = a.src.Count()
	}

	for i := startIdx; i < endIdx; i++ {
		it, ok := a.src.Get(i)
		if !ok {
			continue
		}
		ix := float32(i)*itemW - a.filmScrollX + 6
		iy := y + 10
		tw, th := float32(72), float32(72)

		if i == a.index {
			native.FillRoundedRect(ix-3, iy-3, tw+6, th+6, 4, 0xFF3A7AFE)
		}
		native.FillRect(ix, iy, tw, th, 0xFF242429)
		if bmp, ok := a.thumbCache.Get(it.FullPath); ok {
			native.DrawBitmapFit(bmp, ix, iy, tw, th, true, true, 1.0)
		} else {
			a.requestThumb(it)
		}
	}
}

func (a *App) renderInfoPanel() {
	px := float32(a.winW - infoPanelWidth)
	ph := float32(a.winH)
	native.FillRect(px, 0, infoPanelWidth, ph, 0xF018181C)
	native.FillRect(px, 0, 1, ph, 0xFF2E2E35)

	y := float32(16)
	line := func(label, val string) {
		if val == "" {
			return
		}
		native.DrawText(label, px+16, y, 92, 20, 12, 0xFF8E8E9A, 0, 0, false, false)
		native.DrawText(val, px+108, y, infoPanelWidth-124, 34, 12, 0xFFECECF2, 0, 0, true, false)
		y += 26
		if len([]rune(val)) > 20 {
			y += 14
		}
	}

	native.DrawText("メタデータ / EXIF", px+16, y, infoPanelWidth-32, 24, 14, 0xFFFFFFFF, 0, 0, false, true)
	y += 32

	if a.src.Count() == 0 {
		native.DrawText("画像が選択されていません", px+16, y, infoPanelWidth-32, 24, 12, 0xFF8E8E9A, 0, 0, false, false)
		return
	}

	line("ファイル名", a.curItem.Name)
	line("位置", fmt.Sprintf("%d / %d", a.index+1, a.src.Count()))
	line("形式", media.FormatName(a.curItem.Name))
	if a.curW > 0 {
		line("解像度", fmt.Sprintf("%d × %d px", a.curW, a.curH))
	}
	line("サイズ", formatBytes(a.curItem.Size))
	if !a.curItem.ModTime.IsZero() {
		line("更新日時", a.curItem.ModTime.Format("2006-01-02 15:04:05"))
	}
	if a.curItem.IsArchive {
		line("書庫", filepath.Base(a.curItem.ArchivePath))
		line("エントリ", a.curItem.EntryName)
	}

	y += 10
	native.FillRect(px+16, y, infoPanelWidth-32, 1, 0xFF2E2E35)
	y += 14

	hasExif := a.curMeta.Make != "" || a.curMeta.Model != "" || a.curMeta.DateTime != "" ||
		a.curMeta.FNumber != "" || a.curMeta.ExposureTime != "" || a.curMeta.ISO != "" ||
		a.curMeta.FocalLength != "" || a.curMeta.LensModel != ""
	if hasExif {
		native.DrawText("EXIF 情報", px+16, y, infoPanelWidth-32, 22, 13, 0xFFFFFFFF, 0, 0, false, true)
		y += 26
		line("撮影日時", a.curMeta.DateTime)
		line("メーカー", a.curMeta.Make)
		line("カメラ", a.curMeta.Model)
		line("レンズ", a.curMeta.LensModel)
		line("F値", a.curMeta.FNumber)
		line("シャッター", a.curMeta.ExposureTime)
		line("ISO", a.curMeta.ISO)
		line("焦点距離", a.curMeta.FocalLength)
		if a.curMeta.Orientation > 0 {
			line("Orientation", fmt.Sprintf("%d", a.curMeta.Orientation))
		}
	} else {
		native.DrawText("EXIF 情報なし", px+16, y, infoPanelWidth-32, 20, 12, 0xFF7A7A86, 0, 0, false, false)
	}
}

func (a *App) renderGrid() {
	cols := a.gridColumns()
	cellW := float32(a.winW-32) / float32(cols)
	const cellH = float32(164)

	firstRow := int(a.gridScrollY / cellH)
	if firstRow < 0 {
		firstRow = 0
	}
	lastRow := firstRow + int(float32(a.winH)/cellH) + 2

	for r := firstRow; r <= lastRow; r++ {
		for c := 0; c < cols; c++ {
			idx := r*cols + c
			if idx >= a.src.Count() {
				break
			}
			it, ok := a.src.Get(idx)
			if !ok {
				continue
			}
			x := 16 + float32(c)*cellW + 6
			y := 16 + float32(r)*cellH - a.gridScrollY + 4
			cw := cellW - 12
			ch := cellH - 12

			bg := uint32(0xFF1E1E24)
			if idx == a.gridSelected {
				bg = 0xFF2B4C8C
			}
			native.FillRoundedRect(x, y, cw, ch, 6, bg)
			if idx == a.gridSelected {
				native.DrawRect(x, y, cw, ch, 0xFF5A96FF, 2)
			}

			tx, ty, tw, th := x+6, y+6, cw-12, ch-34
			native.FillRect(tx, ty, tw, th, 0xFF141418)
			if bmp, ok := a.thumbCache.Get(it.FullPath); ok {
				native.DrawBitmapFit(bmp, tx, ty, tw, th, false, true, 1.0)
			} else {
				a.requestThumb(it)
			}
			native.DrawText(it.Name, x+6, y+ch-24, cw-12, 20, 11, 0xFFE2E2EA, 1, 1, false, false)
		}
	}
}

func formatBytes(n int64) string {
	switch {
	case n >= 1024*1024*1024:
		return fmt.Sprintf("%.2f GB", float64(n)/(1024*1024*1024))
	case n >= 1024*1024:
		return fmt.Sprintf("%.2f MB", float64(n)/(1024*1024))
	case n >= 1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	default:
		return fmt.Sprintf("%d B", n)
	}
}

// Keep unused imports guard satisfied.
var _ = time.Second
