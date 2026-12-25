// Generated with AI assistance (Gemini Helium (Medium)).
package media

import (
	"path/filepath"
	"strings"
	"unicode"
)

var imageExts = map[string]string{
	".jpg":  "JPEG",
	".jpeg": "JPEG",
	".jpe":  "JPEG",
	".png":  "PNG",
	".bmp":  "BMP",
	".dib":  "BMP",
	".gif":  "GIF",
	".tif":  "TIFF",
	".tiff": "TIFF",
	".ico":  "ICO",
	".webp": "WebP",
	".avif": "AVIF",
}

var archiveExts = map[string]bool{
	".zip": true,
	".cbz": true,
}

// IsImageFile reports whether path has a supported image extension.
func IsImageFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	_, ok := imageExts[ext]
	return ok
}

// FormatName returns a human-readable format name for path.
func FormatName(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	if name, ok := imageExts[ext]; ok {
		return name
	}
	return strings.ToUpper(strings.TrimPrefix(ext, "."))
}

// IsArchiveFile reports whether path is a supported archive (ZIP / CBZ).
func IsArchiveFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return archiveExts[ext]
}

// NaturalLess compares two strings in natural numeric order (e.g. "img2.png" < "img10.png").
func NaturalLess(a, b string) bool {
	ra := []rune(a)
	rb := []rune(b)
	ia, ib := 0, 0
	for ia < len(ra) && ib < len(rb) {
		ca, cb := ra[ia], rb[ib]
		da, db := unicode.IsDigit(ca), unicode.IsDigit(cb)
		if da && db {
			// Skip leading zeros while tracking run start.
			za, zb := ia, ib
			for za < len(ra) && ra[za] == '0' {
				za++
			}
			for zb < len(rb) && rb[zb] == '0' {
				zb++
			}
			ea, eb := za, zb
			for ea < len(ra) && unicode.IsDigit(ra[ea]) {
				ea++
			}
			for eb < len(rb) && unicode.IsDigit(rb[eb]) {
				eb++
			}
			la, lb := ea-za, eb-zb
			if la != lb {
				return la < lb
			}
			for k := 0; k < la; k++ {
				if ra[za+k] != rb[zb+k] {
					return ra[za+k] < rb[zb+k]
				}
			}
			// Equal numeric value: compare total length (fewer leading zeros first).
			if (ea - ia) != (eb - ib) {
				return (ea - ia) < (eb - ib)
			}
			ia, ib = ea, eb
			continue
		}
		la := unicode.ToLower(ca)
		lb := unicode.ToLower(cb)
		if la != lb {
			return la < lb
		}
		ia++
		ib++
	}
	return len(ra) < len(rb)
}
