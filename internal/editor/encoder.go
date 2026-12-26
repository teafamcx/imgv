// Generated with AI assistance (Gemini Helium (Medium)).
package editor

/*
#cgo CXXFLAGS: -std=c++17 -O2 -DUNICODE -D_UNICODE
#cgo LDFLAGS: -ld2d1 -ldwrite -lwindowscodecs -lole32 -loleaut32 -luuid -lshell32 -lshlwapi -lcomctl32 -lgdi32 -luser32 -static-libstdc++ -static-libgcc -Wl,-Bstatic -lwinpthread -Wl,-Bdynamic
#include "native_edit_ui.h"
#include <stdlib.h>
*/
import "C"
import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"unsafe"
)

func formatToInt(f OutputFormat) int {
	switch f {
	case FormatPNG:
		return 1
	case FormatBMP:
		return 2
	case FormatTIFF:
		return 3
	case FormatWebP:
		return 4
	default:
		return 0
	}
}

func intToFormat(i int) OutputFormat {
	switch i {
	case 1:
		return FormatPNG
	case 2:
		return FormatBMP
	case 3:
		return FormatTIFF
	case 4:
		return FormatWebP
	default:
		return FormatJPEG
	}
}

// ProcessFile loads srcPath, applies transform options, and writes dstPath.
// Handles JPEG EXIF preserve/strip and WebP cwebp.exe fallback if WIC WebP encoder is unavailable.
func ProcessFile(srcPath, dstPath string, opt Options) error {
	srcBytes, err := os.ReadFile(srcPath)
	if err != nil {
		return err
	}

	// Preserve original JPEG EXIF segment when requested.
	var origExif []byte
	if opt.KeepExif && opt.Format == FormatJPEG {
		origExif = ExtractJPEGExifSegment(srcBytes)
	}

	// Determine source dimensions after rotate/flip and optional crop for resize calculation.
	var srcW, srcH int
	if opt.CropW > 0 && opt.CropH > 0 {
		srcW, srcH = opt.CropW, opt.CropH
	} else {
		p := C.imgv_edit_decode_preview(unsafe.Pointer(&srcBytes[0]), C.int(len(srcBytes)),
			C.int(opt.RotateDeg), C.int(boolToInt(opt.FlipH)), C.int(boolToInt(opt.FlipV)), 1)
		if p.pixels != nil {
			C.imgv_edit_free(p.pixels)
		}
		if p.error_code != 0 {
			return fmt.Errorf("画像の読み込みに失敗しました (code=%d)", int(p.error_code))
		}
		srcW, srcH = int(p.orig_w), int(p.orig_h)
	}

	tw, th := ComputeResizeDimensions(srcW, srcH, opt)
	q := opt.Quality
	if q < 1 {
		q = 90
	}
	if q > 100 {
		q = 100
	}

	spec := C.ImgvTransformSpec{
		rotate_deg: C.int(opt.RotateDeg),
		flip_h:     C.int(boolToInt(opt.FlipH)),
		flip_v:     C.int(boolToInt(opt.FlipV)),
		crop_x:     C.int(opt.CropX),
		crop_y:     C.int(opt.CropY),
		crop_w:     C.int(opt.CropW),
		crop_h:     C.int(opt.CropH),
		target_w:   C.int(tw),
		target_h:   C.int(th),
		interp:     C.int(opt.Interp),
		format:     C.int(formatToInt(opt.Format)),
		quality:    C.int(q),
	}

	res := C.imgv_edit_transform_encode(unsafe.Pointer(&srcBytes[0]), C.int(len(srcBytes)), &spec)
	if res.error_code == 2 && opt.Format == FormatWebP {
		// Fallback to cwebp.exe if available.
		return encodeWebPWithCwebp(srcBytes, spec, dstPath, q)
	}
	if res.error_code != 0 || res.data == nil {
		if res.data != nil {
			C.imgv_edit_free(res.data)
		}
		return fmt.Errorf("エンコードに失敗しました (code=%d)", int(res.error_code))
	}
	outBytes := C.GoBytes(res.data, C.int(res.size))
	C.imgv_edit_free(res.data)

	if opt.Format == FormatJPEG {
		if opt.KeepExif && len(origExif) > 0 {
			outBytes = InjectJPEGExif(outBytes, origExif)
		} else if !opt.KeepExif {
			outBytes = StripJPEGExif(outBytes)
		}
	}

	if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return err
	}
	tmp := dstPath + ".imgvtmp"
	if err := os.WriteFile(tmp, outBytes, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, dstPath); err != nil {
		_ = os.Remove(tmp)
		return os.WriteFile(dstPath, outBytes, 0o644)
	}
	return nil
}

func encodeWebPWithCwebp(srcBytes []byte, spec C.ImgvTransformSpec, dstPath string, quality int) error {
	cwebp := findCwebp()
	if cwebp == "" {
		return fmt.Errorf("この環境の WIC には WebP エンコーダがありません。cwebp.exe を imgv-edit.exe と同じフォルダまたは PATH に配置してください。")
	}

	// First encode intermediate PNG via WIC.
	pngSpec := spec
	pngSpec.format = 1
	res := C.imgv_edit_transform_encode(unsafe.Pointer(&srcBytes[0]), C.int(len(srcBytes)), &pngSpec)
	if res.error_code != 0 || res.data == nil {
		if res.data != nil {
			C.imgv_edit_free(res.data)
		}
		return fmt.Errorf("WebP 変換用の一時 PNG 生成に失敗しました")
	}
	pngBytes := C.GoBytes(res.data, C.int(res.size))
	C.imgv_edit_free(res.data)

	tmpFile, err := os.CreateTemp("", "imgv-webp-*.png")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)
	if _, err := tmpFile.Write(pngBytes); err != nil {
		_ = tmpFile.Close()
		return err
	}
	_ = tmpFile.Close()

	if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return err
	}
	cmd := exec.Command(cwebp, "-q", strconv.Itoa(quality), tmpPath, "-o", dstPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("cwebp 実行失敗: %v (%s)", err, string(out))
	}
	return nil
}

func findCwebp() string {
	if exe, err := os.Executable(); err == nil {
		cand := filepath.Join(filepath.Dir(exe), "cwebp.exe")
		if _, err := os.Stat(cand); err == nil {
			return cand
		}
	}
	if p, err := exec.LookPath("cwebp"); err == nil {
		return p
	}
	return ""
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
