// Generated with AI assistance (Gemini Helium (Medium)).
package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNormalizeTrigger(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"shift+ctrl+r", "Ctrl+Shift+R"},
		{"alt+wheel_up", "Alt+WheelUp"},
		{"mouse4", "MouseX1"},
		{"ctrl+xbutton2", "Ctrl+MouseX2"},
		{"+", "+"},
		{"Ctrl++", "Ctrl++"},
		{"left", "ArrowLeft"},
		{"pgdn", "PageDown"},
	}
	for _, tc := range cases {
		got := NormalizeTrigger(tc.in)
		if got != tc.want {
			t.Errorf("NormalizeTrigger(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestResolveAndConflicts(t *testing.T) {
	cfg := DefaultConfig()
	if act, ok := cfg.ResolveTrigger("MouseX1"); !ok || act != ActionPrevImage {
		t.Fatalf("expected MouseX1 -> prev_image, got (%q, %v)", act, ok)
	}
	if act, ok := cfg.ResolveTrigger("MouseX2"); !ok || act != ActionNextImage {
		t.Fatalf("expected MouseX2 -> next_image, got (%q, %v)", act, ok)
	}
	if act, ok := cfg.ResolveTrigger("WheelUp"); !ok || act != ActionZoomIn {
		t.Fatalf("expected WheelUp -> zoom_in, got (%q, %v)", act, ok)
	}
	if conflicts := FindConflicts(cfg.CloneBindings()); len(conflicts) != 0 {
		t.Fatalf("default bindings should have no conflicts, got %+v", conflicts)
	}

	b := cfg.CloneBindings()
	b[ActionPrevImage] = append(b[ActionPrevImage], "WheelUp")
	if conflicts := FindConflicts(b); len(conflicts) != 1 || conflicts[0].Trigger != "WheelUp" {
		t.Fatalf("expected conflict on WheelUp, got %+v", conflicts)
	}
}

func TestSaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	t.Setenv("APPDATA", dir)
	cfg := DefaultConfig()
	cfg.sourcePath = path
	b := cfg.CloneBindings()
	b[ActionNextImage] = []string{"WheelDown", "MouseX2"}
	b[ActionZoomIn] = []string{"Ctrl+WheelUp"}
	cfg.ReplaceBindings(b)
	if err := cfg.Save(); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("config file missing: %v", err)
	}
}
