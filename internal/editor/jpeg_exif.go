// Generated with AI assistance (Gemini Helium (Medium)).
package editor

import (
	"bytes"
	"encoding/binary"
)

// ExtractJPEGExifSegment returns the raw APP1 EXIF segment (starting with FF E1 len "Exif\0\0")
// from a JPEG byte slice, or nil if none is found.
func ExtractJPEGExifSegment(jpeg []byte) []byte {
	if len(jpeg) < 4 || jpeg[0] != 0xFF || jpeg[1] != 0xD8 {
		return nil
	}
	pos := 2
	for pos+4 <= len(jpeg) {
		if jpeg[pos] != 0xFF {
			break
		}
		marker := jpeg[pos+1]
		if marker == 0xDA || marker == 0xD9 {
			break
		}
		segLen := int(binary.BigEndian.Uint16(jpeg[pos+2 : pos+4]))
		if segLen < 2 || pos+2+segLen > len(jpeg) {
			break
		}
		if marker == 0xE1 && segLen >= 8 {
			payload := jpeg[pos+4 : pos+2+segLen]
			if bytes.HasPrefix(payload, []byte("Exif\x00\x00")) {
				out := make([]byte, 2+segLen)
				copy(out, jpeg[pos:pos+2+segLen])
				return out
			}
		}
		pos += 2 + segLen
	}
	return nil
}

// StripJPEGExif removes all APP1 EXIF segments from a JPEG byte slice.
func StripJPEGExif(jpeg []byte) []byte {
	if len(jpeg) < 4 || jpeg[0] != 0xFF || jpeg[1] != 0xD8 {
		return jpeg
	}
	var out bytes.Buffer
	out.Write(jpeg[:2])
	pos := 2
	for pos+4 <= len(jpeg) {
		if jpeg[pos] != 0xFF {
			out.Write(jpeg[pos:])
			return out.Bytes()
		}
		marker := jpeg[pos+1]
		if marker == 0xDA || marker == 0xD9 {
			out.Write(jpeg[pos:])
			return out.Bytes()
		}
		segLen := int(binary.BigEndian.Uint16(jpeg[pos+2 : pos+4]))
		if segLen < 2 || pos+2+segLen > len(jpeg) {
			out.Write(jpeg[pos:])
			return out.Bytes()
		}
		isExif := false
		if marker == 0xE1 && segLen >= 8 {
			payload := jpeg[pos+4 : pos+2+segLen]
			if bytes.HasPrefix(payload, []byte("Exif\x00\x00")) {
				isExif = true
			}
		}
		if !isExif {
			out.Write(jpeg[pos : pos+2+segLen])
		}
		pos += 2 + segLen
	}
	out.Write(jpeg[pos:])
	return out.Bytes()
}

// ResetExifOrientationToNormal sets Orientation (tag 0x0112) in an APP1 EXIF segment to 1.
func ResetExifOrientationToNormal(app1Seg []byte) []byte {
	if len(app1Seg) < 18 || app1Seg[0] != 0xFF || app1Seg[1] != 0xE1 {
		return app1Seg
	}
	out := make([]byte, len(app1Seg))
	copy(out, app1Seg)
	if !bytes.HasPrefix(out[4:10], []byte("Exif\x00\x00")) {
		return out
	}
	tiff := out[10:]
	if len(tiff) < 8 {
		return out
	}
	var bo binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		bo = binary.LittleEndian
	case "MM":
		bo = binary.BigEndian
	default:
		return out
	}
	if bo.Uint16(tiff[2:4]) != 0x002A {
		return out
	}
	ifd0 := int(bo.Uint32(tiff[4:8]))
	if ifd0 <= 0 || ifd0+2 > len(tiff) {
		return out
	}
	count := int(bo.Uint16(tiff[ifd0 : ifd0+2]))
	pos := ifd0 + 2
	for i := 0; i < count; i++ {
		if pos+12 > len(tiff) {
			break
		}
		tag := bo.Uint16(tiff[pos : pos+2])
		typ := bo.Uint16(tiff[pos+2 : pos+4])
		if tag == 0x0112 && typ == 3 {
			bo.PutUint16(tiff[pos+8:pos+10], 1)
			break
		}
		pos += 12
	}
	return out
}

// InjectJPEGExif inserts an APP1 EXIF segment into dstJPEG (replacing any existing EXIF segment).
func InjectJPEGExif(dstJPEG []byte, app1Seg []byte) []byte {
	if len(app1Seg) == 0 || len(dstJPEG) < 4 || dstJPEG[0] != 0xFF || dstJPEG[1] != 0xD8 {
		return dstJPEG
	}
	clean := StripJPEGExif(dstJPEG)
	if len(clean) < 2 {
		return dstJPEG
	}
	normSeg := ResetExifOrientationToNormal(app1Seg)
	var out bytes.Buffer
	out.Grow(len(clean) + len(normSeg))
	// Insert right after SOI (or after APP0 JFIF if present).
	insertAt := 2
	if len(clean) >= 4 && clean[2] == 0xFF && clean[3] == 0xE0 {
		segLen := int(binary.BigEndian.Uint16(clean[4:6]))
		if segLen >= 2 && 4+segLen <= len(clean) {
			insertAt = 4 + segLen
		}
	}
	out.Write(clean[:insertAt])
	out.Write(normSeg)
	out.Write(clean[insertAt:])
	return out.Bytes()
}
