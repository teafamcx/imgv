// Generated with AI assistance (Gemini Helium (Medium)).
package media

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
)

// ExifInfo holds commonly viewed EXIF tags extracted with zero external dependencies.
type ExifInfo struct {
	Make         string
	Model        string
	LensModel    string
	DateTime     string
	ExposureTime string
	FNumber      string
	ISO          string
	FocalLength  string
	Orientation  uint16
}

// ParseExif extracts basic EXIF tags from raw JPEG bytes.
func ParseExif(data []byte) ExifInfo {
	var info ExifInfo
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return info
	}
	pos := 2
	for pos+4 <= len(data) {
		if data[pos] != 0xFF {
			break
		}
		marker := data[pos+1]
		if marker == 0xDA || marker == 0xD9 { // SOS / EOI
			break
		}
		segLen := int(binary.BigEndian.Uint16(data[pos+2 : pos+4]))
		if segLen < 2 || pos+2+segLen > len(data) {
			break
		}
		if marker == 0xE1 && segLen >= 8 {
			seg := data[pos+4 : pos+2+segLen]
			if bytes.HasPrefix(seg, []byte("Exif\x00\x00")) {
				parseTIFF(seg[6:], &info)
				return info
			}
		}
		pos += 2 + segLen
	}
	return info
}

func parseTIFF(tiff []byte, info *ExifInfo) {
	if len(tiff) < 8 {
		return
	}
	var bo binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		bo = binary.LittleEndian
	case "MM":
		bo = binary.BigEndian
	default:
		return
	}
	if bo.Uint16(tiff[2:4]) != 0x002A {
		return
	}
	ifd0Off := int(bo.Uint32(tiff[4:8]))
	exifOff := parseIFD(tiff, bo, ifd0Off, false, info)
	if exifOff > 0 {
		parseIFD(tiff, bo, exifOff, true, info)
	}
}

func parseIFD(tiff []byte, bo binary.ByteOrder, off int, isExifSub bool, info *ExifInfo) int {
	if off <= 0 || off+2 > len(tiff) {
		return 0
	}
	count := int(bo.Uint16(tiff[off : off+2]))
	exifSubOff := 0
	pos := off + 2
	for i := 0; i < count; i++ {
		if pos+12 > len(tiff) {
			break
		}
		tag := bo.Uint16(tiff[pos : pos+2])
		typ := bo.Uint16(tiff[pos+2 : pos+4])
		num := bo.Uint32(tiff[pos+4 : pos+8])
		valField := tiff[pos+8 : pos+12]

		if !isExifSub {
			switch tag {
			case 0x010F:
				info.Make = readASCII(tiff, bo, typ, num, valField)
			case 0x0110:
				info.Model = readASCII(tiff, bo, typ, num, valField)
			case 0x0112:
				if typ == 3 && num >= 1 {
					info.Orientation = bo.Uint16(valField[:2])
				}
			case 0x0132:
				if info.DateTime == "" {
					info.DateTime = readASCII(tiff, bo, typ, num, valField)
				}
			case 0x8769:
				if typ == 4 && num == 1 {
					exifSubOff = int(bo.Uint32(valField))
				}
			}
		} else {
			switch tag {
			case 0x829A: // ExposureTime
				if n, d, ok := readRational(tiff, bo, typ, num, valField); ok && d != 0 {
					if n >= d {
						info.ExposureTime = fmt.Sprintf("%.1fs", float64(n)/float64(d))
					} else if n > 0 {
						denom := float64(d) / float64(n)
						info.ExposureTime = fmt.Sprintf("1/%.0fs", denom)
					}
				}
			case 0x829D: // FNumber
				if n, d, ok := readRational(tiff, bo, typ, num, valField); ok && d != 0 {
					info.FNumber = fmt.Sprintf("f/%.1f", float64(n)/float64(d))
				}
			case 0x8827: // ISO
				if typ == 3 && num >= 1 {
					info.ISO = fmt.Sprintf("%d", bo.Uint16(valField[:2]))
				}
			case 0x9003: // DateTimeOriginal
				if s := readASCII(tiff, bo, typ, num, valField); s != "" {
					info.DateTime = s
				}
			case 0x920A: // FocalLength
				if n, d, ok := readRational(tiff, bo, typ, num, valField); ok && d != 0 {
					info.FocalLength = fmt.Sprintf("%.1fmm", float64(n)/float64(d))
				}
			case 0xA434: // LensModel
				info.LensModel = readASCII(tiff, bo, typ, num, valField)
			}
		}
		pos += 12
	}
	return exifSubOff
}

func readASCII(tiff []byte, bo binary.ByteOrder, typ uint16, num uint32, valField []byte) string {
	if typ != 2 || num == 0 {
		return ""
	}
	var raw []byte
	if num <= 4 {
		raw = valField[:num]
	} else {
		off := int(bo.Uint32(valField))
		if off < 0 || off+int(num) > len(tiff) {
			return ""
		}
		raw = tiff[off : off+int(num)]
	}
	s := string(bytes.TrimRight(raw, "\x00"))
	return strings.TrimSpace(s)
}

func readRational(tiff []byte, bo binary.ByteOrder, typ uint16, num uint32, valField []byte) (uint32, uint32, bool) {
	if typ != 5 || num < 1 {
		return 0, 0, false
	}
	off := int(bo.Uint32(valField))
	if off < 0 || off+8 > len(tiff) {
		return 0, 0, false
	}
	return bo.Uint32(tiff[off : off+4]), bo.Uint32(tiff[off+4 : off+8]), true
}
