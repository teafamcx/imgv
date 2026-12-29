// Generated with AI assistance (Gemini Helium (Medium)).
package editor

/*
#include "native_edit_ui.h"
#include <stdlib.h>
*/
import "C"
import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"imgv/internal/media"
	"imgv/internal/version"
	"imgv/internal/winutil"
)

// LaunchConfig holds CLI arguments passed from imgv.exe or command line.
type LaunchConfig struct {
	InitialPath string
	RotateDeg   int
	FlipH       bool
	FlipV       bool
	BatchMode   bool
}

type editApp struct {
	srcPath   string
	srcBytes  []byte
	origW     int
	origH     int
	rotateDeg int
	flipH     bool
	flipV     bool

	cropActive bool
	cropX      int
	cropY      int
	cropW      int
	cropH      int

	batchFiles []string
	batchSeen  map[string]bool
	batchBusy  bool
	mode       int
}

var activeEditApp *editApp

// Run starts the imgv-edit GUI window.
func Run(lc LaunchConfig) int {
	runtime.LockOSThread()
	a := &editApp{
		rotateDeg: ((lc.RotateDeg % 360) + 360) % 360,
		flipH:     lc.FlipH,
		flipV:     lc.FlipV,
		batchSeen: make(map[string]bool),
	}
	if lc.BatchMode {
		a.mode = 1
	}
	activeEditApp = a

	initSt := C.ImgvEditUIState{
		mode:        C.int(a.mode),
		resize_mode: 0,
		width:       0,
		height:      0,
		percent:     50,
		long_edge:   1280,
		keep_aspect: 1,
		interp:      0,
		format:      0,
		quality:     90,
		keep_exif:   1,
		save_mode:   1, // suffix by default for safety
	}
	writeFixedC(&initSt.suffix[0], 128, "_edited")

	title := C.CString(fmt.Sprintf("imgv-edit v%s - トリミング・リサイズ・形式変換", version.Version))
	defer C.free(unsafe.Pointer(title))
	if C.imgv_edit_ui_init(title, 1220, 780, &initSt) != 0 {
		return 1
	}
	defer C.imgv_edit_ui_shutdown()

	if lc.InitialPath != "" {
		a.handleDropOrOpen(lc.InitialPath)
	}
	a.updateOutInfo()
	a.updateBatchInfo()

	C.imgv_edit_ui_run()
	return 0
}

func writeFixedC(dst *C.char, capLen int, s string) {
	b := unsafe.Slice((*byte)(unsafe.Pointer(dst)), capLen)
	n := len(s)
	if n >= capLen {
		n = capLen - 1
	}
	copy(b[:n], s[:n])
	b[n] = 0
}

func setStatus(msg string) {
	cs := C.CString(msg)
	defer C.free(unsafe.Pointer(cs))
	C.imgv_edit_ui_set_status(cs)
}

func setOutInfo(msg string) {
	cs := C.CString(msg)
	defer C.free(unsafe.Pointer(cs))
	C.imgv_edit_ui_set_out_info(cs)
}

func setBatchInfo(msg string) {
	cs := C.CString(msg)
	defer C.free(unsafe.Pointer(cs))
	C.imgv_edit_ui_set_batch_info(cs)
}

func (a *editApp) hwnd() uintptr {
	return uintptr(C.imgv_edit_ui_hwnd())
}

func (a *editApp) getOptions() Options {
	var st C.ImgvEditUIState
	C.imgv_edit_ui_get_state(&st)
	opt := Options{
		RotateDeg:  a.rotateDeg,
		FlipH:      a.flipH,
		FlipV:      a.flipV,
		ResizeMode: ResizeMode(st.resize_mode),
		Width:      int(st.width),
		Height:     int(st.height),
		Percent:    float64(st.percent),
		LongEdge:   int(st.long_edge),
		KeepAspect: st.keep_aspect != 0,
		Interp:     InterpMode(st.interp),
		Format:     intToFormat(int(st.format)),
		Quality:    int(st.quality),
		KeepExif:   st.keep_exif != 0,
		SaveMode:   SaveMode(st.save_mode),
		Suffix:     C.GoString(&st.suffix[0]),
		OutFolder:  C.GoString(&st.out_folder[0]),
	}
	if a.cropActive && a.cropW > 0 && a.cropH > 0 {
		opt.CropX = a.cropX
		opt.CropY = a.cropY
		opt.CropW = a.cropW
		opt.CropH = a.cropH
	}
	return opt
}

func (a *editApp) handleDropOrOpen(path string) {
	st, err := os.Stat(path)
	if err != nil {
		setStatus("ファイルが見つかりません: " + err.Error())
		return
	}
	if a.mode == 1 || st.IsDir() {
		a.addBatchPath(path)
		return
	}
	a.loadSingle(path)
}

func (a *editApp) loadSingle(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		setStatus("読み込みエラー: " + err.Error())
		return
	}
	a.srcPath = path
	a.srcBytes = data
	a.cropActive = false
	a.cropW, a.cropH = 0, 0
	C.imgv_edit_ui_set_crop(0, 0, 0, 0, 0)

	// Default output format to match input if supported
	ext := strings.ToLower(filepath.Ext(path))
	var ui C.ImgvEditUIState
	C.imgv_edit_ui_get_state(&ui)
	switch ext {
	case ".png":
		ui.format = 1
	case ".bmp", ".dib":
		ui.format = 2
	case ".tif", ".tiff":
		ui.format = 3
	case ".webp":
		ui.format = 4
	default:
		ui.format = 0
	}
	C.imgv_edit_ui_set_state(&ui)

	a.refreshPreview()
	setStatus("開きました: " + filepath.Base(path))
}

func (a *editApp) refreshPreview() {
	if len(a.srcBytes) == 0 {
		return
	}
	p := C.imgv_edit_decode_preview(unsafe.Pointer(&a.srcBytes[0]), C.int(len(a.srcBytes)),
		C.int(a.rotateDeg), C.int(boolToInt(a.flipH)), C.int(boolToInt(a.flipV)), 1600)
	if p.error_code != 0 {
		if p.pixels != nil {
			C.imgv_edit_free(p.pixels)
		}
		setStatus(fmt.Sprintf("プレビュー生成失敗 (code=%d)", int(p.error_code)))
		return
	}
	a.origW = int(p.orig_w)
	a.origH = int(p.orig_h)
	C.imgv_edit_ui_set_preview(&p)
	C.imgv_edit_free(p.pixels)
	a.updateOutInfo()
}

func (a *editApp) updateOutInfo() {
	if a.origW <= 0 || a.origH <= 0 {
		setOutInfo("出力サイズ: -")
		return
	}
	opt := a.getOptions()
	sw, sh := a.origW, a.origH
	if a.cropActive && a.cropW > 0 && a.cropH > 0 {
		sw, sh = a.cropW, a.cropH
	}
	tw, th := ComputeResizeDimensions(sw, sh, opt)
	if a.cropActive && a.cropW > 0 && a.cropH > 0 {
		setOutInfo(fmt.Sprintf("出力: %d × %d px (切抜 %d×%d)", tw, th, sw, sh))
	} else {
		setOutInfo(fmt.Sprintf("出力: %d × %d px (元 %d×%d)", tw, th, a.origW, a.origH))
	}
}

func (a *editApp) applyAspectPreset(preset int) {
	if a.origW <= 0 || a.origH <= 0 {
		return
	}
	var ratio float64
	switch preset {
	case 1:
		ratio = 1.0
	case 2:
		ratio = 4.0 / 3.0
	case 3:
		ratio = 3.0 / 2.0
	case 4:
		ratio = 16.0 / 9.0
	case 5:
		ratio = 9.0 / 16.0
	default:
		return
	}
	x, y, w, h := a.cropX, a.cropY, a.cropW, a.cropH
	if !a.cropActive || w <= 0 || h <= 0 {
		x, y, w, h = 0, 0, a.origW, a.origH
	}
	nx, ny, nw, nh := ApplyAspectRatio(x, y, w, h, a.origW, a.origH, ratio)
	a.cropActive = true
	a.cropX, a.cropY, a.cropW, a.cropH = nx, ny, nw, nh
	C.imgv_edit_ui_set_crop(1, C.int(nx), C.int(ny), C.int(nw), C.int(nh))
	a.updateOutInfo()
}

func (a *editApp) doSave(saveAs bool) {
	if a.srcPath == "" || len(a.srcBytes) == 0 {
		setStatus("画像が開かれていません")
		return
	}
	opt := a.getOptions()
	dst := ComputeOutputPath(a.srcPath, opt)
	if saveAs {
		dir := filepath.Dir(dst)
		name := filepath.Base(dst)
		newName, ok := winutil.InputTextDialog(a.hwnd(), "別名保存", "出力ファイル名（同じフォルダ）:", name)
		if !ok || strings.TrimSpace(newName) == "" {
			return
		}
		dst = filepath.Join(dir, strings.TrimSpace(newName))
	} else if opt.SaveMode == SaveOverwrite && strings.EqualFold(dst, a.srcPath) {
		if !winutil.ConfirmDialog(a.hwnd(), "上書き確認", fmt.Sprintf("「%s」を上書き保存しますか？", filepath.Base(dst))) {
			return
		}
	}

	setStatus("保存中...")
	if err := ProcessFile(a.srcPath, dst, opt); err != nil {
		winutil.InfoDialog(a.hwnd(), "保存エラー", err.Error())
		setStatus("保存エラー: " + err.Error())
		return
	}
	setStatus("保存完了: " + filepath.Base(dst))
}

func (a *editApp) addBatchPath(path string) {
	st, err := os.Stat(path)
	if err != nil {
		return
	}
	if st.IsDir() {
		entries, err := os.ReadDir(path)
		if err != nil {
			return
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			full := filepath.Join(path, e.Name())
			if media.IsImageFile(full) {
				a.addBatchSingle(full)
			}
		}
	} else if media.IsImageFile(path) {
		a.addBatchSingle(path)
	}
	a.updateBatchInfo()
}

func (a *editApp) addBatchSingle(full string) {
	key := strings.ToLower(full)
	if a.batchSeen[key] {
		return
	}
	a.batchSeen[key] = true
	a.batchFiles = append(a.batchFiles, full)
}

func (a *editApp) updateBatchInfo() {
	setBatchInfo(fmt.Sprintf("対象: %d ファイル", len(a.batchFiles)))
}

func (a *editApp) runBatch() {
	if a.batchBusy {
		return
	}
	if len(a.batchFiles) == 0 {
		winutil.InfoDialog(a.hwnd(), "一括変換", "変換対象のファイルまたはフォルダを追加してください。")
		return
	}
	opt := a.getOptions()
	if opt.SaveMode == SaveOverwrite {
		if !winutil.ConfirmDialog(a.hwnd(), "一括上書き確認", fmt.Sprintf("%d 個のファイルを上書き変換しますか？", len(a.batchFiles))) {
			return
		}
	}
	a.batchBusy = true
	setStatus("一括変換中...")
	prog := RunBatch(a.batchFiles, opt, nil, nil)
	a.batchBusy = false

	msg := fmt.Sprintf("完了: 成功 %d / 失敗 %d (全 %d 件)", prog.Succeeded, prog.Failed, prog.Total)
	if prog.Failed > 0 && prog.LastError != "" {
		msg += "\n" + prog.LastError
	}
	setStatus(msg)
	winutil.InfoDialog(a.hwnd(), "一括変換結果", msg)
}

//export goEditAction
func goEditAction(action C.int, arg C.int) {
	a := activeEditApp
	if a == nil {
		return
	}
	switch int(action) {
	case int(C.EACT_MODE_CHANGED):
		a.mode = int(arg)
	case int(C.EACT_ROTATE_CCW):
		a.rotateDeg = (a.rotateDeg + 270) % 360
		a.cropActive = false
		a.cropW, a.cropH = 0, 0
		C.imgv_edit_ui_set_crop(0, 0, 0, 0, 0)
		a.refreshPreview()
	case int(C.EACT_ROTATE_CW):
		a.rotateDeg = (a.rotateDeg + 90) % 360
		a.cropActive = false
		a.cropW, a.cropH = 0, 0
		C.imgv_edit_ui_set_crop(0, 0, 0, 0, 0)
		a.refreshPreview()
	case int(C.EACT_FLIP_H):
		a.flipH = !a.flipH
		a.refreshPreview()
	case int(C.EACT_FLIP_V):
		a.flipV = !a.flipV
		a.refreshPreview()
	case int(C.EACT_CROP_RESET):
		a.cropActive = false
		a.cropW, a.cropH = 0, 0
		a.updateOutInfo()
	case int(C.EACT_CROP_ASPECT):
		a.applyAspectPreset(int(arg))
	case int(C.EACT_OPTIONS_CHANGED):
		a.updateOutInfo()
	case int(C.EACT_PICK_OUT_FOLDER):
		if dir, ok := winutil.OpenFolderDialog(a.hwnd(), "出力先フォルダを選択"); ok {
			var st C.ImgvEditUIState
			C.imgv_edit_ui_get_state(&st)
			writeFixedC(&st.out_folder[0], 512, dir)
			st.save_mode = 2
			C.imgv_edit_ui_set_state(&st)
		}
	case int(C.EACT_OPEN_FILE):
		if p, ok := winutil.OpenFileDialog(a.hwnd()); ok {
			a.loadSingle(p)
		}
	case int(C.EACT_SAVE):
		a.doSave(false)
	case int(C.EACT_SAVE_AS):
		a.doSave(true)
	case int(C.EACT_BATCH_ADD_FILES):
		if p, ok := winutil.OpenFileDialog(a.hwnd()); ok {
			a.addBatchPath(p)
		}
	case int(C.EACT_BATCH_ADD_FOLDER):
		if dir, ok := winutil.OpenFolderDialog(a.hwnd(), "一括変換するフォルダを選択"); ok {
			a.addBatchPath(dir)
		}
	case int(C.EACT_BATCH_CLEAR):
		a.batchFiles = nil
		a.batchSeen = make(map[string]bool)
		a.updateBatchInfo()
		setStatus("リストをクリアしました")
	case int(C.EACT_BATCH_RUN):
		a.runBatch()
	}
}

//export goEditCropChanged
func goEditCropChanged(active, x, y, w, h C.int) {
	a := activeEditApp
	if a == nil {
		return
	}
	a.cropActive = active != 0
	a.cropX = int(x)
	a.cropY = int(y)
	a.cropW = int(w)
	a.cropH = int(h)
	a.updateOutInfo()
}

//export goEditDropFile
func goEditDropFile(path *C.char) {
	a := activeEditApp
	if a == nil || path == nil {
		return
	}
	a.handleDropOrOpen(C.GoString(path))
}
