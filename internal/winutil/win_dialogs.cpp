// Generated with AI assistance (Gemini Helium (Medium)).
#ifndef UNICODE
#define UNICODE
#endif
#ifndef _UNICODE
#define _UNICODE
#endif
#define WIN32_LEAN_AND_MEAN
#define NOMINMAX

#include "win_dialogs.h"

#include <windows.h>
#include <windowsx.h>
#include <commdlg.h>
#include <commctrl.h>
#include <shellapi.h>
#include <shobjidl.h>
#include <stdlib.h>
#include <string.h>
#include <string>
#include <vector>

static std::wstring utf8_to_wide(const char* s) {
    if (!s || !*s) return L"";
    int n = MultiByteToWideChar(CP_UTF8, 0, s, -1, NULL, 0);
    if (n <= 0) return L"";
    std::wstring w(n - 1, 0);
    MultiByteToWideChar(CP_UTF8, 0, s, -1, &w[0], n);
    return w;
}

static char* wide_to_utf8_alloc(const wchar_t* w) {
    if (!w) return NULL;
    int n = WideCharToMultiByte(CP_UTF8, 0, w, -1, NULL, 0, NULL, NULL);
    if (n <= 0) return NULL;
    char* out = (char*)malloc(n);
    if (!out) return NULL;
    WideCharToMultiByte(CP_UTF8, 0, w, -1, out, n, NULL, NULL);
    return out;
}

extern "C" void imgv_dlg_free(char* ptr) {
    if (ptr) free(ptr);
}

extern "C" char* imgv_dlg_open_file(void* owner_hwnd) {
    wchar_t buf[MAX_PATH * 4] = {};
    OPENFILENAMEW ofn = {};
    ofn.lStructSize = sizeof(ofn);
    ofn.hwndOwner = (HWND)owner_hwnd;
    ofn.lpstrFilter =
        L"対応ファイル (画像・ZIP/CBZ)\0*.jpg;*.jpeg;*.jpe;*.png;*.bmp;*.dib;*.gif;*.tif;*.tiff;*.ico;*.webp;*.avif;*.zip;*.cbz\0"
        L"画像ファイル\0*.jpg;*.jpeg;*.jpe;*.png;*.bmp;*.dib;*.gif;*.tif;*.tiff;*.ico;*.webp;*.avif\0"
        L"書庫ファイル (ZIP/CBZ)\0*.zip;*.cbz\0"
        L"すべてのファイル\0*.*\0\0";
    ofn.lpstrFile = buf;
    ofn.nMaxFile = (DWORD)(sizeof(buf) / sizeof(buf[0]));
    ofn.Flags = OFN_FILEMUSTEXIST | OFN_PATHMUSTEXIST | OFN_HIDEREADONLY;
    if (!GetOpenFileNameW(&ofn)) return NULL;
    return wide_to_utf8_alloc(buf);
}

extern "C" char* imgv_dlg_open_folder(void* owner_hwnd, const char* title) {
    IFileOpenDialog* dlg = NULL;
    HRESULT hr = CoCreateInstance(CLSID_FileOpenDialog, NULL, CLSCTX_INPROC_SERVER, IID_PPV_ARGS(&dlg));
    if (FAILED(hr) || !dlg) return NULL;

    DWORD opts = 0;
    dlg->GetOptions(&opts);
    dlg->SetOptions(opts | FOS_PICKFOLDERS | FOS_FORCEFILESYSTEM | FOS_PATHMUSTEXIST);
    if (title && *title) {
        std::wstring wt = utf8_to_wide(title);
        dlg->SetTitle(wt.c_str());
    }

    char* result = NULL;
    if (SUCCEEDED(dlg->Show((HWND)owner_hwnd))) {
        IShellItem* item = NULL;
        if (SUCCEEDED(dlg->GetResult(&item)) && item) {
            PWSTR path = NULL;
            if (SUCCEEDED(item->GetDisplayName(SIGDN_FILESYSPATH, &path)) && path) {
                result = wide_to_utf8_alloc(path);
                CoTaskMemFree(path);
            }
            item->Release();
        }
    }
    dlg->Release();
    return result;
}

extern "C" int imgv_dlg_confirm(void* owner_hwnd, const char* title, const char* message) {
    std::wstring wt = utf8_to_wide(title);
    std::wstring wm = utf8_to_wide(message);
    return MessageBoxW((HWND)owner_hwnd, wm.c_str(), wt.c_str(), MB_YESNO | MB_ICONQUESTION) == IDYES ? 1 : 0;
}

extern "C" void imgv_dlg_info(void* owner_hwnd, const char* title, const char* message) {
    std::wstring wt = utf8_to_wide(title);
    std::wstring wm = utf8_to_wide(message);
    MessageBoxW((HWND)owner_hwnd, wm.c_str(), wt.c_str(), MB_OK | MB_ICONINFORMATION);
}

// ---------- Simple Win32 Text Input Dialog ----------
struct InputState {
    HWND edit;
    int  done;
    int  ok;
    std::wstring value;
};

static LRESULT CALLBACK InputWndProc(HWND hwnd, UINT msg, WPARAM wp, LPARAM lp) {
    InputState* st = (InputState*)GetWindowLongPtrW(hwnd, GWLP_USERDATA);
    switch (msg) {
    case WM_CREATE: {
        CREATESTRUCTW* cs = (CREATESTRUCTW*)lp;
        SetWindowLongPtrW(hwnd, GWLP_USERDATA, (LONG_PTR)cs->lpCreateParams);
        return 0;
    }
    case WM_COMMAND:
        if (!st) break;
        if (LOWORD(wp) == IDOK) {
            int len = GetWindowTextLengthW(st->edit);
            st->value.resize(len);
            if (len > 0) GetWindowTextW(st->edit, &st->value[0], len + 1);
            st->ok = 1;
            st->done = 1;
            DestroyWindow(hwnd);
            return 0;
        }
        if (LOWORD(wp) == IDCANCEL) {
            st->ok = 0;
            st->done = 1;
            DestroyWindow(hwnd);
            return 0;
        }
        break;
    case WM_CLOSE:
        if (st) { st->ok = 0; st->done = 1; }
        DestroyWindow(hwnd);
        return 0;
    }
    return DefWindowProcW(hwnd, msg, wp, lp);
}

static void center_over_owner(HWND hwnd, HWND owner, int w, int h) {
    RECT rc;
    if (owner && GetWindowRect(owner, &rc)) {
        int x = rc.left + ((rc.right - rc.left) - w) / 2;
        int y = rc.top + ((rc.bottom - rc.top) - h) / 2;
        SetWindowPos(hwnd, NULL, x, y, w, h, SWP_NOZORDER);
    } else {
        int sw = GetSystemMetrics(SM_CXSCREEN);
        int sh = GetSystemMetrics(SM_CYSCREEN);
        SetWindowPos(hwnd, NULL, (sw - w) / 2, (sh - h) / 2, w, h, SWP_NOZORDER);
    }
}

extern "C" char* imgv_dlg_input_text(void* owner_hwnd, const char* title, const char* label, const char* initial) {
    HINSTANCE hInst = GetModuleHandleW(NULL);
    WNDCLASSEXW wc = {};
    wc.cbSize = sizeof(wc);
    wc.lpfnWndProc = InputWndProc;
    wc.hInstance = hInst;
    wc.hCursor = LoadCursor(NULL, IDC_ARROW);
    wc.hbrBackground = (HBRUSH)(COLOR_WINDOW + 1);
    wc.lpszClassName = L"ImgvInputDlg";
    RegisterClassExW(&wc);

    InputState st = {};
    st.value = utf8_to_wide(initial);
    HWND owner = (HWND)owner_hwnd;
    HWND dlg = CreateWindowExW(
        WS_EX_DLGMODALFRAME,
        L"ImgvInputDlg",
        utf8_to_wide(title).c_str(),
        WS_POPUP | WS_CAPTION | WS_SYSMENU,
        0, 0, 420, 150,
        owner, NULL, hInst, &st
    );
    if (!dlg) return NULL;
    center_over_owner(dlg, owner, 420, 150);

    HFONT font = CreateFontW(-14, 0, 0, 0, FW_NORMAL, 0, 0, 0, DEFAULT_CHARSET, 0, 0, CLEARTYPE_QUALITY, 0, L"Yu Gothic UI");
    HWND lbl = CreateWindowExW(0, L"STATIC", utf8_to_wide(label).c_str(), WS_CHILD | WS_VISIBLE, 16, 14, 372, 22, dlg, NULL, hInst, NULL);
    st.edit = CreateWindowExW(WS_EX_CLIENTEDGE, L"EDIT", st.value.c_str(), WS_CHILD | WS_VISIBLE | ES_AUTOHSCROLL | WS_TABSTOP, 16, 40, 372, 26, dlg, NULL, hInst, NULL);
    HWND btnOk = CreateWindowExW(0, L"BUTTON", L"OK", WS_CHILD | WS_VISIBLE | BS_DEFPUSHBUTTON | WS_TABSTOP, 212, 78, 84, 28, dlg, (HMENU)IDOK, hInst, NULL);
    HWND btnCancel = CreateWindowExW(0, L"BUTTON", L"キャンセル", WS_CHILD | WS_VISIBLE | WS_TABSTOP, 304, 78, 84, 28, dlg, (HMENU)IDCANCEL, hInst, NULL);

    SendMessageW(lbl, WM_SETFONT, (WPARAM)font, TRUE);
    SendMessageW(st.edit, WM_SETFONT, (WPARAM)font, TRUE);
    SendMessageW(btnOk, WM_SETFONT, (WPARAM)font, TRUE);
    SendMessageW(btnCancel, WM_SETFONT, (WPARAM)font, TRUE);

    if (owner) EnableWindow(owner, FALSE);
    ShowWindow(dlg, SW_SHOW);
    SetFocus(st.edit);
    SendMessageW(st.edit, EM_SETSEL, 0, -1);

    MSG msg;
    while (!st.done && GetMessageW(&msg, NULL, 0, 0) > 0) {
        if (msg.message == WM_KEYDOWN && msg.wParam == VK_RETURN) {
            SendMessageW(dlg, WM_COMMAND, IDOK, 0);
            continue;
        }
        if (msg.message == WM_KEYDOWN && msg.wParam == VK_ESCAPE) {
            SendMessageW(dlg, WM_COMMAND, IDCANCEL, 0);
            continue;
        }
        TranslateMessage(&msg);
        DispatchMessageW(&msg);
    }

    if (owner) {
        EnableWindow(owner, TRUE);
        SetForegroundWindow(owner);
    }
    DeleteObject(font);
    if (!st.ok) return NULL;
    return wide_to_utf8_alloc(st.value.c_str());
}

// ---------- Shell & Clipboard ----------
extern "C" int imgv_move_to_trash(void* owner_hwnd, const char* utf8_path) {
    std::wstring wp = utf8_to_wide(utf8_path);
    if (wp.empty()) return -1;
    std::vector<wchar_t> from(wp.begin(), wp.end());
    from.push_back(L'\0');
    from.push_back(L'\0');

    SHFILEOPSTRUCTW op = {};
    op.hwnd = (HWND)owner_hwnd;
    op.wFunc = FO_DELETE;
    op.pFrom = from.data();
    op.fFlags = FOF_ALLOWUNDO | FOF_NOCONFIRMATION | FOF_NOERRORUI | FOF_SILENT;
    return SHFileOperationW(&op) == 0 && !op.fAnyOperationsAborted ? 0 : -1;
}

extern "C" int imgv_reveal_in_explorer(const char* utf8_path) {
    std::wstring wp = utf8_to_wide(utf8_path);
    if (wp.empty()) return -1;
    std::wstring args = L"/select,\"" + wp + L"\"";
    HINSTANCE res = ShellExecuteW(NULL, L"open", L"explorer.exe", args.c_str(), NULL, SW_SHOW);
    return ((INT_PTR)res > 32) ? 0 : -1;
}

extern "C" int imgv_copy_text_clipboard(void* owner_hwnd, const char* utf8_text) {
    std::wstring wt = utf8_to_wide(utf8_text);
    if (!OpenClipboard((HWND)owner_hwnd)) return -1;
    EmptyClipboard();
    size_t bytes = (wt.size() + 1) * sizeof(wchar_t);
    HGLOBAL hg = GlobalAlloc(GMEM_MOVEABLE, bytes);
    if (!hg) { CloseClipboard(); return -1; }
    void* ptr = GlobalLock(hg);
    memcpy(ptr, wt.c_str(), bytes);
    GlobalUnlock(hg);
    SetClipboardData(CF_UNICODETEXT, hg);
    CloseClipboard();
    return 0;
}

extern "C" int imgv_copy_image_clipboard(void* owner_hwnd, const void* pbgra_pixels, int width, int height, int stride) {
    if (!pbgra_pixels || width <= 0 || height <= 0) return -1;
    if (!OpenClipboard((HWND)owner_hwnd)) return -1;
    EmptyClipboard();

    int rowBytes = width * 4;
    size_t imgBytes = (size_t)rowBytes * (size_t)height;
    size_t total = sizeof(BITMAPINFOHEADER) + imgBytes;
    HGLOBAL hg = GlobalAlloc(GMEM_MOVEABLE, total);
    if (!hg) { CloseClipboard(); return -1; }

    BYTE* dst = (BYTE*)GlobalLock(hg);
    BITMAPINFOHEADER* bih = (BITMAPINFOHEADER*)dst;
    memset(bih, 0, sizeof(*bih));
    bih->biSize = sizeof(*bih);
    bih->biWidth = width;
    bih->biHeight = -height; // top-down DIB
    bih->biPlanes = 1;
    bih->biBitCount = 32;
    bih->biCompression = BI_RGB;
    bih->biSizeImage = (DWORD)imgBytes;

    BYTE* dstPx = dst + sizeof(BITMAPINFOHEADER);
    const BYTE* srcPx = (const BYTE*)pbgra_pixels;
    for (int y = 0; y < height; y++) {
        memcpy(dstPx + (size_t)y * rowBytes, srcPx + (size_t)y * stride, rowBytes);
    }
    GlobalUnlock(hg);
    SetClipboardData(CF_DIB, hg);
    CloseClipboard();
    return 0;
}

// ---------- Trigger Formatting for Capture ----------
static std::string vk_to_name(int vk) {
    switch (vk) {
    case VK_BACK: return "Backspace";
    case VK_TAB: return "Tab";
    case VK_RETURN: return "Enter";
    case VK_ESCAPE: return "Escape";
    case VK_SPACE: return "Space";
    case VK_PRIOR: return "PageUp";
    case VK_NEXT: return "PageDown";
    case VK_END: return "End";
    case VK_HOME: return "Home";
    case VK_LEFT: return "ArrowLeft";
    case VK_UP: return "ArrowUp";
    case VK_RIGHT: return "ArrowRight";
    case VK_DOWN: return "ArrowDown";
    case VK_INSERT: return "Insert";
    case VK_DELETE: return "Delete";
    case VK_ADD:
    case VK_OEM_PLUS: return "+";
    case VK_SUBTRACT:
    case VK_OEM_MINUS: return "-";
    case VK_MULTIPLY: return "*";
    case VK_DIVIDE:
    case VK_OEM_2: return "/";
    case VK_OEM_COMMA: return ",";
    case VK_OEM_PERIOD: return ".";
    }
    if (vk >= '0' && vk <= '9') return std::string(1, (char)vk);
    if (vk >= 'A' && vk <= 'Z') return std::string(1, (char)vk);
    if (vk >= VK_F1 && vk <= VK_F24) return "F" + std::to_string(vk - VK_F1 + 1);
    if (vk >= VK_NUMPAD0 && vk <= VK_NUMPAD9) return "Numpad" + std::to_string(vk - VK_NUMPAD0);
    return "";
}

static std::string with_mods(const std::string& key) {
    if (key.empty()) return "";
    std::string out;
    if (GetKeyState(VK_CONTROL) & 0x8000) out += "Ctrl+";
    if (GetKeyState(VK_SHIFT) & 0x8000)   out += "Shift+";
    if (GetKeyState(VK_MENU) & 0x8000)    out += "Alt+";
    out += key;
    return out;
}

struct CaptureState {
    int done;
    int ok;
    std::string trigger;
    HWND cancelBtn;
};

static LRESULT CALLBACK CaptureWndProc(HWND hwnd, UINT msg, WPARAM wp, LPARAM lp) {
    CaptureState* st = (CaptureState*)GetWindowLongPtrW(hwnd, GWLP_USERDATA);
    switch (msg) {
    case WM_CREATE: {
        CREATESTRUCTW* cs = (CREATESTRUCTW*)lp;
        SetWindowLongPtrW(hwnd, GWLP_USERDATA, (LONG_PTR)cs->lpCreateParams);
        return 0;
    }
    case WM_KEYDOWN:
    case WM_SYSKEYDOWN: {
        if (!st) return 0;
        int vk = (int)wp;
        if (vk == VK_CONTROL || vk == VK_SHIFT || vk == VK_MENU ||
            vk == VK_LCONTROL || vk == VK_RCONTROL || vk == VK_LSHIFT || vk == VK_RSHIFT ||
            vk == VK_LMENU || vk == VK_RMENU || vk == VK_LWIN || vk == VK_RWIN) {
            return 0;
        }
        if (vk == VK_ESCAPE && !(GetKeyState(VK_CONTROL) & 0x8000) && !(GetKeyState(VK_SHIFT) & 0x8000) && !(GetKeyState(VK_MENU) & 0x8000)) {
            st->ok = 0; st->done = 1; DestroyWindow(hwnd);
            return 0;
        }
        std::string k = vk_to_name(vk);
        if (!k.empty()) {
            st->trigger = with_mods(k);
            st->ok = 1; st->done = 1; DestroyWindow(hwnd);
        }
        return 0;
    }
    case WM_MOUSEWHEEL: {
        if (!st) return 0;
        int delta = GET_WHEEL_DELTA_WPARAM(wp);
        st->trigger = with_mods(delta > 0 ? "WheelUp" : "WheelDown");
        st->ok = 1; st->done = 1; DestroyWindow(hwnd);
        return 0;
    }
    case WM_XBUTTONDOWN: {
        if (!st) return TRUE;
        std::string b = (GET_XBUTTON_WPARAM(wp) == XBUTTON1) ? "MouseX1" : "MouseX2";
        st->trigger = with_mods(b);
        st->ok = 1; st->done = 1; DestroyWindow(hwnd);
        return TRUE;
    }
    case WM_MBUTTONDOWN: {
        if (!st) return 0;
        st->trigger = with_mods("MouseMiddle");
        st->ok = 1; st->done = 1; DestroyWindow(hwnd);
        return 0;
    }
    case WM_COMMAND:
        if (st && LOWORD(wp) == IDCANCEL) {
            st->ok = 0; st->done = 1; DestroyWindow(hwnd);
            return 0;
        }
        break;
    case WM_CLOSE:
        if (st) { st->ok = 0; st->done = 1; }
        DestroyWindow(hwnd);
        return 0;
    }
    return DefWindowProcW(hwnd, msg, wp, lp);
}

extern "C" char* imgv_dlg_capture_trigger(void* owner_hwnd, const char* action_label) {
    HINSTANCE hInst = GetModuleHandleW(NULL);
    WNDCLASSEXW wc = {};
    wc.cbSize = sizeof(wc);
    wc.lpfnWndProc = CaptureWndProc;
    wc.hInstance = hInst;
    wc.hCursor = LoadCursor(NULL, IDC_ARROW);
    wc.hbrBackground = (HBRUSH)(COLOR_WINDOW + 1);
    wc.lpszClassName = L"ImgvCaptureDlg";
    RegisterClassExW(&wc);

    CaptureState st = {};
    HWND owner = (HWND)owner_hwnd;
    HWND dlg = CreateWindowExW(
        WS_EX_DLGMODALFRAME,
        L"ImgvCaptureDlg",
        L"入力を待機中...",
        WS_POPUP | WS_CAPTION | WS_SYSMENU,
        0, 0, 420, 175,
        owner, NULL, hInst, &st
    );
    if (!dlg) return NULL;
    center_over_owner(dlg, owner, 420, 175);

    std::wstring msgText = L"「" + utf8_to_wide(action_label) + L"」に割り当てる\nキー / ホイール回転 / マウス4・5ボタン / 中ボタン\nを入力してください。\n(Ctrl / Shift / Alt との組み合わせも可)";
    HFONT font = CreateFontW(-14, 0, 0, 0, FW_NORMAL, 0, 0, 0, DEFAULT_CHARSET, 0, 0, CLEARTYPE_QUALITY, 0, L"Yu Gothic UI");
    HWND lbl = CreateWindowExW(0, L"STATIC", msgText.c_str(), WS_CHILD | WS_VISIBLE | SS_CENTER, 16, 16, 372, 82, dlg, NULL, hInst, NULL);
    st.cancelBtn = CreateWindowExW(0, L"BUTTON", L"キャンセル (Esc)", WS_CHILD | WS_VISIBLE, 140, 102, 130, 28, dlg, (HMENU)IDCANCEL, hInst, NULL);
    SendMessageW(lbl, WM_SETFONT, (WPARAM)font, TRUE);
    SendMessageW(st.cancelBtn, WM_SETFONT, (WPARAM)font, TRUE);

    if (owner) EnableWindow(owner, FALSE);
    ShowWindow(dlg, SW_SHOW);
    SetFocus(dlg);

    MSG msg;
    while (!st.done && GetMessageW(&msg, NULL, 0, 0) > 0) {
        if (msg.message == WM_KEYDOWN || msg.message == WM_SYSKEYDOWN ||
            msg.message == WM_MOUSEWHEEL || msg.message == WM_XBUTTONDOWN ||
            msg.message == WM_MBUTTONDOWN) {
            SendMessageW(dlg, msg.message, msg.wParam, msg.lParam);
            continue;
        }
        TranslateMessage(&msg);
        DispatchMessageW(&msg);
    }

    if (owner) {
        EnableWindow(owner, TRUE);
        SetForegroundWindow(owner);
    }
    DeleteObject(font);
    if (!st.ok || st.trigger.empty()) return NULL;
    char* out = (char*)malloc(st.trigger.size() + 1);
    memcpy(out, st.trigger.c_str(), st.trigger.size() + 1);
    return out;
}

// ---------- Keymap Editor Dialog ----------
enum {
    KM_LIST = 2001,
    KM_ADD = 2002,
    KM_REPLACE = 2003,
    KM_CLEAR = 2004,
    KM_RESET = 2005,
    KM_SAVE = 2006,
    KM_CANCEL = 2007,
};

struct KeymapDlgState {
    ImgvKeymapRow* rows;
    int count;
    int (*reset_cb)(ImgvKeymapRow*, int);
    HWND list;
    HWND status;
    int done;
    int saved;
};

static std::wstring format_triggers_display(const char* raw) {
    if (!raw || !*raw) return L"(未設定)";
    std::string s(raw);
    std::string out;
    size_t pos = 0;
    while (pos <= s.size()) {
        size_t next = s.find(';', pos);
        std::string tok = (next == std::string::npos) ? s.substr(pos) : s.substr(pos, next - pos);
        if (!tok.empty()) {
            if (!out.empty()) out += " / ";
            auto rep = [&](const char* a, const char* b) {
                size_t p = 0;
                while ((p = tok.find(a, p)) != std::string::npos) {
                    tok.replace(p, strlen(a), b);
                    p += strlen(b);
                }
            };
            rep("MouseX1", "マウス4(戻る)");
            rep("MouseX2", "マウス5(進む)");
            rep("MouseMiddle", "マウス中ボタン");
            rep("WheelUp", "ホイール上");
            rep("WheelDown", "ホイール下");
            rep("ArrowLeft", "←");
            rep("ArrowRight", "→");
            rep("ArrowUp", "↑");
            rep("ArrowDown", "↓");
            out += tok;
        }
        if (next == std::string::npos) break;
        pos = next + 1;
    }
    return out.empty() ? L"(未設定)" : utf8_to_wide(out.c_str());
}

static void refresh_keymap_list(KeymapDlgState* st) {
    int sel = ListView_GetNextItem(st->list, -1, LVNI_SELECTED);
    ListView_DeleteAllItems(st->list);
    for (int i = 0; i < st->count; i++) {
        LVITEMW item = {};
        item.mask = LVIF_TEXT;
        item.iItem = i;
        std::wstring cat = utf8_to_wide(st->rows[i].category);
        item.pszText = &cat[0];
        ListView_InsertItem(st->list, &item);

        std::wstring lbl = utf8_to_wide(st->rows[i].label);
        ListView_SetItemText(st->list, i, 1, &lbl[0]);

        std::wstring trig = format_triggers_display(st->rows[i].triggers);
        ListView_SetItemText(st->list, i, 2, &trig[0]);
    }
    if (sel >= 0 && sel < st->count) {
        ListView_SetItemState(st->list, sel, LVIS_SELECTED | LVIS_FOCUSED, LVIS_SELECTED | LVIS_FOCUSED);
        ListView_EnsureVisible(st->list, sel, FALSE);
    }
}

static void remove_trigger_from_row(char* buf, const std::string& trig) {
    std::string s(buf);
    std::string res;
    size_t pos = 0;
    while (pos <= s.size()) {
        size_t next = s.find(';', pos);
        std::string tok = (next == std::string::npos) ? s.substr(pos) : s.substr(pos, next - pos);
        if (!tok.empty() && tok != trig) {
            if (!res.empty()) res += ';';
            res += tok;
        }
        if (next == std::string::npos) break;
        pos = next + 1;
    }
    strncpy(buf, res.c_str(), 511);
    buf[511] = '\0';
}

static bool row_contains_trigger(const char* buf, const std::string& trig) {
    std::string s(buf);
    size_t pos = 0;
    while (pos <= s.size()) {
        size_t next = s.find(';', pos);
        std::string tok = (next == std::string::npos) ? s.substr(pos) : s.substr(pos, next - pos);
        if (tok == trig) return true;
        if (next == std::string::npos) break;
        pos = next + 1;
    }
    return false;
}

static void apply_captured_trigger(HWND hwnd, KeymapDlgState* st, int sel, int replaceAll) {
    char* cap = imgv_dlg_capture_trigger(hwnd, st->rows[sel].label);
    if (!cap) return;
    std::string trig(cap);
    free(cap);

    // Check conflicts with other actions.
    int conflictIdx = -1;
    for (int i = 0; i < st->count; i++) {
        if (i == sel) continue;
        if (row_contains_trigger(st->rows[i].triggers, trig)) {
            conflictIdx = i;
            break;
        }
    }
    if (conflictIdx >= 0) {
        std::wstring msg = L"この入力は「" + utf8_to_wide(st->rows[conflictIdx].label) + L"」に割り当て済みです。\n上書きしてこちらに割り当てますか？";
        if (MessageBoxW(hwnd, msg.c_str(), L"割り当ての競合", MB_YESNO | MB_ICONWARNING) != IDYES) {
            return;
        }
        for (int i = 0; i < st->count; i++) {
            if (i != sel) remove_trigger_from_row(st->rows[i].triggers, trig);
        }
    }

    if (replaceAll) {
        strncpy(st->rows[sel].triggers, trig.c_str(), 511);
        st->rows[sel].triggers[511] = '\0';
    } else {
        if (!row_contains_trigger(st->rows[sel].triggers, trig)) {
            std::string cur(st->rows[sel].triggers);
            if (!cur.empty()) cur += ';';
            cur += trig;
            strncpy(st->rows[sel].triggers, cur.c_str(), 511);
            st->rows[sel].triggers[511] = '\0';
        }
    }
    refresh_keymap_list(st);
    SetWindowTextW(st->status, (L"割り当てを更新しました: " + format_triggers_display(trig.c_str())).c_str());
}

static LRESULT CALLBACK KeymapWndProc(HWND hwnd, UINT msg, WPARAM wp, LPARAM lp) {
    KeymapDlgState* st = (KeymapDlgState*)GetWindowLongPtrW(hwnd, GWLP_USERDATA);
    switch (msg) {
    case WM_CREATE: {
        CREATESTRUCTW* cs = (CREATESTRUCTW*)lp;
        SetWindowLongPtrW(hwnd, GWLP_USERDATA, (LONG_PTR)cs->lpCreateParams);
        return 0;
    }
    case WM_COMMAND: {
        if (!st) break;
        int id = LOWORD(wp);
        int sel = ListView_GetNextItem(st->list, -1, LVNI_SELECTED);
        if (id == KM_ADD && sel >= 0) {
            apply_captured_trigger(hwnd, st, sel, 0);
            return 0;
        }
        if (id == KM_REPLACE && sel >= 0) {
            apply_captured_trigger(hwnd, st, sel, 1);
            return 0;
        }
        if (id == KM_CLEAR && sel >= 0) {
            st->rows[sel].triggers[0] = '\0';
            refresh_keymap_list(st);
            SetWindowTextW(st->status, L"割り当てをクリアしました。");
            return 0;
        }
        if (id == KM_RESET && st->reset_cb) {
            if (MessageBoxW(hwnd, L"すべてのキー・マウス割り当てを初期値に戻しますか？", L"初期化の確認", MB_YESNO | MB_ICONQUESTION) == IDYES) {
                st->reset_cb(st->rows, st->count);
                refresh_keymap_list(st);
                SetWindowTextW(st->status, L"初期値に戻しました（「保存」で確定します）。");
            }
            return 0;
        }
        if (id == KM_SAVE) {
            st->saved = 1; st->done = 1;
            DestroyWindow(hwnd);
            return 0;
        }
        if (id == KM_CANCEL) {
            st->saved = 0; st->done = 1;
            DestroyWindow(hwnd);
            return 0;
        }
        break;
    }
    case WM_NOTIFY: {
        if (!st) break;
        NMHDR* nm = (NMHDR*)lp;
        if (nm->idFrom == KM_LIST && nm->code == NM_DBLCLK) {
            int sel = ListView_GetNextItem(st->list, -1, LVNI_SELECTED);
            if (sel >= 0) apply_captured_trigger(hwnd, st, sel, 0);
        }
        break;
    }
    case WM_CLOSE:
        if (st) { st->saved = 0; st->done = 1; }
        DestroyWindow(hwnd);
        return 0;
    }
    return DefWindowProcW(hwnd, msg, wp, lp);
}

extern "C" int imgv_dlg_keymap_editor(void* owner_hwnd, ImgvKeymapRow* rows, int count, int (*reset_cb)(ImgvKeymapRow*, int)) {
    INITCOMMONCONTROLSEX icc = { sizeof(icc), ICC_LISTVIEW_CLASSES };
    InitCommonControlsEx(&icc);

    HINSTANCE hInst = GetModuleHandleW(NULL);
    WNDCLASSEXW wc = {};
    wc.cbSize = sizeof(wc);
    wc.lpfnWndProc = KeymapWndProc;
    wc.hInstance = hInst;
    wc.hCursor = LoadCursor(NULL, IDC_ARROW);
    wc.hbrBackground = (HBRUSH)(COLOR_WINDOW + 1);
    wc.lpszClassName = L"ImgvKeymapDlg";
    RegisterClassExW(&wc);

    KeymapDlgState st = {};
    st.rows = rows;
    st.count = count;
    st.reset_cb = reset_cb;

    HWND owner = (HWND)owner_hwnd;
    const int W = 720, H = 560;
    HWND dlg = CreateWindowExW(
        WS_EX_DLGMODALFRAME,
        L"ImgvKeymapDlg",
        L"キー・マウス割り当て設定 (ホイール・マウス4/5ボタン対応)",
        WS_POPUP | WS_CAPTION | WS_SYSMENU,
        0, 0, W, H,
        owner, NULL, hInst, &st
    );
    if (!dlg) return 0;
    center_over_owner(dlg, owner, W, H);

    HFONT font = CreateFontW(-13, 0, 0, 0, FW_NORMAL, 0, 0, 0, DEFAULT_CHARSET, 0, 0, CLEARTYPE_QUALITY, 0, L"Yu Gothic UI");

    st.list = CreateWindowExW(
        WS_EX_CLIENTEDGE, WC_LISTVIEWW, L"",
        WS_CHILD | WS_VISIBLE | LVS_REPORT | LVS_SINGLESEL | LVS_SHOWSELALWAYS,
        14, 14, W - 44, H - 135,
        dlg, (HMENU)KM_LIST, hInst, NULL
    );
    ListView_SetExtendedListViewStyle(st.list, LVS_EX_FULLROWSELECT | LVS_EX_GRIDLINES);
    SendMessageW(st.list, WM_SETFONT, (WPARAM)font, TRUE);

    LVCOLUMNW col = {};
    col.mask = LVCF_TEXT | LVCF_WIDTH;
    col.cx = 115; col.pszText = (LPWSTR)L"カテゴリ"; ListView_InsertColumn(st.list, 0, &col);
    col.cx = 235; col.pszText = (LPWSTR)L"操作";     ListView_InsertColumn(st.list, 1, &col);
    col.cx = 300; col.pszText = (LPWSTR)L"割り当て"; ListView_InsertColumn(st.list, 2, &col);

    refresh_keymap_list(&st);

    int by = H - 110;
    auto mkBtn = [&](int id, const wchar_t* text, int x, int w) {
        HWND b = CreateWindowExW(0, L"BUTTON", text, WS_CHILD | WS_VISIBLE | WS_TABSTOP, x, by, w, 30, dlg, (HMENU)(UINT_PTR)id, hInst, NULL);
        SendMessageW(b, WM_SETFONT, (WPARAM)font, TRUE);
        return b;
    };
    mkBtn(KM_ADD, L"追加割り当て...", 14, 118);
    mkBtn(KM_REPLACE, L"置換割り当て...", 138, 118);
    mkBtn(KM_CLEAR, L"クリア", 262, 76);
    mkBtn(KM_RESET, L"初期値に戻す", 344, 108);
    mkBtn(KM_SAVE, L"保存", W - 208, 86);
    mkBtn(KM_CANCEL, L"キャンセル", W - 116, 86);

    st.status = CreateWindowExW(0, L"STATIC", L"項目を選択し「追加/置換割り当て」またはダブルクリックでキー・ホイール・4/5ボタンを入力できます。",
                                WS_CHILD | WS_VISIBLE, 14, by + 38, W - 44, 24, dlg, NULL, hInst, NULL);
    SendMessageW(st.status, WM_SETFONT, (WPARAM)font, TRUE);

    if (owner) EnableWindow(owner, FALSE);
    ShowWindow(dlg, SW_SHOW);
    SetFocus(st.list);

    MSG msg;
    while (!st.done && GetMessageW(&msg, NULL, 0, 0) > 0) {
        if (msg.message == WM_KEYDOWN && msg.wParam == VK_ESCAPE) {
            SendMessageW(dlg, WM_COMMAND, KM_CANCEL, 0);
            continue;
        }
        TranslateMessage(&msg);
        DispatchMessageW(&msg);
    }

    if (owner) {
        EnableWindow(owner, TRUE);
        SetForegroundWindow(owner);
    }
    DeleteObject(font);
    return st.saved;
}
