// Generated with AI assistance (Gemini Helium (Medium)).
//go:build ignore

package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

type rgb struct{ r, g, b float64 }

func lerp(a, b, t float64) float64 { return a + (b-a)*t }
func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func lerpColor(a, b rgb, t float64) rgb {
	t = clamp01(t)
	return rgb{lerp(a.r, b.r, t), lerp(a.g, b.g, t), lerp(a.b, b.b, t)}
}

func blend(dst *color.NRGBA, src rgb, alpha float64) {
	a := clamp01(alpha)
	if a <= 0 {
		return
	}
	da := float64(dst.A) / 255.0
	oa := a + da*(1-a)
	if oa <= 0 {
		return
	}
	dr, dg, db := float64(dst.R)/255.0, float64(dst.G)/255.0, float64(dst.B)/255.0
	or := (src.r*a + dr*da*(1-a)) / oa
	og := (src.g*a + dg*da*(1-a)) / oa
	ob := (src.b*a + db*da*(1-a)) / oa
	dst.R = uint8(clamp01(or)*255 + 0.5)
	dst.G = uint8(clamp01(og)*255 + 0.5)
	dst.B = uint8(clamp01(ob)*255 + 0.5)
	dst.A = uint8(clamp01(oa)*255 + 0.5)
}

func sdRoundRect(px, py, cx, cy, hw, hh, r float64) float64 {
	dx := math.Abs(px-cx) - (hw - r)
	dy := math.Abs(py-cy) - (hh - r)
	ox := math.Max(dx, 0)
	oy := math.Max(dy, 0)
	return math.Hypot(ox, oy) + math.Min(math.Max(dx, dy), 0) - r
}

func sdSegment(px, py, ax, ay, bx, by float64) float64 {
	pax, pay := px-ax, py-ay
	bax, bay := bx-ax, by-ay
	h := clamp01((pax*bax + pay*bay) / (bax*bax + bay*bay + 1e-9))
	return math.Hypot(pax-bax*h, pay-bay*h)
}

// 5x7 crisp bitmap-like rounded stroke font definitions for lowercase "imgv" / "edit"
type seg struct{ x1, y1, x2, y2 float64 }

var glyphs = map[rune][]seg{
	'I': {
		{0.50, 0.0, 0.50, 1.0},
	},
	'M': {
		{0.05, 1.0, 0.05, 0.0},
		{0.05, 0.0, 0.50, 0.62},
		{0.95, 0.0, 0.50, 0.62},
		{0.95, 1.0, 0.95, 0.0},
	},
	'G': {
		{0.88, 0.16, 0.62, 0.0},
		{0.62, 0.0, 0.28, 0.0},
		{0.28, 0.0, 0.08, 0.22},
		{0.08, 0.22, 0.08, 0.78},
		{0.08, 0.78, 0.28, 1.0},
		{0.28, 1.0, 0.68, 1.0},
		{0.68, 1.0, 0.90, 0.78},
		{0.90, 0.78, 0.90, 0.52},
		{0.52, 0.52, 0.90, 0.52},
	},
	'V': {
		{0.08, 0.0, 0.50, 1.0},
		{0.92, 0.0, 0.50, 1.0},
	},
	'E': {
		{0.14, 0.0, 0.14, 1.0},
		{0.14, 0.0, 0.88, 0.0},
		{0.14, 0.50, 0.76, 0.50},
		{0.14, 1.0, 0.88, 1.0},
	},
	'D': {
		{0.12, 0.0, 0.12, 1.0},
		{0.12, 0.0, 0.56, 0.0},
		{0.56, 0.0, 0.88, 0.26},
		{0.88, 0.26, 0.88, 0.74},
		{0.88, 0.74, 0.56, 1.0},
		{0.56, 1.0, 0.12, 1.0},
	},
	'T': {
		{0.06, 0.0, 0.94, 0.0},
		{0.50, 0.0, 0.50, 1.0},
	},
}

func drawIcon(size int, isEdit bool) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	fs := float64(size)

	// Color palette
	bgTop := rgb{0.11, 0.14, 0.20}
	bgBot := rgb{0.07, 0.08, 0.12}
	frameOuter := rgb{0.86, 0.72, 0.44} // warm gold/wood frame
	frameInner := rgb{0.62, 0.47, 0.25}
	skyTop := rgb{0.19, 0.48, 0.86}
	skyBot := rgb{0.50, 0.77, 0.96}
	mtnFar := rgb{0.24, 0.39, 0.62}
	mtnNear := rgb{0.13, 0.24, 0.40}
	sunCol := rgb{1.00, 0.88, 0.45}
	badgeCol := rgb{0.18, 0.46, 0.94}
	if isEdit {
		frameOuter = rgb{0.94, 0.57, 0.32}
		frameInner = rgb{0.70, 0.35, 0.18}
		skyTop = rgb{0.58, 0.24, 0.45}
		skyBot = rgb{0.95, 0.56, 0.40}
		mtnFar = rgb{0.46, 0.26, 0.40}
		mtnNear = rgb{0.24, 0.14, 0.25}
		sunCol = rgb{1.00, 0.92, 0.60}
		badgeCol = rgb{0.92, 0.38, 0.22}
	}

	// Render base rounded square + framed illustration
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			px := float64(x) + 0.5
			py := float64(y) + 0.5
			nx, ny := px/fs, py/fs

			var c color.NRGBA
			dBG := sdRoundRect(nx, ny, 0.5, 0.5, 0.46, 0.46, 0.18)
			aBG := clamp01(0.5 - dBG*fs)
			if aBG > 0 {
				blend(&c, lerpColor(bgTop, bgBot, ny), aBG)
				// Subtle top border highlight
				dIn := sdRoundRect(nx, ny, 0.5, 0.5, 0.452, 0.452, 0.172)
				if dIn > -0.015 && dIn < 0.004 {
					blend(&c, rgb{1, 1, 1}, 0.10*clamp01(1-ny*1.2))
				}
			}

			// Drop shadow under frame
			dSh := sdRoundRect(nx, ny, 0.5, 0.435, 0.37, 0.30, 0.055)
			if dSh < 0.05 {
				blend(&c, rgb{0, 0, 0}, 0.42*clamp01((0.05-dSh)/0.05))
			}

			// Outer picture frame (額縁)
			dFrame := sdRoundRect(nx, ny, 0.5, 0.415, 0.365, 0.29, 0.045)
			aFrame := clamp01(0.5 - dFrame*fs)
			if aFrame > 0 {
				bevel := clamp01((nx-0.13)*1.1 + (0.70-ny)*0.7)
				fc := lerpColor(frameInner, frameOuter, 0.25+0.75*bevel)
				blend(&c, fc, aFrame)

				// Inner groove shadow
				dMat := sdRoundRect(nx, ny, 0.5, 0.415, 0.305, 0.23, 0.022)
				if dMat < 0.015 {
					blend(&c, rgb{0.18, 0.12, 0.06}, 0.45*clamp01((0.015-dMat)/0.015))
				}
				// Off-white mat border inside frame
				aMat := clamp01(0.5 - dMat*fs)
				if aMat > 0 {
					blend(&c, rgb{0.96, 0.95, 0.92}, aMat)
				}

				// Illustration artwork inside mat
				dArt := sdRoundRect(nx, ny, 0.5, 0.415, 0.275, 0.20, 0.012)
				aArt := clamp01(0.5 - dArt*fs)
				if aArt > 0 {
					ty := clamp01((ny - 0.215) / 0.40)
					art := lerpColor(skyTop, skyBot, ty)

					// Sun
					sd := math.Hypot(nx-0.63, ny-0.32)
					if sd < 0.068 {
						art = lerpColor(art, sunCol, clamp01((0.068-sd)*fs))
					} else if sd < 0.12 {
						art = lerpColor(art, sunCol, 0.22*clamp01((0.12-sd)/0.052))
					}

					// Far mountain
					m1 := 0.48 - 0.13*math.Max(0, 1-math.Abs(nx-0.42)/0.22) - 0.09*math.Max(0, 1-math.Abs(nx-0.70)/0.18)
					if ny >= m1 {
						art = lerpColor(art, mtnFar, clamp01((ny-m1)*fs+0.5))
					}
					// Near mountain
					m2 := 0.54 - 0.16*math.Max(0, 1-math.Abs(nx-0.35)/0.23) - 0.12*math.Max(0, 1-math.Abs(nx-0.62)/0.24)
					if ny >= m2 {
						art = lerpColor(art, mtnNear, clamp01((ny-m2)*fs+0.5))
					}
					blend(&c, art, aArt)
				}
			}

			// Bottom label pill for crisp app name
			dPill := sdRoundRect(nx, ny, 0.5, 0.805, 0.31, 0.105, 0.055)
			aPill := clamp01(0.5 - dPill*fs)
			if aPill > 0 {
				blend(&c, badgeCol, aPill)
			}

			img.SetNRGBA(x, y, c)
		}
	}

	// Draw crisp text inside bottom pill: "IMGV" or "EDIT"
	label := "IMGV"
	if isEdit {
		label = "EDIT"
	}
	drawLabel(img, label, size)

	// Tiny crop marks hint on corners of artwork for edit
	if isEdit {
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				px := (float64(x) + 0.5) / fs
				py := (float64(y) + 0.5) / fs
				d1 := sdSegment(px, py, 0.245, 0.235, 0.30, 0.235)
				d2 := sdSegment(px, py, 0.245, 0.235, 0.245, 0.29)
				d3 := sdSegment(px, py, 0.755, 0.595, 0.70, 0.595)
				d4 := sdSegment(px, py, 0.755, 0.595, 0.755, 0.54)
				d := math.Min(math.Min(d1, d2), math.Min(d3, d4))
				if d < 0.014 {
					c := img.NRGBAAt(x, y)
					blend(&c, rgb{1, 1, 1}, clamp01((0.013-d)*fs+0.5))
					img.SetNRGBA(x, y, c)
				}
			}
		}
	}
	return img
}

func drawLabel(img *image.NRGBA, text string, size int) {
	fs := float64(size)
	runes := []rune(text)
	widths := make([]float64, len(runes))
	total := 0.0
	gap := 0.036
	for i, r := range runes {
		switch r {
		case 'I':
			widths[i] = 0.042
		case 'M':
			widths[i] = 0.118
		default:
			widths[i] = 0.095
		}
		total += widths[i]
		if i < len(runes)-1 {
			total += gap
		}
	}
	startX := 0.5 - total*0.5
	gh := 0.105
	baseY := 0.805 - gh*0.5
	stroke := 0.0135

	for y := int(fs * 0.69); y < int(fs*0.92); y++ {
		for x := int(fs * 0.18); x < int(fs*0.82); x++ {
			px := (float64(x) + 0.5) / fs
			py := (float64(y) + 0.5) / fs
			minD := 999.0
			cx := startX
			for i, r := range runes {
				gw := widths[i]
				if segs, ok := glyphs[r]; ok {
					for _, s := range segs {
						d := sdSegment(px, py, cx+s.x1*gw, baseY+s.y1*gh, cx+s.x2*gw, baseY+s.y2*gh)
						if d < minD {
							minD = d
						}
					}
				}
				cx += gw + gap
			}
			if minD < stroke+0.008 {
				c := img.NRGBAAt(x, y)
				blend(&c, rgb{1, 1, 1}, clamp01((stroke-minD)*fs+0.5))
				img.SetNRGBA(x, y, c)
			}
		}
	}
}

func downsample(src *image.NRGBA, dstSize int) *image.NRGBA {
	srcSize := src.Bounds().Dx()
	dst := image.NewNRGBA(image.Rect(0, 0, dstSize, dstSize))
	ratio := float64(srcSize) / float64(dstSize)
	for y := 0; y < dstSize; y++ {
		y0 := int(float64(y) * ratio)
		y1 := int(math.Ceil(float64(y+1) * ratio))
		if y1 > srcSize {
			y1 = srcSize
		}
		for x := 0; x < dstSize; x++ {
			x0 := int(float64(x) * ratio)
			x1 := int(math.Ceil(float64(x+1) * ratio))
			if x1 > srcSize {
				x1 = srcSize
			}
			var sr, sg, sb, sa, cnt float64
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					p := src.NRGBAAt(sx, sy)
					a := float64(p.A) / 255.0
					sr += float64(p.R) * a
					sg += float64(p.G) * a
					sb += float64(p.B) * a
					sa += a
					cnt++
				}
			}
			if sa > 0 {
				dst.SetNRGBA(x, y, color.NRGBA{
					R: uint8(clamp01(sr/sa/255.0)*255 + 0.5),
					G: uint8(clamp01(sg/sa/255.0)*255 + 0.5),
					B: uint8(clamp01(sb/sa/255.0)*255 + 0.5),
					A: uint8(clamp01(sa/cnt)*255 + 0.5),
				})
			}
		}
	}
	return dst
}

func writeICO(path string, base256 *image.NRGBA, sizes []int) error {
	var blobs [][]byte
	for _, sz := range sizes {
		im := base256
		if sz != 256 {
			im = downsample(base256, sz)
		}
		var b bytes.Buffer
		if err := png.Encode(&b, im); err != nil {
			return err
		}
		blobs = append(blobs, b.Bytes())
	}

	var out bytes.Buffer
	_ = binary.Write(&out, binary.LittleEndian, uint16(0)) // reserved
	_ = binary.Write(&out, binary.LittleEndian, uint16(1)) // type: icon
	_ = binary.Write(&out, binary.LittleEndian, uint16(len(sizes)))

	offset := uint32(6 + 16*len(sizes))
	for i, sz := range sizes {
		w := uint8(sz)
		if sz >= 256 {
			w = 0
		}
		out.WriteByte(w)
		out.WriteByte(w)
		out.WriteByte(0) // palette
		out.WriteByte(0) // reserved
		_ = binary.Write(&out, binary.LittleEndian, uint16(1))
		_ = binary.Write(&out, binary.LittleEndian, uint16(32))
		_ = binary.Write(&out, binary.LittleEndian, uint32(len(blobs[i])))
		_ = binary.Write(&out, binary.LittleEndian, offset)
		offset += uint32(len(blobs[i]))
	}
	for _, b := range blobs {
		out.Write(b)
	}
	return os.WriteFile(path, out.Bytes(), 0o644)
}

func main() {
	outDir := "assets"
	_ = os.MkdirAll(outDir, 0o755)
	sizes := []int{256, 128, 64, 48, 32, 24, 16}

	for _, spec := range []struct {
		name   string
		isEdit bool
	}{
		{"imgv", false},
		{"imgv-edit", true},
	} {
		// Supersample at 512 then downsample to 256 for silky anti-aliasing
		hi := drawIcon(512, spec.isEdit)
		base256 := downsample(hi, 256)

		icoPath := filepath.Join(outDir, spec.name+".ico")
		if err := writeICO(icoPath, base256, sizes); err != nil {
			panic(err)
		}
		prevPath := filepath.Join(outDir, spec.name+"_preview.png")
		var b bytes.Buffer
		if err := png.Encode(&b, base256); err != nil {
			panic(err)
		}
		if err := os.WriteFile(prevPath, b.Bytes(), 0o644); err != nil {
			panic(err)
		}
		fmt.Printf("Generated %s and %s\n", icoPath, prevPath)
	}
}
