// Generated with AI assistance (Gemini Helium (Medium)).
package tests

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
	"time"

	"imgv/internal/media"
)

func TestMediaFormatsAndNaturalSort(t *testing.T) {
	valid := []string{"a.jpg", "B.JPEG", "c.png", "d.bmp", "e.gif", "f.tif", "g.TIFF", "h.ico", "i.webp", "j.AVIF"}
	for _, f := range valid {
		if !media.IsImageFile(f) {
			t.Errorf("expected IsImageFile(%q) = true", f)
		}
	}
	invalid := []string{"notes.txt", "archive.zip", "movie.mp4", "noext"}
	for _, f := range invalid {
		if media.IsImageFile(f) {
			t.Errorf("expected IsImageFile(%q) = false", f)
		}
	}
	if !media.IsArchiveFile("book.cbz") || !media.IsArchiveFile("pics.ZIP") || media.IsArchiveFile("pics.rar") {
		t.Fatal("IsArchiveFile mismatch")
	}
	if media.FormatName("x.webp") != "WebP" || media.FormatName("x.avif") != "AVIF" {
		t.Fatal("FormatName mismatch")
	}
	if !media.NaturalLess("img2.png", "img10.png") {
		t.Fatal("NaturalLess failed for img2 vs img10")
	}
	if !media.NaturalLess("img1.png", "img01.png") {
		t.Fatal("NaturalLess should order fewer leading zeros first")
	}
}

func TestMediaSourceFolderResortAndRefresh(t *testing.T) {
	dir := t.TempDir()
	f1 := createTestPNG(t, dir, "img10.png", 32, 32)
	f2 := createTestPNG(t, dir, "img2.png", 64, 64)
	_ = os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("ignore"), 0o644)

	now := time.Now()
	_ = os.Chtimes(f1, now.Add(-time.Hour), now.Add(-time.Hour))
	_ = os.Chtimes(f2, now, now)

	var src media.Source
	defer src.Close()
	idx, err := src.OpenPath(f1, "name", false)
	if err != nil {
		t.Fatal(err)
	}
	if src.Count() != 2 || idx != 1 {
		t.Fatalf("expected count=2 focus idx=1 (img10 after img2), got count=%d idx=%d", src.Count(), idx)
	}

	// Sort by mtime desc -> img2 first, img10 second
	newIdx := src.Resort("mtime", true, f1)
	if newIdx != 1 {
		t.Fatalf("expected img10 at idx=1 for mtime desc, got %d", newIdx)
	}
	// Sort by size desc -> larger image first
	_ = src.Resort("size", true, f1)
	it0, _ := src.Get(0)
	it1, _ := src.Get(1)
	if it0.Size < it1.Size {
		t.Fatalf("size desc sort failed: %d < %d", it0.Size, it1.Size)
	}

	// Add a new file and refresh
	f3 := createTestPNG(t, dir, "img3.png", 16, 16)
	_, err = src.Refresh(f3)
	if err != nil || src.Count() != 3 {
		t.Fatalf("Refresh failed: count=%d err=%v", src.Count(), err)
	}
}

func TestMediaSourceArchiveAndErrors(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "sample.cbz")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for _, n := range []string{"ch1/p10.jpg", "ch1/p2.jpg", "meta.xml"} {
		w, _ := zw.Create(n)
		_, _ = w.Write([]byte("payload:" + n))
	}
	_ = zw.Close()
	_ = f.Close()

	var src media.Source
	defer src.Close()
	if _, err := src.OpenPath(zipPath, "name", false); err != nil {
		t.Fatal(err)
	}
	if !src.IsArchive() || src.Count() != 2 {
		t.Fatalf("expected archive count=2, got isArch=%v count=%d", src.IsArchive(), src.Count())
	}
	first, _ := src.Get(0)
	if first.EntryName != "ch1/p2.jpg" {
		t.Fatalf("expected ch1/p2.jpg first, got %s", first.EntryName)
	}
	b, err := src.ReadBytes(first)
	if err != nil || string(b) != "payload:ch1/p2.jpg" {
		t.Fatalf("ReadBytes failed: %q err=%v", string(b), err)
	}

	// Corrupt archive error
	badZip := filepath.Join(dir, "bad.zip")
	_ = os.WriteFile(badZip, []byte("not a zip"), 0o644)
	if _, err := src.OpenPath(badZip, "name", false); err == nil {
		t.Fatal("expected error for corrupt archive")
	}
}

func TestMediaLRUCacheOperations(t *testing.T) {
	var evicted []string
	c := media.NewLRUCache[string, int](2, func(k string, _ int) {
		evicted = append(evicted, k)
	})
	c.Put("k1", 1)
	c.Put("k2", 2)
	if _, ok := c.Get("k1"); !ok {
		t.Fatal("expected k1 hit")
	}
	c.Put("k3", 3) // evicts k2
	if len(evicted) != 1 || evicted[0] != "k2" {
		t.Fatalf("expected k2 evicted, got %v", evicted)
	}
	c.Remove("k1")
	c.Clear()
	if len(evicted) != 3 {
		t.Fatalf("expected 3 total evictions, got %v", evicted)
	}
}

func TestMediaParseExifEndiannessAndInvalid(t *testing.T) {
	for _, be := range []bool{false, true} {
		jpg := buildFakeExifJPEG(be, 6, true)
		info := media.ParseExif(jpg)
		if info.Make != "TestMaker" || info.Model != "CamX1" {
			t.Fatalf("be=%v: unexpected camera %q / %q", be, info.Make, info.Model)
		}
		if info.FNumber != "f/2.8" || info.ExposureTime != "1/250s" || info.ISO != "400" || info.FocalLength != "50.0mm" {
			t.Fatalf("be=%v: unexpected exposure info %+v", be, info)
		}
		if info.LensModel != "50mm F1.8" || info.DateTime != "2026:12:26 02:00:00" || info.Orientation != 6 {
			t.Fatalf("be=%v: unexpected meta %+v", be, info)
		}
	}

	// Non-JPEG and truncated data should never panic.
	if info := media.ParseExif([]byte("PNG")); info.Make != "" {
		t.Fatalf("expected empty exif for non-JPEG")
	}
	if info := media.ParseExif([]byte{0xFF, 0xD8, 0xFF}); info.Make != "" {
		t.Fatalf("expected empty exif for truncated JPEG")
	}
}
