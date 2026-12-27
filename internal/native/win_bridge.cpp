// Generated with AI assistance (Gemini Helium (Medium)).
#ifndef UNICODE
#define UNICODE
#endif
#ifndef _UNICODE
#define _UNICODE
#endif
#define WIN32_LEAN_AND_MEAN
#define NOMINMAX

#include "win_bridge.h"

#include <windows.h>
#include <windowsx.h>
#include <shellapi.h>
#include <shlwapi.h>
#include <d2d1.h>
#include <dwrite.h>
#include <wincodec.h>
#include <stdlib.h>
#include <string.h>
#include <string>

// Go callbacks
extern "C" {
void goOnPaint(void);
void goOnResize(int w, int h);
void goOnKeyDown(int vk, int ctrl, int shift, int alt);
void goOnWheel(int delta, int x, int y, int ctrl, int shift, int alt);
void goOnMouseButton(int button, int down, int x, int y, int ctrl, int shift, int alt);
void goOnMouseMove(int x, int y);
void goOnDropFile(char* path);
void goOnTimer(int id);
void goOnCommand(int id);
}

static HWND                   g_hwnd = NULL;
static ID2D1Factory*          g_d2d_factory = NULL;
static ID2D1HwndRenderTarget* g_rt = NULL;
static ID2D1SolidColorBrush*  g_brush = NULL;
static IDWriteFactory*        g_dwrite = NULL;
static IWICImagingFactory*    g_wic_ui = NULL;

static int             g_fullscreen = 0;
static WINDOWPLACEMENT g_prev_wp = { sizeof(WINDOWPLACEMENT) };
static DWORD           g_prev_style = 0;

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

static D2D1_COLOR_F argb_to_color(uint32_t argb) {
    float a = ((argb >> 24) & 0xFF) / 255.0f;
    float r = ((argb >> 16) & 0xFF) / 255.0f;
    float g = ((argb >> 8) & 0xFF) / 255.0f;
    float b = (argb & 0xFF) / 255.0f;
    return D2D1::ColorF(r, g, b, a);
}

static void get_mods(int* ctrl, int* shift, int* alt) {
    *ctrl  = (GetKeyState(VK_CONTROL) & 0x8000) ? 1 : 0;
    *shift = (GetKeyState(VK_SHIFT) & 0x8000) ? 1 : 0;
    *alt   = (GetKeyState(VK_MENU) & 0x8000) ? 1 : 0;
}

static void release_render_target(void) {
    if (g_brush) { g_brush->Release(); g_brush = NULL; }
    if (g_rt)    { g_rt->Release();    g_rt = NULL; }
}

static HRESULT ensure_render_target(void) {
    if (g_rt) return S_OK;
    if (!g_hwnd || !g_d2d_factory) return E_FAIL;

    RECT rc;
    GetClientRect(g_hwnd, &rc);
    D2D1_SIZE_U sz = D2D1::SizeU(
        rc.right > rc.left ? (UINT32)(rc.right - rc.left) : 1,
        rc.bottom > rc.top ? (UINT32)(rc.bottom - rc.top) : 1
    );

    D2D1_RENDER_TARGET_PROPERTIES rtProps = D2D1::RenderTargetProperties(
        D2D1_RENDER_TARGET_TYPE_DEFAULT,
        D2D1::PixelFormat(DXGI_FORMAT_B8G8R8A8_UNORM, D2D1_ALPHA_MODE_PREMULTIPLIED),
        96.0f,
        96.0f
    );
    HRESULT hr = g_d2d_factory->CreateHwndRenderTarget(
        rtProps,
        D2D1::HwndRenderTargetProperties(g_hwnd, sz),
        &g_rt
    );
    if (SUCCEEDED(hr)) {
        hr = g_rt->CreateSolidColorBrush(D2D1::ColorF(1, 1, 1, 1), &g_brush);
    }
    return hr;
}

static LRESULT CALLBACK WndProc(HWND hwnd, UINT msg, WPARAM wp, LPARAM lp) {
    switch (msg) {
    case WM_ERASEBKGND:
        return 1;
    case WM_PAINT: {
        PAINTSTRUCT ps;
        BeginPaint(hwnd, &ps);
        goOnPaint();
        EndPaint(hwnd, &ps);
        return 0;
    }
    case WM_SIZE: {
        int w = LOWORD(lp);
        int h = HIWORD(lp);
        if (g_rt && w > 0 && h > 0) {
            g_rt->Resize(D2D1::SizeU((UINT32)w, (UINT32)h));
        }
        goOnResize(w, h);
        return 0;
    }
    case WM_KEYDOWN:
    case WM_SYSKEYDOWN: {
        int ctrl, shift, alt;
        get_mods(&ctrl, &shift, &alt);
        goOnKeyDown((int)wp, ctrl, shift, alt);
        return 0;
    }
    case WM_MOUSEWHEEL: {
        int delta = GET_WHEEL_DELTA_WPARAM(wp);
        POINT pt = { GET_X_LPARAM(lp), GET_Y_LPARAM(lp) };
        ScreenToClient(hwnd, &pt);
        int ctrl, shift, alt;
        get_mods(&ctrl, &shift, &alt);
        goOnWheel(delta, pt.x, pt.y, ctrl, shift, alt);
        return 0;
    }
    case WM_LBUTTONDOWN: {
        SetCapture(hwnd);
        int ctrl, shift, alt;
        get_mods(&ctrl, &shift, &alt);
        goOnMouseButton(0, 1, GET_X_LPARAM(lp), GET_Y_LPARAM(lp), ctrl, shift, alt);
        return 0;
    }
    case WM_LBUTTONUP: {
        ReleaseCapture();
        int ctrl, shift, alt;
        get_mods(&ctrl, &shift, &alt);
        goOnMouseButton(0, 0, GET_X_LPARAM(lp), GET_Y_LPARAM(lp), ctrl, shift, alt);
        return 0;
    }
    case WM_LBUTTONDBLCLK: {
        int ctrl, shift, alt;
        get_mods(&ctrl, &shift, &alt);
        goOnMouseButton(5, 1, GET_X_LPARAM(lp), GET_Y_LPARAM(lp), ctrl, shift, alt);
        return 0;
    }
    case WM_RBUTTONUP: {
        int ctrl, shift, alt;
        get_mods(&ctrl, &shift, &alt);
        goOnMouseButton(1, 0, GET_X_LPARAM(lp), GET_Y_LPARAM(lp), ctrl, shift, alt);
        return 0;
    }
    case WM_MBUTTONDOWN: {
        int ctrl, shift, alt;
        get_mods(&ctrl, &shift, &alt);
        goOnMouseButton(2, 1, GET_X_LPARAM(lp), GET_Y_LPARAM(lp), ctrl, shift, alt);
        return 0;
    }
    case WM_XBUTTONDOWN: {
        int btn = (GET_XBUTTON_WPARAM(wp) == XBUTTON1) ? 3 : 4;
        int ctrl, shift, alt;
        get_mods(&ctrl, &shift, &alt);
        goOnMouseButton(btn, 1, GET_X_LPARAM(lp), GET_Y_LPARAM(lp), ctrl, shift, alt);
        return TRUE;
    }
    case WM_MOUSEMOVE: {
        goOnMouseMove(GET_X_LPARAM(lp), GET_Y_LPARAM(lp));
        return 0;
    }
    case WM_DROPFILES: {
        HDROP hDrop = (HDROP)wp;
        wchar_t path[MAX_PATH * 2];
        if (DragQueryFileW(hDrop, 0, path, MAX_PATH * 2) > 0) {
            char* u8 = wide_to_utf8_alloc(path);
            if (u8) {
                goOnDropFile(u8);
                free(u8);
            }
        }
        DragFinish(hDrop);
        return 0;
    }
    case WM_TIMER: {
        goOnTimer((int)wp);
        return 0;
    }
    case WM_COMMAND: {
        goOnCommand(LOWORD(wp));
        return 0;
    }
    case WM_DESTROY:
        release_render_target();
        PostQuitMessage(0);
        return 0;
    }
    return DefWindowProcW(hwnd, msg, wp, lp);
}

extern "C" int imgv_init(void) {
    SetProcessDPIAware();
    HRESULT hr = CoInitializeEx(NULL, COINIT_APARTMENTTHREADED);
    if (FAILED(hr) && hr != RPC_E_CHANGED_MODE) return -1;

    hr = D2D1CreateFactory(D2D1_FACTORY_TYPE_SINGLE_THREADED, &g_d2d_factory);
    if (FAILED(hr)) return -2;

    hr = DWriteCreateFactory(DWRITE_FACTORY_TYPE_SHARED, __uuidof(IDWriteFactory), reinterpret_cast<IUnknown**>(&g_dwrite));
    if (FAILED(hr)) return -3;

    hr = CoCreateInstance(CLSID_WICImagingFactory, NULL, CLSCTX_INPROC_SERVER, IID_PPV_ARGS(&g_wic_ui));
    if (FAILED(hr)) return -4;

    return 0;
}

extern "C" void imgv_shutdown(void) {
    release_render_target();
    if (g_wic_ui)      { g_wic_ui->Release();      g_wic_ui = NULL; }
    if (g_dwrite)      { g_dwrite->Release();      g_dwrite = NULL; }
    if (g_d2d_factory) { g_d2d_factory->Release(); g_d2d_factory = NULL; }
    CoUninitialize();
}

extern "C" int imgv_create_window(const char* title, int width, int height) {
    HINSTANCE hInst = GetModuleHandleW(NULL);
    WNDCLASSEXW wc = {};
    wc.cbSize = sizeof(wc);
    wc.style = CS_HREDRAW | CS_VREDRAW | CS_DBLCLKS;
    wc.lpfnWndProc = WndProc;
    wc.hInstance = hInst;
    wc.hCursor = LoadCursor(NULL, IDC_ARROW);
    wc.hIcon = LoadIconW(hInst, MAKEINTRESOURCEW(1));
    if (!wc.hIcon) wc.hIcon = LoadIcon(NULL, IDI_APPLICATION);
    wc.hIconSm = (HICON)LoadImageW(hInst, MAKEINTRESOURCEW(1), IMAGE_ICON, GetSystemMetrics(SM_CXSMICON), GetSystemMetrics(SM_CYSMICON), 0);
    if (!wc.hIconSm) wc.hIconSm = wc.hIcon;
    wc.hbrBackground = NULL;
    wc.lpszClassName = L"ImgvNativeWindow";
    RegisterClassExW(&wc);

    std::wstring wt = utf8_to_wide(title);
    g_hwnd = CreateWindowExW(
        WS_EX_ACCEPTFILES,
        L"ImgvNativeWindow",
        wt.c_str(),
        WS_OVERLAPPEDWINDOW,
        CW_USEDEFAULT, CW_USEDEFAULT,
        width, height,
        NULL, NULL, hInst, NULL
    );
    if (!g_hwnd) return -1;

    ensure_render_target();
    ShowWindow(g_hwnd, SW_SHOW);
    UpdateWindow(g_hwnd);
    return 0;
}

extern "C" void imgv_run_loop(void) {
    MSG msg;
    while (GetMessageW(&msg, NULL, 0, 0) > 0) {
        TranslateMessage(&msg);
        DispatchMessageW(&msg);
    }
}

extern "C" void imgv_request_repaint(void) {
    if (g_hwnd) {
        InvalidateRect(g_hwnd, NULL, FALSE);
    }
}

extern "C" void imgv_set_title(const char* title) {
    if (!g_hwnd) return;
    std::wstring wt = utf8_to_wide(title);
    SetWindowTextW(g_hwnd, wt.c_str());
}

extern "C" void imgv_set_fullscreen(int fullscreen) {
    if (!g_hwnd) return;
    if (fullscreen && !g_fullscreen) {
        g_prev_style = GetWindowLongW(g_hwnd, GWL_STYLE);
        GetWindowPlacement(g_hwnd, &g_prev_wp);
        MONITORINFO mi = { sizeof(mi) };
        if (GetMonitorInfoW(MonitorFromWindow(g_hwnd, MONITOR_DEFAULTTOPRIMARY), &mi)) {
            SetWindowLongW(g_hwnd, GWL_STYLE, g_prev_style & ~WS_OVERLAPPEDWINDOW);
            SetWindowPos(
                g_hwnd, HWND_TOP,
                mi.rcMonitor.left, mi.rcMonitor.top,
                mi.rcMonitor.right - mi.rcMonitor.left,
                mi.rcMonitor.bottom - mi.rcMonitor.top,
                SWP_NOOWNERZORDER | SWP_FRAMECHANGED
            );
            g_fullscreen = 1;
        }
    } else if (!fullscreen && g_fullscreen) {
        SetWindowLongW(g_hwnd, GWL_STYLE, g_prev_style);
        SetWindowPlacement(g_hwnd, &g_prev_wp);
        SetWindowPos(g_hwnd, NULL, 0, 0, 0, 0,
                     SWP_NOMOVE | SWP_NOSIZE | SWP_NOZORDER | SWP_NOOWNERZORDER | SWP_FRAMECHANGED);
        g_fullscreen = 0;
    }
}

extern "C" int imgv_is_fullscreen(void) {
    return g_fullscreen;
}

extern "C" void imgv_get_client_size(int* out_w, int* out_h) {
    if (!g_hwnd) { *out_w = 0; *out_h = 0; return; }
    RECT rc;
    GetClientRect(g_hwnd, &rc);
    *out_w = rc.right - rc.left;
    *out_h = rc.bottom - rc.top;
}

extern "C" void imgv_set_timer(int id, int ms) {
    if (g_hwnd) SetTimer(g_hwnd, (UINT_PTR)id, (UINT)ms, NULL);
}

extern "C" void imgv_kill_timer(int id) {
    if (g_hwnd) KillTimer(g_hwnd, (UINT_PTR)id);
}

extern "C" void* imgv_get_hwnd(void) {
    return (void*)g_hwnd;
}

extern "C" void imgv_quit(void) {
    if (g_hwnd) PostMessageW(g_hwnd, WM_CLOSE, 0, 0);
}

extern "C" void imgv_show_context_menu(int x, int y,
                                       int is_archive,
                                       int show_filmstrip,
                                       int show_info,
                                       int show_checker,
                                       int smooth_scaling,
                                       int sort_by,
                                       int sort_desc,
                                       int fit_kind) {
    if (!g_hwnd) return;
    HMENU menu = CreatePopupMenu();
    AppendMenuW(menu, MF_STRING, CMD_OPEN_FILE, L"ファイルを開く...\tCtrl+O");
    AppendMenuW(menu, MF_STRING, CMD_OPEN_FOLDER, L"フォルダを開く...\tCtrl+Shift+O");
    AppendMenuW(menu, MF_SEPARATOR, 0, NULL);

    UINT rwFlags = is_archive ? (MF_STRING | MF_GRAYED) : MF_STRING;
    AppendMenuW(menu, rwFlags, CMD_RENAME, L"リネーム...\tF2");
    AppendMenuW(menu, rwFlags, CMD_TRASH, L"ゴミ箱へ移動\tDelete");
    AppendMenuW(menu, rwFlags, CMD_COPY_TO, L"別フォルダへコピー...\tC");
    AppendMenuW(menu, rwFlags, CMD_MOVE_TO, L"別フォルダへ移動...\tM");
    AppendMenuW(menu, MF_STRING, CMD_COPY_IMAGE, L"画像をコピー\tCtrl+C");
    AppendMenuW(menu, MF_STRING, CMD_COPY_PATH, L"パスをコピー\tCtrl+Shift+C");
    AppendMenuW(menu, is_archive ? (MF_STRING | MF_GRAYED) : MF_STRING, CMD_OPEN_EXPLORER, L"エクスプローラーで表示\tCtrl+E");
    AppendMenuW(menu, MF_STRING, CMD_OPEN_EDITOR, L"トリミング・リサイズ・変換...\tE");
    AppendMenuW(menu, MF_SEPARATOR, 0, NULL);

    AppendMenuW(menu, MF_STRING | (show_filmstrip ? MF_CHECKED : 0), CMD_TOGGLE_FILMSTRIP, L"フィルムストリップ\tT");
    AppendMenuW(menu, MF_STRING, CMD_TOGGLE_GRID, L"サムネイル一覧\tG");
    AppendMenuW(menu, MF_STRING | (show_info ? MF_CHECKED : 0), CMD_TOGGLE_INFO, L"メタデータ / EXIF\tI");
    AppendMenuW(menu, MF_STRING | (show_checker ? MF_CHECKED : 0), CMD_TOGGLE_CHECKER, L"透過チェッカー背景\tB");
    AppendMenuW(menu, MF_STRING | (smooth_scaling ? MF_CHECKED : 0), CMD_TOGGLE_SMOOTH, L"滑らか補間\tS");
    AppendMenuW(menu, MF_STRING | (g_fullscreen ? MF_CHECKED : 0), CMD_TOGGLE_FULLSCREEN, L"全画面表示\tF");
    AppendMenuW(menu, MF_SEPARATOR, 0, NULL);

    HMENU zoomMenu = CreatePopupMenu();
    AppendMenuW(zoomMenu, MF_STRING | (fit_kind == 1 ? MF_CHECKED : 0), CMD_FIT_CONTAIN, L"描画領域全体にフィット\t0");
    AppendMenuW(zoomMenu, MF_STRING | (fit_kind == 2 ? MF_CHECKED : 0), CMD_FIT_WIDTH, L"描画領域の幅にフィット");
    AppendMenuW(zoomMenu, MF_STRING | (fit_kind == 3 ? MF_CHECKED : 0), CMD_FIT_HEIGHT, L"描画領域の高さにフィット");
    AppendMenuW(zoomMenu, MF_STRING | (fit_kind == 4 ? MF_CHECKED : 0), CMD_FIT_COVER, L"描画領域を埋める (カバー)");
    AppendMenuW(zoomMenu, MF_STRING | (fit_kind == 5 ? MF_CHECKED : 0), CMD_FIT_NO_UPSCALE, L"縮小のみフィット (等倍上限)");
    AppendMenuW(zoomMenu, MF_SEPARATOR, 0, NULL);
    AppendMenuW(zoomMenu, MF_STRING, CMD_ACTUAL_SIZE, L"実寸 (100%)\t1");
    AppendMenuW(zoomMenu, MF_STRING, CMD_ZOOM_IN, L"ズームイン\t+");
    AppendMenuW(zoomMenu, MF_STRING, CMD_ZOOM_OUT, L"ズームアウト\t-");
    AppendMenuW(menu, MF_POPUP, (UINT_PTR)zoomMenu, L"ズーム (描画領域基準)");
    AppendMenuW(menu, MF_SEPARATOR, 0, NULL);

    HMENU sortMenu = CreatePopupMenu();
    AppendMenuW(sortMenu, MF_STRING | (sort_by == 0 ? MF_CHECKED : 0), CMD_SORT_NAME, L"名前 (自然順)");
    AppendMenuW(sortMenu, MF_STRING | (sort_by == 1 ? MF_CHECKED : 0), CMD_SORT_MTIME, L"更新日時");
    AppendMenuW(sortMenu, MF_STRING | (sort_by == 2 ? MF_CHECKED : 0), CMD_SORT_SIZE, L"ファイルサイズ");
    AppendMenuW(sortMenu, MF_SEPARATOR, 0, NULL);
    AppendMenuW(sortMenu, MF_STRING | (sort_desc ? MF_CHECKED : 0), CMD_SORT_DESC, L"降順");
    AppendMenuW(menu, MF_POPUP, (UINT_PTR)sortMenu, L"並べ替え");
    AppendMenuW(menu, MF_SEPARATOR, 0, NULL);
    AppendMenuW(menu, MF_STRING, CMD_SETTINGS, L"キー・マウス割り当て設定...\tCtrl+,");

    POINT pt = { x, y };
    ClientToScreen(g_hwnd, &pt);
    TrackPopupMenu(menu, TPM_RIGHTBUTTON, pt.x, pt.y, 0, g_hwnd, NULL);
    DestroyMenu(menu);
}

static int read_frame_delay_ms(IWICBitmapFrameDecode* frame) {
    IWICMetadataQueryReader* qr = NULL;
    if (FAILED(frame->GetMetadataQueryReader(&qr)) || !qr) return 100;
    PROPVARIANT pv;
    PropVariantInit(&pv);
    int delay_ms = 100;
    if (SUCCEEDED(qr->GetMetadataByName(L"/grctlext/Delay", &pv))) {
        if (pv.vt == VT_UI2 && pv.uiVal > 0) {
            delay_ms = (int)pv.uiVal * 10;
            if (delay_ms < 20) delay_ms = 20;
        }
        PropVariantClear(&pv);
    }
    qr->Release();
    return delay_ms;
}

extern "C" ImgvDecodedImage imgv_decode_memory(const void* data, int size, int max_side, int frame_index) {
    ImgvDecodedImage res = {};
    if (!data || size <= 0) {
        res.error_code = 1;
        return res;
    }

    HRESULT hrInit = CoInitializeEx(NULL, COINIT_APARTMENTTHREADED);
    int needUninit = (hrInit == S_OK || hrInit == S_FALSE);

    IWICImagingFactory* wic = NULL;
    HRESULT hr = CoCreateInstance(CLSID_WICImagingFactory, NULL, CLSCTX_INPROC_SERVER, IID_PPV_ARGS(&wic));
    if (FAILED(hr) || !wic) {
        if (needUninit) CoUninitialize();
        res.error_code = 1;
        return res;
    }

    IStream* memStream = SHCreateMemStream((const BYTE*)data, (UINT)size);
    if (!memStream) {
        wic->Release();
        if (needUninit) CoUninitialize();
        res.error_code = 1;
        return res;
    }

    IWICBitmapDecoder* decoder = NULL;
    hr = wic->CreateDecoderFromStream(memStream, NULL, WICDecodeMetadataCacheOnDemand, &decoder);
    if (FAILED(hr) || !decoder) {
        memStream->Release();
        wic->Release();
        if (needUninit) CoUninitialize();
        res.error_code = (hr == WINCODEC_ERR_COMPONENTNOTFOUND) ? 2 : 1;
        return res;
    }

    UINT frameCount = 1;
    decoder->GetFrameCount(&frameCount);
    if (frameCount == 0) frameCount = 1;
    res.frame_count = (int)frameCount;
    if (frame_index < 0 || (UINT)frame_index >= frameCount) frame_index = 0;

    IWICBitmapFrameDecode* frame = NULL;
    hr = decoder->GetFrame((UINT)frame_index, &frame);
    if (FAILED(hr) || !frame) {
        decoder->Release();
        memStream->Release();
        wic->Release();
        if (needUninit) CoUninitialize();
        res.error_code = 1;
        return res;
    }

    res.delay_ms = (frameCount > 1) ? read_frame_delay_ms(frame) : 0;

    UINT origW = 0, origH = 0;
    frame->GetSize(&origW, &origH);
    if (origW == 0 || origH == 0) {
        frame->Release();
        decoder->Release();
        memStream->Release();
        wic->Release();
        if (needUninit) CoUninitialize();
        res.error_code = 1;
        return res;
    }

    // Apply EXIF Orientation if present.
    IWICBitmapSource* source = frame;
    source->AddRef();
    WICBitmapTransformOptions opt = WICBitmapTransformRotate0;
    IWICMetadataQueryReader* qr = NULL;
    if (SUCCEEDED(frame->GetMetadataQueryReader(&qr)) && qr) {
        PROPVARIANT pv;
        PropVariantInit(&pv);
        if (SUCCEEDED(qr->GetMetadataByName(L"/app1/ifd/{ushort=274}", &pv)) && pv.vt == VT_UI2) {
            switch (pv.uiVal) {
            case 2: opt = WICBitmapTransformFlipHorizontal; break;
            case 3: opt = WICBitmapTransformRotate180; break;
            case 4: opt = WICBitmapTransformFlipVertical; break;
            case 5: opt = (WICBitmapTransformOptions)(WICBitmapTransformRotate90 | WICBitmapTransformFlipHorizontal); break;
            case 6: opt = WICBitmapTransformRotate90; break;
            case 7: opt = (WICBitmapTransformOptions)(WICBitmapTransformRotate270 | WICBitmapTransformFlipHorizontal); break;
            case 8: opt = WICBitmapTransformRotate270; break;
            }
        }
        PropVariantClear(&pv);
        qr->Release();
    }

    if (opt != WICBitmapTransformRotate0) {
        IWICBitmapFlipRotator* rot = NULL;
        if (SUCCEEDED(wic->CreateBitmapFlipRotator(&rot)) && rot) {
            if (SUCCEEDED(rot->Initialize(source, opt))) {
                source->Release();
                source = rot;
            } else {
                rot->Release();
            }
        }
    }

    UINT srcW = 0, srcH = 0;
    source->GetSize(&srcW, &srcH);
    UINT outW = srcW, outH = srcH;

    if (max_side > 0 && (srcW > (UINT)max_side || srcH > (UINT)max_side)) {
        if (srcW >= srcH) {
            outW = (UINT)max_side;
            outH = (UINT)((double)srcH * (double)max_side / (double)srcW + 0.5);
        } else {
            outH = (UINT)max_side;
            outW = (UINT)((double)srcW * (double)max_side / (double)srcH + 0.5);
        }
        if (outW == 0) outW = 1;
        if (outH == 0) outH = 1;
        IWICBitmapScaler* scaler = NULL;
        if (SUCCEEDED(wic->CreateBitmapScaler(&scaler)) && scaler) {
            if (SUCCEEDED(scaler->Initialize(source, outW, outH, WICBitmapInterpolationModeFant))) {
                source->Release();
                source = scaler;
            } else {
                scaler->Release();
            }
        }
    }

    IWICFormatConverter* conv = NULL;
    hr = wic->CreateFormatConverter(&conv);
    if (SUCCEEDED(hr) && conv) {
        hr = conv->Initialize(source, GUID_WICPixelFormat32bppPBGRA, WICBitmapDitherTypeNone, NULL, 0.0, WICBitmapPaletteTypeCustom);
    }

    if (SUCCEEDED(hr) && conv) {
        int stride = (int)outW * 4;
        size_t bufSize = (size_t)stride * (size_t)outH;
        void* buf = malloc(bufSize);
        if (buf) {
            hr = conv->CopyPixels(NULL, (UINT)stride, (UINT)bufSize, (BYTE*)buf);
            if (SUCCEEDED(hr)) {
                res.pixels = buf;
                res.width = (int)outW;
                res.height = (int)outH;
                res.stride = stride;
                res.error_code = 0;
            } else {
                free(buf);
                res.error_code = 1;
            }
        } else {
            res.error_code = 1;
        }
    } else {
        res.error_code = 1;
    }

    if (conv) conv->Release();
    source->Release();
    frame->Release();
    decoder->Release();
    memStream->Release();
    wic->Release();
    if (needUninit) CoUninitialize();
    return res;
}

extern "C" void imgv_free_pixels(void* ptr) {
    if (ptr) free(ptr);
}

extern "C" void* imgv_d2d_create_bitmap(const void* pixels, int width, int height, int stride) {
    if (!pixels || width <= 0 || height <= 0) return NULL;
    if (FAILED(ensure_render_target())) return NULL;
    D2D1_BITMAP_PROPERTIES props = D2D1::BitmapProperties(
        D2D1::PixelFormat(DXGI_FORMAT_B8G8R8A8_UNORM, D2D1_ALPHA_MODE_PREMULTIPLIED)
    );
    ID2D1Bitmap* bmp = NULL;
    HRESULT hr = g_rt->CreateBitmap(D2D1::SizeU((UINT32)width, (UINT32)height), pixels, (UINT32)stride, props, &bmp);
    if (FAILED(hr)) return NULL;
    return (void*)bmp;
}

extern "C" void imgv_d2d_release_bitmap(void* bmp) {
    if (bmp) ((ID2D1Bitmap*)bmp)->Release();
}

extern "C" int imgv_d2d_begin_draw(void) {
    if (FAILED(ensure_render_target())) return -1;
    g_rt->BeginDraw();
    return 0;
}

extern "C" void imgv_d2d_end_draw(void) {
    if (!g_rt) return;
    HRESULT hr = g_rt->EndDraw();
    if (hr == D2DERR_RECREATE_TARGET) {
        release_render_target();
    }
}

extern "C" void imgv_d2d_clear(uint32_t argb) {
    if (!g_rt) return;
    g_rt->Clear(argb_to_color(argb));
}

extern "C" void imgv_d2d_fill_rect(float x, float y, float w, float h, uint32_t argb) {
    if (!g_rt || !g_brush || w <= 0 || h <= 0) return;
    g_brush->SetColor(argb_to_color(argb));
    g_rt->FillRectangle(D2D1::RectF(x, y, x + w, y + h), g_brush);
}

extern "C" void imgv_d2d_draw_rect(float x, float y, float w, float h, uint32_t argb, float stroke) {
    if (!g_rt || !g_brush || w <= 0 || h <= 0) return;
    g_brush->SetColor(argb_to_color(argb));
    g_rt->DrawRectangle(D2D1::RectF(x, y, x + w, y + h), g_brush, stroke);
}

extern "C" void imgv_d2d_fill_rounded_rect(float x, float y, float w, float h, float r, uint32_t argb) {
    if (!g_rt || !g_brush || w <= 0 || h <= 0) return;
    g_brush->SetColor(argb_to_color(argb));
    g_rt->FillRoundedRectangle(D2D1::RoundedRect(D2D1::RectF(x, y, x + w, y + h), r, r), g_brush);
}

extern "C" void imgv_d2d_draw_checkerboard(float x, float y, float w, float h, float tile, uint32_t c1, uint32_t c2) {
    if (!g_rt || !g_brush || w <= 0 || h <= 0 || tile < 2) return;
    g_brush->SetColor(argb_to_color(c1));
    g_rt->FillRectangle(D2D1::RectF(x, y, x + w, y + h), g_brush);
    g_brush->SetColor(argb_to_color(c2));
    int rows = (int)(h / tile) + 1;
    int cols = (int)(w / tile) + 1;
    for (int r = 0; r < rows; r++) {
        for (int c = (r & 1); c < cols; c += 2) {
            float rx = x + c * tile;
            float ry = y + r * tile;
            float rw = (rx + tile > x + w) ? (x + w - rx) : tile;
            float rh = (ry + tile > y + h) ? (y + h - ry) : tile;
            if (rw > 0 && rh > 0) {
                g_rt->FillRectangle(D2D1::RectF(rx, ry, rx + rw, ry + rh), g_brush);
            }
        }
    }
}

extern "C" void imgv_d2d_push_clip(float x, float y, float w, float h) {
    if (!g_rt) return;
    g_rt->PushAxisAlignedClip(D2D1::RectF(x, y, x + w, y + h), D2D1_ANTIALIAS_MODE_ALIASED);
}

extern "C" void imgv_d2d_pop_clip(void) {
    if (!g_rt) return;
    g_rt->PopAxisAlignedClip();
}

extern "C" void imgv_d2d_draw_bitmap_transformed(void* bmp,
                                                 float cx, float cy,
                                                 float draw_w, float draw_h,
                                                 float rotate_deg,
                                                 int flip_h,
                                                 int flip_v,
                                                 int smooth,
                                                 float opacity) {
    if (!g_rt || !bmp || draw_w <= 0 || draw_h <= 0) return;
    ID2D1Bitmap* b = (ID2D1Bitmap*)bmp;

    D2D1::Matrix3x2F mat = D2D1::Matrix3x2F::Identity();
    if (flip_h || flip_v) {
        mat = mat * D2D1::Matrix3x2F::Scale(flip_h ? -1.0f : 1.0f, flip_v ? -1.0f : 1.0f, D2D1::Point2F(cx, cy));
    }
    if (rotate_deg != 0.0f) {
        mat = mat * D2D1::Matrix3x2F::Rotation(rotate_deg, D2D1::Point2F(cx, cy));
    }
    g_rt->SetTransform(mat);
    D2D1_RECT_F dst = D2D1::RectF(cx - draw_w * 0.5f, cy - draw_h * 0.5f, cx + draw_w * 0.5f, cy + draw_h * 0.5f);
    D2D1_BITMAP_INTERPOLATION_MODE mode = smooth ? D2D1_BITMAP_INTERPOLATION_MODE_LINEAR : D2D1_BITMAP_INTERPOLATION_MODE_NEAREST_NEIGHBOR;
    g_rt->DrawBitmap(b, dst, opacity, mode);
    g_rt->SetTransform(D2D1::Matrix3x2F::Identity());
}

extern "C" void imgv_d2d_draw_bitmap_fit(void* bmp, float x, float y, float w, float h, int crop_fill, int smooth, float opacity) {
    if (!g_rt || !bmp || w <= 0 || h <= 0) return;
    ID2D1Bitmap* b = (ID2D1Bitmap*)bmp;
    D2D1_SIZE_F sz = b->GetSize();
    if (sz.width <= 0 || sz.height <= 0) return;

    float sx = w / sz.width;
    float sy = h / sz.height;
    float sc = crop_fill ? (sx > sy ? sx : sy) : (sx < sy ? sx : sy);

    D2D1_BITMAP_INTERPOLATION_MODE mode = smooth ? D2D1_BITMAP_INTERPOLATION_MODE_LINEAR : D2D1_BITMAP_INTERPOLATION_MODE_NEAREST_NEIGHBOR;
    if (crop_fill) {
        float srcW = w / sc;
        float srcH = h / sc;
        float srcX = (sz.width - srcW) * 0.5f;
        float srcY = (sz.height - srcH) * 0.5f;
        g_rt->DrawBitmap(b, D2D1::RectF(x, y, x + w, y + h), opacity, mode,
                         D2D1::RectF(srcX, srcY, srcX + srcW, srcY + srcH));
    } else {
        float dw = sz.width * sc;
        float dh = sz.height * sc;
        float dx = x + (w - dw) * 0.5f;
        float dy = y + (h - dh) * 0.5f;
        g_rt->DrawBitmap(b, D2D1::RectF(dx, dy, dx + dw, dy + dh), opacity, mode);
    }
}

extern "C" void imgv_d2d_draw_text(const char* utf8,
                                   float x, float y, float w, float h,
                                   float font_size,
                                   uint32_t argb,
                                   int align,
                                   int valign,
                                   int wrap,
                                   int bold) {
    if (!g_rt || !g_brush || !g_dwrite || !utf8 || !*utf8 || w <= 0 || h <= 0) return;
    std::wstring ws = utf8_to_wide(utf8);
    if (ws.empty()) return;

    IDWriteTextFormat* fmt = NULL;
    HRESULT hr = g_dwrite->CreateTextFormat(
        L"Yu Gothic UI",
        NULL,
        bold ? DWRITE_FONT_WEIGHT_SEMI_BOLD : DWRITE_FONT_WEIGHT_NORMAL,
        DWRITE_FONT_STYLE_NORMAL,
        DWRITE_FONT_STRETCH_NORMAL,
        font_size,
        L"ja-jp",
        &fmt
    );
    if (FAILED(hr) || !fmt) return;

    fmt->SetTextAlignment(align == 1 ? DWRITE_TEXT_ALIGNMENT_CENTER : (align == 2 ? DWRITE_TEXT_ALIGNMENT_TRAILING : DWRITE_TEXT_ALIGNMENT_LEADING));
    fmt->SetParagraphAlignment(valign == 1 ? DWRITE_PARAGRAPH_ALIGNMENT_CENTER : (valign == 2 ? DWRITE_PARAGRAPH_ALIGNMENT_FAR : DWRITE_PARAGRAPH_ALIGNMENT_NEAR));
    fmt->SetWordWrapping(wrap ? DWRITE_WORD_WRAPPING_WRAP : DWRITE_WORD_WRAPPING_NO_WRAP);

    g_brush->SetColor(argb_to_color(argb));
    g_rt->DrawText(ws.c_str(), (UINT32)ws.size(), fmt, D2D1::RectF(x, y, x + w, y + h), g_brush, D2D1_DRAW_TEXT_OPTIONS_CLIP);
    fmt->Release();
}
