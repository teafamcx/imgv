// Generated with AI assistance (Gemini Helium (Medium)).
package winutil

/*
#cgo CXXFLAGS: -std=c++17 -O2 -DUNICODE -D_UNICODE
#cgo LDFLAGS: -lcomdlg32 -lcomctl32 -lshell32 -lole32 -luuid -lgdi32 -luser32 -static-libstdc++ -static-libgcc -Wl,-Bstatic -lwinpthread -Wl,-Bdynamic
#include "win_dialogs.h"
#include <stdlib.h>
#include <string.h>
extern int imgvGoResetKeymap(ImgvKeymapRow* rows, int count);
*/
import "C"
import (
	"strings"
	"unsafe"

	"imgv/internal/config"
)

// OpenFileDialog opens a Win32 file picker for images and ZIP/CBZ archives.
func OpenFileDialog(ownerHWND uintptr) (string, bool) {
	p := C.imgv_dlg_open_file(unsafe.Pointer(ownerHWND))
	if p == nil {
		return "", false
	}
	defer C.imgv_dlg_free(p)
	return C.GoString(p), true
}

// OpenFolderDialog opens a modern folder picker dialog.
func OpenFolderDialog(ownerHWND uintptr, title string) (string, bool) {
	ct := C.CString(title)
	defer C.free(unsafe.Pointer(ct))
	p := C.imgv_dlg_open_folder(unsafe.Pointer(ownerHWND), ct)
	if p == nil {
		return "", false
	}
	defer C.imgv_dlg_free(p)
	return C.GoString(p), true
}

// InputTextDialog prompts the user for a single line of text.
func InputTextDialog(ownerHWND uintptr, title, label, initial string) (string, bool) {
	ct := C.CString(title)
	cl := C.CString(label)
	ci := C.CString(initial)
	defer C.free(unsafe.Pointer(ct))
	defer C.free(unsafe.Pointer(cl))
	defer C.free(unsafe.Pointer(ci))
	p := C.imgv_dlg_input_text(unsafe.Pointer(ownerHWND), ct, cl, ci)
	if p == nil {
		return "", false
	}
	defer C.imgv_dlg_free(p)
	return C.GoString(p), true
}

// ConfirmDialog shows a Yes/No MessageBox.
func ConfirmDialog(ownerHWND uintptr, title, message string) bool {
	ct := C.CString(title)
	cm := C.CString(message)
	defer C.free(unsafe.Pointer(ct))
	defer C.free(unsafe.Pointer(cm))
	return C.imgv_dlg_confirm(unsafe.Pointer(ownerHWND), ct, cm) != 0
}

// InfoDialog shows an OK information MessageBox.
func InfoDialog(ownerHWND uintptr, title, message string) {
	ct := C.CString(title)
	cm := C.CString(message)
	defer C.free(unsafe.Pointer(ct))
	defer C.free(unsafe.Pointer(cm))
	C.imgv_dlg_info(unsafe.Pointer(ownerHWND), ct, cm)
}

// MoveToTrash moves a file to the Windows Recycle Bin.
func MoveToTrash(ownerHWND uintptr, path string) bool {
	cp := C.CString(path)
	defer C.free(unsafe.Pointer(cp))
	return C.imgv_move_to_trash(unsafe.Pointer(ownerHWND), cp) == 0
}

// RevealInExplorer opens File Explorer with path selected.
func RevealInExplorer(path string) bool {
	cp := C.CString(path)
	defer C.free(unsafe.Pointer(cp))
	return C.imgv_reveal_in_explorer(cp) == 0
}

// CopyTextClipboard copies a UTF-8 string to the clipboard as UTF-16.
func CopyTextClipboard(ownerHWND uintptr, text string) bool {
	ct := C.CString(text)
	defer C.free(unsafe.Pointer(ct))
	return C.imgv_copy_text_clipboard(unsafe.Pointer(ownerHWND), ct) == 0
}

// CopyImageClipboard copies a PBGRA32 pixel buffer to the clipboard as CF_DIB.
func CopyImageClipboard(ownerHWND uintptr, pixels unsafe.Pointer, width, height, stride int) bool {
	if pixels == nil || width <= 0 || height <= 0 {
		return false
	}
	return C.imgv_copy_image_clipboard(unsafe.Pointer(ownerHWND), pixels, C.int(width), C.int(height), C.int(stride)) == 0
}

//export imgvGoResetKeymap
func imgvGoResetKeymap(rows *C.ImgvKeymapRow, count C.int) C.int {
	defs := config.DefaultBindings()
	slice := unsafe.Slice(rows, int(count))
	for i := range slice {
		act := config.Action(C.GoString(slice[i].id))
		joined := strings.Join(defs[act], ";")
		writeCBuf(&slice[i].triggers[0], 512, joined)
	}
	return 1
}

func writeCBuf(dst *C.char, capLen int, s string) {
	b := unsafe.Slice((*byte)(unsafe.Pointer(dst)), capLen)
	n := len(s)
	if n >= capLen {
		n = capLen - 1
	}
	copy(b[:n], s[:n])
	b[n] = 0
}

// OpenKeymapDialog displays the modal key/wheel/mouse button binding editor.
// Returns updated bindings and true if saved, or nil and false if cancelled.
func OpenKeymapDialog(ownerHWND uintptr, cfg *config.Config) (map[config.Action][]string, bool) {
	current := cfg.CloneBindings()
	n := len(config.AllActions)
	rows := make([]C.ImgvKeymapRow, n)
	cStrings := make([]*C.char, 0, n*3)
	defer func() {
		for _, p := range cStrings {
			C.free(unsafe.Pointer(p))
		}
	}()

	for i, info := range config.AllActions {
		cid := C.CString(string(info.ID))
		ccat := C.CString(info.Category)
		clbl := C.CString(info.Label)
		cStrings = append(cStrings, cid, ccat, clbl)
		rows[i].id = cid
		rows[i].category = ccat
		rows[i].label = clbl
		writeCBuf(&rows[i].triggers[0], 512, strings.Join(current[info.ID], ";"))
	}

	ok := C.imgv_dlg_keymap_editor(unsafe.Pointer(ownerHWND), &rows[0], C.int(n), (*[0]byte)(C.imgvGoResetKeymap))
	if ok == 0 {
		return nil, false
	}

	updated := make(map[config.Action][]string, n)
	for i, info := range config.AllActions {
		raw := C.GoString(&rows[i].triggers[0])
		if raw == "" {
			updated[info.ID] = []string{}
			continue
		}
		parts := strings.Split(raw, ";")
		list := make([]string, 0, len(parts))
		for _, p := range parts {
			if nt := config.NormalizeTrigger(p); nt != "" {
				list = append(list, nt)
			}
		}
		updated[info.ID] = list
	}
	return updated, true
}
