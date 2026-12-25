// Generated with AI assistance (Gemini Helium (Medium)).
package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"imgv/internal/config"
)

func TestConfigNormalizeAndAliases(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"alt+shift+ctrl+e", "Ctrl+Shift+Alt+E"},
		{"mouse4", "MouseX1"},
		{"xbutton1", "MouseX1"},
		{"mouse5", "MouseX2"},
		{"xbutton2", "MouseX2"},
		{"mbutton", "MouseMiddle"},
		{"ctrl+wheel_up", "Ctrl+WheelUp"},
		{"shift+wheeldown", "Shift+WheelDown"},
		{"esc", "Escape"},
		{"del", "Delete"},
		{"pgup", "PageUp"},
		{"spacebar", "Space"},
		{"+", "+"},
		{"Ctrl++", "Ctrl++"},
	}
	for _, tc := range cases {
		if got := config.NormalizeTrigger(tc.in); got != tc.want {
			t.Errorf("NormalizeTrigger(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestConfigFormatVKTrigger(t *testing.T) {
	// Standalone modifier keys must be ignored.
	for _, vk := range []int{0x10, 0x11, 0x12, 0xA0, 0xA2, 0xA4, 0x5B} {
		if got := config.FormatVKTrigger(vk, true, false, false); got != "" {
			t.Errorf("modifier VK 0x%X should return empty, got %q", vk, got)
		}
	}
	if got := config.FormatVKTrigger(0x45, false, false, false); got != "E" {
		t.Fatalf("VK 'E' got %q, want 'E'", got)
	}
	if got := config.FormatVKTrigger(0x25, true, true, false); got != "Ctrl+Shift+ArrowLeft" {
		t.Fatalf("VK Left+Ctrl+Shift got %q", got)
	}
	if got := config.FormatVKTrigger(0x71, false, false, false); got != "F2" {
		t.Fatalf("VK F2 got %q", got)
	}
	if got := config.FormatVKTrigger(0xBC, true, false, false); got != "Ctrl+," {
		t.Fatalf("VK Comma+Ctrl got %q", got)
	}
}

func TestConfigDisplayAndDefaultEditorBinding(t *testing.T) {
	if got := config.FormatTriggerDisplay("MouseX1"); !strings.Contains(got, "マウス4") {
		t.Fatalf("unexpected display for MouseX1: %q", got)
	}
	if got := config.FormatTriggerDisplay("Ctrl+WheelUp"); !strings.Contains(got, "ホイール上") {
		t.Fatalf("unexpected display for Ctrl+WheelUp: %q", got)
	}
	if got := config.FormatTriggersList(nil); got != "(未設定)" {
		t.Fatalf("unexpected empty list display: %q", got)
	}

	cfg := config.DefaultConfig()
	if act, ok := cfg.ResolveTrigger("E"); !ok || act != config.ActionOpenEditor {
		t.Fatalf("expected E -> open_editor, got (%q, %v)", act, ok)
	}
	if conflicts := config.FindConflicts(cfg.CloneBindings()); len(conflicts) != 0 {
		t.Fatalf("default bindings have conflicts: %+v", conflicts)
	}
}

func TestConfigReplaceAndCorruptFallback(t *testing.T) {
	cfg := config.DefaultConfig()
	b := cfg.CloneBindings()
	b[config.ActionNextImage] = []string{"mouse5", "MouseX2", "Ctrl+WheelDown", "ctrl+wheel_down"}
	cfg.ReplaceBindings(b)
	got := cfg.BindingsFor(config.ActionNextImage)
	if len(got) != 2 {
		t.Fatalf("expected deduplicated 2 bindings, got %v", got)
	}
	if act, ok := cfg.ResolveTrigger("Ctrl+WheelDown"); !ok || act != config.ActionNextImage {
		t.Fatalf("expected Ctrl+WheelDown -> next_image, got (%q, %v)", act, ok)
	}

	// Corrupt config.json should safely fall back to defaults.
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	cfgDir := filepath.Join(dir, "imgv")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfgDir, "config.json"), []byte("{corrupt json"), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded := config.Load()
	if act, ok := loaded.ResolveTrigger("MouseX1"); !ok || act != config.ActionPrevImage {
		t.Fatalf("corrupt fallback failed: (%q, %v)", act, ok)
	}
}
