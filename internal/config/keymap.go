// Generated with AI assistance (Gemini Helium (Medium)).
package config

import (
	"fmt"
	"strings"
)

// Action identifies a bindable command in imgv.
type Action string

const (
	ActionPrevImage        Action = "prev_image"
	ActionNextImage        Action = "next_image"
	ActionFirstImage       Action = "first_image"
	ActionLastImage        Action = "last_image"
	ActionZoomIn           Action = "zoom_in"
	ActionZoomOut          Action = "zoom_out"
	ActionFit              Action = "fit"
	ActionFitWidth         Action = "fit_width"
	ActionFitHeight        Action = "fit_height"
	ActionFitCover         Action = "fit_cover"
	ActionFitNoUpscale     Action = "fit_no_upscale"
	ActionActualSize       Action = "actual_size"
	ActionRotateCW         Action = "rotate_cw"
	ActionRotateCCW        Action = "rotate_ccw"
	ActionFlipH            Action = "flip_h"
	ActionFlipV            Action = "flip_v"
	ActionToggleBG         Action = "toggle_bg"
	ActionToggleSmooth     Action = "toggle_smooth"
	ActionToggleFullscreen Action = "toggle_fullscreen"
	ActionToggleFilmstrip  Action = "toggle_filmstrip"
	ActionToggleGrid       Action = "toggle_grid"
	ActionToggleInfo       Action = "toggle_info"
	ActionRename           Action = "rename"
	ActionTrash            Action = "trash"
	ActionCopyTo           Action = "copy_to"
	ActionMoveTo           Action = "move_to"
	ActionCopyImage        Action = "copy_image"
	ActionCopyPath         Action = "copy_path"
	ActionOpenExplorer     Action = "open_explorer"
	ActionOpenEditor       Action = "open_editor"
	ActionOpenFile         Action = "open_file"
	ActionOpenFolder       Action = "open_folder"
	ActionOpenSettings     Action = "open_settings"
	ActionCloseOverlay     Action = "close_overlay"
)

// ActionInfo describes a bindable action for display in the settings UI.
type ActionInfo struct {
	ID       Action
	Category string
	Label    string
}

// AllActions lists every bindable action in display order.
var AllActions = []ActionInfo{
	{ActionPrevImage, "ナビゲーション", "前の画像"},
	{ActionNextImage, "ナビゲーション", "次の画像"},
	{ActionFirstImage, "ナビゲーション", "最初の画像"},
	{ActionLastImage, "ナビゲーション", "最後の画像"},

	{ActionZoomIn, "表示", "ズームイン"},
	{ActionZoomOut, "表示", "ズームアウト"},
	{ActionFit, "表示", "描画領域全体にフィット"},
	{ActionFitWidth, "表示", "描画領域の幅にフィット"},
	{ActionFitHeight, "表示", "描画領域の高さにフィット"},
	{ActionFitCover, "表示", "描画領域を埋める (カバー)"},
	{ActionFitNoUpscale, "表示", "縮小のみフィット (等倍上限)"},
	{ActionActualSize, "表示", "実寸 (100%)"},
	{ActionRotateCW, "表示", "右に90°回転"},
	{ActionRotateCCW, "表示", "左に90°回転"},
	{ActionFlipH, "表示", "水平反転"},
	{ActionFlipV, "表示", "垂直反転"},
	{ActionToggleBG, "表示", "透過チェッカーボード切替"},
	{ActionToggleSmooth, "表示", "補間方式切替 (滑らか/ニアレスト)"},
	{ActionToggleFullscreen, "表示", "全画面表示切替"},

	{ActionToggleFilmstrip, "UI", "フィルムストリップ表示切替"},
	{ActionToggleGrid, "UI", "サムネイルグリッド一覧切替"},
	{ActionToggleInfo, "UI", "メタデータ・EXIFパネル切替"},
	{ActionCloseOverlay, "UI", "オーバーレイ/全画面を閉じる"},

	{ActionRename, "ファイル操作", "リネーム"},
	{ActionTrash, "ファイル操作", "ゴミ箱へ移動"},
	{ActionCopyTo, "ファイル操作", "別フォルダへコピー"},
	{ActionMoveTo, "ファイル操作", "別フォルダへ移動"},
	{ActionCopyImage, "ファイル操作", "画像をクリップボードへコピー"},
	{ActionCopyPath, "ファイル操作", "ファイルパスをコピー"},
	{ActionOpenExplorer, "ファイル操作", "エクスプローラーで表示"},
	{ActionOpenEditor, "ファイル操作", "トリミング・リサイズ・変換 (imgv-edit)"},

	{ActionOpenFile, "アプリ", "ファイルを開く"},
	{ActionOpenFolder, "アプリ", "フォルダを開く"},
	{ActionOpenSettings, "アプリ", "キー・マウス割り当て設定"},
}

var validActionsMap = func() map[Action]ActionInfo {
	m := make(map[Action]ActionInfo, len(AllActions))
	for _, a := range AllActions {
		m[a.ID] = a
	}
	return m
}()

// IsValidAction reports whether act is a known action ID.
func IsValidAction(act Action) bool {
	_, ok := validActionsMap[act]
	return ok
}

// GetActionInfo returns metadata for the given action ID.
func GetActionInfo(act Action) (ActionInfo, bool) {
	info, ok := validActionsMap[act]
	return info, ok
}

// DefaultBindings returns the default key and mouse bindings.
func DefaultBindings() map[Action][]string {
	return map[Action][]string{
		ActionPrevImage:        {"ArrowLeft", "A", "PageUp", "MouseX1"},
		ActionNextImage:        {"ArrowRight", "D", "PageDown", "Space", "MouseX2"},
		ActionFirstImage:       {"Home"},
		ActionLastImage:        {"End"},
		ActionZoomIn:           {"+", "WheelUp"},
		ActionZoomOut:          {"-", "WheelDown"},
		ActionFit:              {"0"},
		ActionFitWidth:         {},
		ActionFitHeight:        {},
		ActionFitCover:         {},
		ActionFitNoUpscale:     {},
		ActionActualSize:       {"1"},
		ActionRotateCW:         {"R"},
		ActionRotateCCW:        {"Shift+R"},
		ActionFlipH:            {"H"},
		ActionFlipV:            {"V"},
		ActionToggleBG:         {"B"},
		ActionToggleSmooth:     {"S"},
		ActionToggleFullscreen: {"F", "F11"},
		ActionToggleFilmstrip:  {"T"},
		ActionToggleGrid:       {"G"},
		ActionToggleInfo:       {"I"},
		ActionRename:           {"F2"},
		ActionTrash:            {"Delete"},
		ActionCopyTo:           {"C"},
		ActionMoveTo:           {"M"},
		ActionCopyImage:        {"Ctrl+C"},
		ActionCopyPath:         {"Ctrl+Shift+C"},
		ActionOpenExplorer:     {"Ctrl+E"},
		ActionOpenEditor:       {"E"},
		ActionOpenFile:         {"Ctrl+O"},
		ActionOpenFolder:       {"Ctrl+Shift+O"},
		ActionOpenSettings:     {"Ctrl+,"},
		ActionCloseOverlay:     {"Escape"},
	}
}

// NormalizeTrigger canonicalizes modifier ordering ("Ctrl+Shift+Alt+<Key>") and aliases.
func NormalizeTrigger(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	// Handle standalone "+" key and "Ctrl++" style safely.
	if s == "+" {
		return "+"
	}
	hasTrailingPlus := false
	if strings.HasSuffix(s, "++") {
		hasTrailingPlus = true
		s = s[:len(s)-2]
	}

	parts := strings.Split(s, "+")
	var ctrl, shift, alt bool
	var key string
	for i, p := range parts {
		tok := strings.TrimSpace(p)
		if tok == "" {
			continue
		}
		lower := strings.ToLower(tok)
		isLast := i == len(parts)-1 && !hasTrailingPlus
		if !isLast {
			switch lower {
			case "ctrl", "control":
				ctrl = true
				continue
			case "shift":
				shift = true
				continue
			case "alt", "menu":
				alt = true
				continue
			}
		}
		key = normalizeKeyName(tok)
	}
	if hasTrailingPlus {
		key = "+"
	}
	if key == "" {
		return ""
	}

	var b strings.Builder
	if ctrl {
		b.WriteString("Ctrl+")
	}
	if shift {
		b.WriteString("Shift+")
	}
	if alt {
		b.WriteString("Alt+")
	}
	b.WriteString(key)
	return b.String()
}

func normalizeKeyName(tok string) string {
	lower := strings.ToLower(tok)
	switch lower {
	case "left", "arrowleft":
		return "ArrowLeft"
	case "right", "arrowright":
		return "ArrowRight"
	case "up", "arrowup":
		return "ArrowUp"
	case "down", "arrowdown":
		return "ArrowDown"
	case "pgup", "pageup", "prior":
		return "PageUp"
	case "pgdn", "pagedown", "next":
		return "PageDown"
	case "esc", "escape":
		return "Escape"
	case "del", "delete":
		return "Delete"
	case "ins", "insert":
		return "Insert"
	case "space", "spacebar":
		return "Space"
	case "enter", "return":
		return "Enter"
	case "backspace", "back":
		return "Backspace"
	case "tab":
		return "Tab"
	case "home":
		return "Home"
	case "end":
		return "End"
	case "plus", "oem_plus", "add":
		return "+"
	case "minus", "oem_minus", "subtract":
		return "-"
	case "comma", "oem_comma":
		return ","
	case "period", "oem_period":
		return "."
	case "slash", "oem_2":
		return "/"
	case "multiply":
		return "*"
	case "divide":
		return "/"
	case "wheelup", "wheel_up":
		return "WheelUp"
	case "wheeldown", "wheel_down":
		return "WheelDown"
	case "mousex1", "xbutton1", "mouse4":
		return "MouseX1"
	case "mousex2", "xbutton2", "mouse5":
		return "MouseX2"
	case "mousemiddle", "mbutton", "mouse3":
		return "MouseMiddle"
	}
	if len(tok) == 1 {
		return strings.ToUpper(tok)
	}
	if strings.HasPrefix(lower, "f") && len(tok) <= 3 {
		return strings.ToUpper(tok)
	}
	if strings.HasPrefix(lower, "numpad") {
		return "Numpad" + tok[6:]
	}
	return tok
}

// Conflict describes a trigger bound to more than one action.
type Conflict struct {
	Trigger string
	Actions []Action
}

// FindConflicts detects triggers assigned to multiple actions.
func FindConflicts(bindings map[Action][]string) []Conflict {
	owners := make(map[string][]Action)
	for _, info := range AllActions {
		seen := make(map[string]bool)
		for _, raw := range bindings[info.ID] {
			nt := NormalizeTrigger(raw)
			if nt == "" || seen[nt] {
				continue
			}
			seen[nt] = true
			owners[nt] = append(owners[nt], info.ID)
		}
	}
	var out []Conflict
	for trig, acts := range owners {
		if len(acts) > 1 {
			out = append(out, Conflict{Trigger: trig, Actions: acts})
		}
	}
	return out
}

// FormatTriggerDisplay returns a human-readable Japanese-friendly label for a trigger.
func FormatTriggerDisplay(trigger string) string {
	s := NormalizeTrigger(trigger)
	if s == "" {
		return "(未設定)"
	}
	replacer := strings.NewReplacer(
		"MouseX1", "マウス4 (戻る)",
		"MouseX2", "マウス5 (進む)",
		"MouseMiddle", "マウス中ボタン",
		"WheelUp", "ホイール上",
		"WheelDown", "ホイール下",
		"ArrowLeft", "←",
		"ArrowRight", "→",
		"ArrowUp", "↑",
		"ArrowDown", "↓",
	)
	return replacer.Replace(s)
}

// FormatTriggersList joins multiple triggers for display.
func FormatTriggersList(triggers []string) string {
	if len(triggers) == 0 {
		return "(未設定)"
	}
	parts := make([]string, 0, len(triggers))
	for _, t := range triggers {
		parts = append(parts, FormatTriggerDisplay(t))
	}
	return strings.Join(parts, " / ")
}

// FormatVKTrigger converts a Win32 virtual key + modifier state into a normalized trigger.
func FormatVKTrigger(vk int, ctrl, shift, alt bool) string {
	// Ignore standalone modifier keys.
	switch vk {
	case 0x10, 0x11, 0x12, 0xA0, 0xA1, 0xA2, 0xA3, 0xA4, 0xA5, 0x5B, 0x5C:
		return ""
	}
	key := vkToKeyName(vk)
	if key == "" {
		return ""
	}
	var parts []string
	if ctrl {
		parts = append(parts, "Ctrl")
	}
	if shift {
		parts = append(parts, "Shift")
	}
	if alt {
		parts = append(parts, "Alt")
	}
	parts = append(parts, key)
	return NormalizeTrigger(strings.Join(parts, "+"))
}

func vkToKeyName(vk int) string {
	switch vk {
	case 0x08:
		return "Backspace"
	case 0x09:
		return "Tab"
	case 0x0D:
		return "Enter"
	case 0x1B:
		return "Escape"
	case 0x20:
		return "Space"
	case 0x21:
		return "PageUp"
	case 0x22:
		return "PageDown"
	case 0x23:
		return "End"
	case 0x24:
		return "Home"
	case 0x25:
		return "ArrowLeft"
	case 0x26:
		return "ArrowUp"
	case 0x27:
		return "ArrowRight"
	case 0x28:
		return "ArrowDown"
	case 0x2D:
		return "Insert"
	case 0x2E:
		return "Delete"
	case 0x6A:
		return "*"
	case 0x6B, 0xBB:
		return "+"
	case 0x6D, 0xBD:
		return "-"
	case 0x6F, 0xBF:
		return "/"
	case 0xBC:
		return ","
	case 0xBE:
		return "."
	}
	if vk >= 0x30 && vk <= 0x39 {
		return string(rune(vk))
	}
	if vk >= 0x41 && vk <= 0x5A {
		return string(rune(vk))
	}
	if vk >= 0x70 && vk <= 0x87 {
		return fmt.Sprintf("F%d", vk-0x6F)
	}
	if vk >= 0x60 && vk <= 0x69 {
		return fmt.Sprintf("Numpad%d", vk-0x60)
	}
	return ""
}
