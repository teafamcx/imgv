// Generated with AI assistance (Gemini Helium (Medium)).
package media

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Item describes a single image inside a directory or archive.
type Item struct {
	Name        string
	FullPath    string // For folder items: OS path. For archive items: archivePath + "::" + entryName
	EntryName   string // For archive items: zip entry name
	Size        int64
	ModTime     time.Time
	IsArchive   bool
	ArchivePath string
}

// Source manages the active image list (either a folder or a ZIP/CBZ archive).
type Source struct {
	mu          sync.RWMutex
	RootPath    string // Folder path or archive file path
	ArchivePath string // Non-empty when browsing ZIP/CBZ
	zipReader   *zip.ReadCloser
	zipEntries  map[string]*zip.File
	Items       []Item
	SortBy      string
	SortDesc    bool
}

// Close releases any open archive reader.
func (s *Source) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.zipReader != nil {
		_ = s.zipReader.Close()
		s.zipReader = nil
		s.zipEntries = nil
	}
}

// IsArchive reports whether the current source is a ZIP/CBZ archive.
func (s *Source) IsArchive() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.ArchivePath != ""
}

// Count returns the number of items.
func (s *Source) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.Items)
}

// Get returns the item at idx safely.
func (s *Source) Get(idx int) (Item, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if idx < 0 || idx >= len(s.Items) {
		return Item{}, false
	}
	return s.Items[idx], true
}

// OpenPath opens a file (image or archive) or directory and returns the initial index.
func (s *Source) OpenPath(target string, sortBy string, sortDesc bool) (int, error) {
	abs, err := filepath.Abs(target)
	if err != nil {
		return 0, err
	}
	st, err := os.Stat(abs)
	if err != nil {
		return 0, err
	}

	if st.IsDir() {
		if err := s.openDir(abs, sortBy, sortDesc); err != nil {
			return 0, err
		}
		return 0, nil
	}

	if IsArchiveFile(abs) {
		if err := s.openArchive(abs, sortBy, sortDesc); err != nil {
			return 0, err
		}
		return 0, nil
	}

	// Single image file: open its parent folder and focus that file.
	dir := filepath.Dir(abs)
	if err := s.openDir(dir, sortBy, sortDesc); err != nil {
		return 0, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	lowerTarget := strings.ToLower(abs)
	for i, it := range s.Items {
		if strings.ToLower(it.FullPath) == lowerTarget {
			return i, nil
		}
	}
	return 0, nil
}

func (s *Source) openDir(dir string, sortBy string, sortDesc bool) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	items := make([]Item, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !IsImageFile(name) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		items = append(items, Item{
			Name:     name,
			FullPath: filepath.Join(dir, name),
			Size:     info.Size(),
			ModTime:  info.ModTime(),
		})
	}
	sortItems(items, sortBy, sortDesc)

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.zipReader != nil {
		_ = s.zipReader.Close()
		s.zipReader = nil
		s.zipEntries = nil
	}
	s.RootPath = dir
	s.ArchivePath = ""
	s.Items = items
	s.SortBy = sortBy
	s.SortDesc = sortDesc
	return nil
}

func (s *Source) openArchive(archivePath string, sortBy string, sortDesc bool) error {
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return fmt.Errorf("書庫を開けません: %w", err)
	}
	items := make([]Item, 0, len(zr.File))
	entryMap := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if !IsImageFile(f.Name) {
			continue
		}
		entryMap[f.Name] = f
		items = append(items, Item{
			Name:        filepath.Base(f.Name),
			FullPath:    archivePath + "::" + f.Name,
			EntryName:   f.Name,
			Size:        int64(f.UncompressedSize64),
			ModTime:     f.Modified,
			IsArchive:   true,
			ArchivePath: archivePath,
		})
	}
	sortItems(items, sortBy, sortDesc)

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.zipReader != nil {
		_ = s.zipReader.Close()
	}
	s.RootPath = archivePath
	s.ArchivePath = archivePath
	s.zipReader = zr
	s.zipEntries = entryMap
	s.Items = items
	s.SortBy = sortBy
	s.SortDesc = sortDesc
	return nil
}

// Resort re-sorts the current list and returns the new index of currentPath.
func (s *Source) Resort(sortBy string, sortDesc bool, currentPath string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.SortBy = sortBy
	s.SortDesc = sortDesc
	sortItems(s.Items, sortBy, sortDesc)
	for i, it := range s.Items {
		if it.FullPath == currentPath {
			return i
		}
	}
	return 0
}

// ReadBytes returns the raw file bytes for an item (from disk or ZIP on demand).
func (s *Source) ReadBytes(it Item) ([]byte, error) {
	if !it.IsArchive {
		return os.ReadFile(it.FullPath)
	}
	s.mu.RLock()
	if s.zipEntries == nil || s.ArchivePath != it.ArchivePath {
		s.mu.RUnlock()
		return nil, fmt.Errorf("書庫が閉じられています")
	}
	f, ok := s.zipEntries[it.EntryName]
	s.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("書庫内エントリが見つかりません: %s", it.EntryName)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

// Refresh reloads the current directory/archive and tries to keep currentPath selected.
func (s *Source) Refresh(currentPath string) (int, error) {
	s.mu.RLock()
	root := s.RootPath
	isArch := s.ArchivePath != ""
	sortBy := s.SortBy
	sortDesc := s.SortDesc
	s.mu.RUnlock()
	if root == "" {
		return 0, nil
	}
	if isArch {
		if err := s.openArchive(root, sortBy, sortDesc); err != nil {
			return 0, err
		}
	} else {
		if err := s.openDir(root, sortBy, sortDesc); err != nil {
			return 0, err
		}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for i, it := range s.Items {
		if it.FullPath == currentPath {
			return i, nil
		}
	}
	return 0, nil
}

func sortItems(items []Item, sortBy string, desc bool) {
	sort.SliceStable(items, func(i, j int) bool {
		var less bool
		switch sortBy {
		case "mtime":
			if !items[i].ModTime.Equal(items[j].ModTime) {
				less = items[i].ModTime.Before(items[j].ModTime)
			} else {
				less = NaturalLess(items[i].Name, items[j].Name)
			}
		case "size":
			if items[i].Size != items[j].Size {
				less = items[i].Size < items[j].Size
			} else {
				less = NaturalLess(items[i].Name, items[j].Name)
			}
		default:
			keyI := items[i].Name
			keyJ := items[j].Name
			if items[i].IsArchive {
				keyI = items[i].EntryName
				keyJ = items[j].EntryName
			}
			less = NaturalLess(keyI, keyJ)
		}
		if desc {
			return !less
		}
		return less
	})
}
