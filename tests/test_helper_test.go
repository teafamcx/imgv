// Generated with AI assistance (Gemini Helium (Medium)).
package tests

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func createTestPNG(t *testing.T, dir, name string, w, h int) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{
				R: uint8((x * 255) / max(1, w-1)),
				G: uint8((y * 255) / max(1, h-1)),
				B: 160,
				A: 255,
			})
		}
	}
	p := filepath.Join(dir, name)
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	_ = f.Close()
	return p
}

// buildFakeExifJPEG creates a minimal JPEG containing an APP1 EXIF segment
// (with Make, Model, FNumber, ExposureTime, ISO, FocalLength, DateTimeOriginal, Orientation).
func buildFakeExifJPEG(bigEndian bool, orientation uint16, withAPP0 bool) []byte {
	var bo binary.ByteOrder = binary.LittleEndian
	byteOrderTag := []byte("II")
	if bigEndian {
		bo = binary.BigEndian
		byteOrderTag = []byte("MM")
	}

	var tiff bytes.Buffer
	// Header (8 bytes)
	tiff.Write(byteOrderTag)
	_ = binary.Write(&tiff, bo, uint16(0x002A))
	_ = binary.Write(&tiff, bo, uint32(8))

	// IFD0: 4 entries (Make, Model, Orientation, ExifOffset)
	ifd0Start := 8
	ifd0Entries := 4
	ifd0Size := 2 + ifd0Entries*12 + 4
	exifIFDOff := ifd0Start + ifd0Size

	// Strings/rationals placed after ExifIFD
	exifEntries := 6
	exifSize := 2 + exifEntries*12 + 4
	dataOff := exifIFDOff + exifSize

	var extra bytes.Buffer
	addASCII := func(s string) (uint32, uint32) {
		off := uint32(dataOff + extra.Len())
		extra.WriteString(s)
		extra.WriteByte(0)
		return uint32(len(s) + 1), off
	}
	addRational := func(n, d uint32) uint32 {
		off := uint32(dataOff + extra.Len())
		_ = binary.Write(&extra, bo, n)
		_ = binary.Write(&extra, bo, d)
		return off
	}

	writeEntry := func(buf *bytes.Buffer, tag, typ uint16, num uint32, val uint32, inlineU16 uint16, isInlineU16 bool) {
		_ = binary.Write(buf, bo, tag)
		_ = binary.Write(buf, bo, typ)
		_ = binary.Write(buf, bo, num)
		if isInlineU16 {
			_ = binary.Write(buf, bo, inlineU16)
			_ = binary.Write(buf, bo, uint16(0))
		} else {
			_ = binary.Write(buf, bo, val)
		}
	}

	makeLen, makeOff := addASCII("TestMaker")
	modelLen, modelOff := addASCII("CamX1")
	expOff := addRational(1, 250)
	fnumOff := addRational(28, 10)
	flOff := addRational(50, 1)
	dtLen, dtOff := addASCII("2026:12:26 02:00:00")
	lensLen, lensOff := addASCII("50mm F1.8")

	// Write IFD0
	_ = binary.Write(&tiff, bo, uint16(ifd0Entries))
	writeEntry(&tiff, 0x010F, 2, makeLen, makeOff, 0, false)
	writeEntry(&tiff, 0x0110, 2, modelLen, modelOff, 0, false)
	writeEntry(&tiff, 0x0112, 3, 1, 0, orientation, true)
	writeEntry(&tiff, 0x8769, 4, 1, uint32(exifIFDOff), 0, false)
	_ = binary.Write(&tiff, bo, uint32(0)) // next IFD

	// Write ExifIFD
	_ = binary.Write(&tiff, bo, uint16(exifEntries))
	writeEntry(&tiff, 0x829A, 5, 1, expOff, 0, false)
	writeEntry(&tiff, 0x829D, 5, 1, fnumOff, 0, false)
	writeEntry(&tiff, 0x8827, 3, 1, 0, 400, true)
	writeEntry(&tiff, 0x9003, 2, dtLen, dtOff, 0, false)
	writeEntry(&tiff, 0x920A, 5, 1, flOff, 0, false)
	writeEntry(&tiff, 0xA434, 2, lensLen, lensOff, 0, false)
	_ = binary.Write(&tiff, bo, uint32(0))

	tiff.Write(extra.Bytes())

	var app1 bytes.Buffer
	app1.WriteString("Exif\x00\x00")
	app1.Write(tiff.Bytes())

	var jpeg bytes.Buffer
	jpeg.Write([]byte{0xFF, 0xD8})
	if withAPP0 {
		// Minimal APP0 JFIF segment
		jpeg.Write([]byte{0xFF, 0xE0, 0x00, 0x10})
		jpeg.Write([]byte{'J', 'F', 'I', 'F', 0, 1, 1, 0, 0, 1, 0, 1, 0, 0})
	}
	jpeg.Write([]byte{0xFF, 0xE1})
	_ = binary.Write(&jpeg, binary.BigEndian, uint16(app1.Len()+2))
	jpeg.Write(app1.Bytes())
	jpeg.Write([]byte{0xFF, 0xD9})
	return jpeg.Bytes()
}
