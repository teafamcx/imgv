// Generated with AI assistance (Gemini Helium (Medium)).
package editor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ResizeMode controls how target output dimensions are calculated.
type ResizeMode int

const (
	ResizeNone     ResizeMode = 0
	ResizePixels   ResizeMode = 1
	ResizePercent  ResizeMode = 2
	ResizeLongEdge ResizeMode = 3
)

// InterpMode controls scaling interpolation quality.
type InterpMode int

const (
	InterpHigh    InterpMode = 0 // Fant / high quality
	InterpLinear  InterpMode = 1 // Bilinear
	InterpNearest InterpMode = 2 // Nearest neighbor
)

// OutputFormat identifies the target encoding format.
type OutputFormat string

const (
	FormatJPEG OutputFormat = "jpg"
	FormatPNG  OutputFormat = "png"
	FormatBMP  OutputFormat = "bmp"
	FormatTIFF OutputFormat = "tif"
	FormatWebP OutputFormat = "webp"
)

// SaveMode controls output file destination rules.
type SaveMode int

const (
	SaveOverwrite SaveMode = 0
	SaveSuffix    SaveMode = 1
	SaveFolder    SaveMode = 2
)

// Options describes an edit / conversion job.
type Options struct {
	RotateDeg int  // 0, 90, 180, 270
	FlipH     bool
	FlipV     bool

	// Crop in post-rotate/flip image pixel coordinates (ignored when CropW<=0 or CropH<=0)
	CropX, CropY, CropW, CropH int

	ResizeMode ResizeMode
	Width      int
	Height     int
	Percent    float64
	LongEdge   int
	KeepAspect bool
	Interp     InterpMode

	Format   OutputFormat
	Quality  int // 1..100 (for JPEG/WebP)
	KeepExif bool

	SaveMode  SaveMode
	Suffix    string
	OutFolder string
}

// ComputeResizeDimensions calculates the output (w, h) given source (srcW, srcH) and options.
func ComputeResizeDimensions(srcW, srcH int, opt Options) (int, int) {
	if srcW <= 0 || srcH <= 0 {
		return srcW, srcH
	}
	switch opt.ResizeMode {
	case ResizePercent:
		pct := opt.Percent
		if pct <= 0 {
			return srcW, srcH
		}
		nw := int(float64(srcW)*pct/100.0 + 0.5)
		nh := int(float64(srcH)*pct/100.0 + 0.5)
		if nw < 1 {
			nw = 1
		}
		if nh < 1 {
			nh = 1
		}
		return nw, nh
	case ResizeLongEdge:
		if opt.LongEdge <= 0 {
			return srcW, srcH
		}
		long := srcW
		if srcH > long {
			long = srcH
		}
		if long <= opt.LongEdge {
			return srcW, srcH
		}
		scale := float64(opt.LongEdge) / float64(long)
		nw := int(float64(srcW)*scale + 0.5)
		nh := int(float64(srcH)*scale + 0.5)
		if nw < 1 {
			nw = 1
		}
		if nh < 1 {
			nh = 1
		}
		return nw, nh
	case ResizePixels:
		tw, th := opt.Width, opt.Height
		if tw <= 0 && th <= 0 {
			return srcW, srcH
		}
		if opt.KeepAspect {
			if tw > 0 && th > 0 {
				sx := float64(tw) / float64(srcW)
				sy := float64(th) / float64(srcH)
				sc := sx
				if sy < sc {
					sc = sy
				}
				nw := int(float64(srcW)*sc + 0.5)
				nh := int(float64(srcH)*sc + 0.5)
				if nw < 1 {
					nw = 1
				}
				if nh < 1 {
					nh = 1
				}
				return nw, nh
			}
			if tw > 0 {
				nh := int(float64(srcH)*float64(tw)/float64(srcW) + 0.5)
				if nh < 1 {
					nh = 1
				}
				return tw, nh
			}
			nw := int(float64(srcW)*float64(th)/float64(srcH) + 0.5)
			if nw < 1 {
				nw = 1
			}
			return nw, th
		}
		if tw <= 0 {
			tw = srcW
		}
		if th <= 0 {
			th = srcH
		}
		return tw, th
	default:
		return srcW, srcH
	}
}

// ComputeOutputPath determines the output file path according to SaveMode, Suffix, OutFolder, and Format.
func ComputeOutputPath(inputPath string, opt Options) string {
	dir := filepath.Dir(inputPath)
	base := filepath.Base(inputPath)
	origExt := filepath.Ext(base)
	stem := strings.TrimSuffix(base, origExt)
	newExt := "." + strings.ToLower(string(opt.Format))
	if newExt == "." {
		newExt = origExt
	}

	switch opt.SaveMode {
	case SaveOverwrite:
		return filepath.Join(dir, stem+newExt)
	case SaveFolder:
		outDir := opt.OutFolder
		if outDir == "" {
			outDir = dir
		}
		suffix := opt.Suffix
		return filepath.Join(outDir, stem+suffix+newExt)
	default: // SaveSuffix
		suffix := opt.Suffix
		if suffix == "" {
			suffix = "_edited"
		}
		return filepath.Join(dir, stem+suffix+newExt)
	}
}

// ApplyAspectRatio constrains a crop rectangle (x,y,w,h) inside bounds (bw,bh) to ratio (rw/rh).
func ApplyAspectRatio(x, y, w, h, bw, bh int, ratio float64) (int, int, int, int) {
	if ratio <= 0 || bw <= 0 || bh <= 0 {
		return clampRect(x, y, w, h, bw, bh)
	}
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	cx := float64(x) + float64(w)*0.5
	cy := float64(y) + float64(h)*0.5
	nw := float64(w)
	nh := nw / ratio
	if nh > float64(bh) {
		nh = float64(bh)
		nw = nh * ratio
	}
	if nw > float64(bw) {
		nw = float64(bw)
		nh = nw / ratio
	}
	nx := int(cx - nw*0.5 + 0.5)
	ny := int(cy - nh*0.5 + 0.5)
	return clampRect(nx, ny, int(nw+0.5), int(nh+0.5), bw, bh)
}

func clampRect(x, y, w, h, bw, bh int) (int, int, int, int) {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	if w > bw {
		w = bw
	}
	if h > bh {
		h = bh
	}
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if x+w > bw {
		x = bw - w
	}
	if y+h > bh {
		y = bh - h
	}
	return x, y, w, h
}

// BatchProgress reports progress for a batch conversion job.
type BatchProgress struct {
	Done      int
	Total     int
	Succeeded int
	Failed    int
	LastFile  string
	LastError string
}

// RunBatch converts multiple files sequentially (keeping peak memory very low).
func RunBatch(files []string, opt Options, cancel <-chan struct{}, onProgress func(BatchProgress)) BatchProgress {
	var prog BatchProgress
	prog.Total = len(files)
	// Never apply single-image crop box to batch jobs.
	opt.CropX, opt.CropY, opt.CropW, opt.CropH = 0, 0, 0, 0

	if opt.SaveMode == SaveFolder && opt.OutFolder != "" {
		_ = os.MkdirAll(opt.OutFolder, 0o755)
	}

	for _, f := range files {
		select {
		case <-cancel:
			prog.LastError = "キャンセルされました"
			if onProgress != nil {
				onProgress(prog)
			}
			return prog
		default:
		}

		dst := ComputeOutputPath(f, opt)
		err := ProcessFile(f, dst, opt)
		prog.Done++
		prog.LastFile = filepath.Base(f)
		if err != nil {
			prog.Failed++
			prog.LastError = fmt.Sprintf("%s: %v", filepath.Base(f), err)
		} else {
			prog.Succeeded++
		}
		if onProgress != nil {
			onProgress(prog)
		}
	}
	return prog
}
