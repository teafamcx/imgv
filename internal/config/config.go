// Generated with AI assistance (Gemini Helium (Medium)).
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// Config holds user-configurable settings persisted as config.json.
type Config struct {
	mu sync.RWMutex `json:"-"`

	SortBy         string              `json:"sort_by"`         // name | mtime | size
	SortDesc       bool                `json:"sort_desc"`       // true for descending
	ShowFilmstrip  bool                `json:"show_filmstrip"`  // bottom thumbnail strip
	ShowInfo       bool                `json:"show_info"`       // right EXIF/meta panel
	ShowCheckerBG  bool                `json:"show_checker_bg"` // transparency checkerboard
	ShowStatusBar  bool                `json:"show_status_bar"` // bottom-left overlay info
	ZoomStep       float64             `json:"zoom_step"`       // multiplier per zoom step
	SmoothScaling  bool                `json:"smooth_scaling"`  // linear vs nearest neighbor
	ConfirmDelete  bool                `json:"confirm_delete"`  // confirm before moving to trash
	Bindings       map[Action][]string `json:"bindings"`        // action -> normalized trigger strings
	reverseLookup  map[string]Action   `json:"-"`
	sourcePath     string              `json:"-"`
}

// DefaultConfig returns a fresh Config with sensible defaults.
func DefaultConfig() *Config {
	c := &Config{
		SortBy:        "name",
		SortDesc:      false,
		ShowFilmstrip: true,
		ShowInfo:      false,
		ShowCheckerBG: true,
		ShowStatusBar: true,
		ZoomStep:      1.2,
		SmoothScaling: true,
		ConfirmDelete: true,
		Bindings:      DefaultBindings(),
	}
	c.rebuildLookupLocked()
	return c
}

// ResolvePath chooses config.json next to the executable if it exists (portable mode),
// otherwise %APPDATA%\imgv\config.json.
func ResolvePath() string {
	if exe, err := os.Executable(); err == nil {
		portable := filepath.Join(filepath.Dir(exe), "config.json")
		if _, err := os.Stat(portable); err == nil {
			return portable
		}
	}
	if appData := os.Getenv("APPDATA"); appData != "" {
		return filepath.Join(appData, "imgv", "config.json")
	}
	if exe, err := os.Executable(); err == nil {
		return filepath.Join(filepath.Dir(exe), "config.json")
	}
	return "config.json"
}

// Load reads configuration from disk, merging missing keys with defaults.
func Load() *Config {
	path := ResolvePath()
	cfg := DefaultConfig()
	cfg.sourcePath = path

	data, err := os.ReadFile(path)
	if err != nil {
		return cfg
	}

	var raw Config
	if err := json.Unmarshal(data, &raw); err != nil {
		return cfg
	}

	if raw.SortBy == "name" || raw.SortBy == "mtime" || raw.SortBy == "size" {
		cfg.SortBy = raw.SortBy
	}
	cfg.SortDesc = raw.SortDesc
	cfg.ShowFilmstrip = raw.ShowFilmstrip
	cfg.ShowInfo = raw.ShowInfo
	cfg.ShowCheckerBG = raw.ShowCheckerBG
	cfg.ShowStatusBar = raw.ShowStatusBar
	if raw.ZoomStep >= 1.05 && raw.ZoomStep <= 3.0 {
		cfg.ZoomStep = raw.ZoomStep
	}
	cfg.SmoothScaling = raw.SmoothScaling
	cfg.ConfirmDelete = raw.ConfirmDelete

	// Merge user bindings while keeping defaults for newly added actions.
	if raw.Bindings != nil {
		for act, triggers := range raw.Bindings {
			if !IsValidAction(act) {
				continue
			}
			norm := make([]string, 0, len(triggers))
			seen := make(map[string]bool)
			for _, t := range triggers {
				nt := NormalizeTrigger(t)
				if nt == "" || seen[nt] {
					continue
				}
				seen[nt] = true
				norm = append(norm, nt)
			}
			cfg.Bindings[act] = norm
		}
	}

	cfg.rebuildLookupLocked()
	return cfg
}

// Path returns the file path used to load/save this config.
func (c *Config) Path() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.sourcePath != "" {
		return c.sourcePath
	}
	return ResolvePath()
}

// Save writes the configuration to disk atomically enough for desktop use.
func (c *Config) Save() error {
	c.mu.RLock()
	path := c.sourcePath
	if path == "" {
		path = ResolvePath()
	}
	data, err := json.MarshalIndent(c, "", "  ")
	c.mu.RUnlock()
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return os.WriteFile(path, data, 0o644)
	}
	return nil
}

// CloneBindings returns a deep copy of the current key/mouse bindings.
func (c *Config) CloneBindings() map[Action][]string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make(map[Action][]string, len(c.Bindings))
	for k, v := range c.Bindings {
		cp := make([]string, len(v))
		copy(cp, v)
		out[k] = cp
	}
	return out
}

// ReplaceBindings replaces all bindings and rebuilds the reverse lookup table.
func (c *Config) ReplaceBindings(b map[Action][]string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Bindings = make(map[Action][]string, len(AllActions))
	for _, info := range AllActions {
		list := b[info.ID]
		norm := make([]string, 0, len(list))
		seen := make(map[string]bool)
		for _, t := range list {
			nt := NormalizeTrigger(t)
			if nt == "" || seen[nt] {
				continue
			}
			seen[nt] = true
			norm = append(norm, nt)
		}
		c.Bindings[info.ID] = norm
	}
	c.rebuildLookupLocked()
}

// ResolveTrigger returns the Action bound to a trigger string (e.g. "Ctrl+WheelUp", "MouseX1").
func (c *Config) ResolveTrigger(trigger string) (Action, bool) {
	nt := NormalizeTrigger(trigger)
	if nt == "" {
		return "", false
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	act, ok := c.reverseLookup[nt]
	return act, ok
}

// BindingsFor returns a copy of the triggers bound to the given action.
func (c *Config) BindingsFor(act Action) []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	list := c.Bindings[act]
	out := make([]string, len(list))
	copy(out, list)
	return out
}

func (c *Config) rebuildLookupLocked() {
	c.reverseLookup = make(map[string]Action, len(c.Bindings)*2)
	for _, info := range AllActions {
		for _, t := range c.Bindings[info.ID] {
			nt := NormalizeTrigger(t)
			if nt == "" {
				continue
			}
			if _, exists := c.reverseLookup[nt]; !exists {
				c.reverseLookup[nt] = info.ID
			}
		}
	}
}
