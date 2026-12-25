// Generated with AI assistance (Gemini Helium (Medium)).
package media

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestNaturalLess(t *testing.T) {
	if !NaturalLess("img2.png", "img10.png") {
		t.Fatal("expected img2.png < img10.png")
	}
	if NaturalLess("img10.png", "img2.png") {
		t.Fatal("expected img10.png > img2.png")
	}
	if !NaturalLess("a1b.jpg", "a2a.jpg") {
		t.Fatal("expected a1b.jpg < a2a.jpg")
	}
}

func TestOpenArchiveOnDemand(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "test.cbz")

	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for _, name := range []string{"page10.png", "page2.png", "notes.txt"} {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte("data:" + name))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()

	var src Source
	defer src.Close()
	if _, err := src.OpenPath(zipPath, "name", false); err != nil {
		t.Fatal(err)
	}
	if !src.IsArchive() {
		t.Fatal("expected IsArchive() = true")
	}
	if src.Count() != 2 {
		t.Fatalf("expected 2 images, got %d", src.Count())
	}
	first, _ := src.Get(0)
	if first.Name != "page2.png" {
		t.Fatalf("expected natural sort first page2.png, got %s", first.Name)
	}
	raw, err := src.ReadBytes(first)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "data:page2.png" {
		t.Fatalf("unexpected bytes: %q", string(raw))
	}
}

func TestLRUCacheEviction(t *testing.T) {
	var evicted []string
	c := NewLRUCache[string, int](2, func(k string, v int) {
		evicted = append(evicted, k)
	})
	c.Put("a", 1)
	c.Put("b", 2)
	c.Get("a") // promote a
	c.Put("c", 3)
	if len(evicted) != 1 || evicted[0] != "b" {
		t.Fatalf("expected b evicted, got %v", evicted)
	}
}
