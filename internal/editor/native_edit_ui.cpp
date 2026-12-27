// Generated with AI assistance (Gemini Helium (Medium)).
#ifndef UNICODE
#define UNICODE
#endif
#ifndef _UNICODE
#define _UNICODE
#endif
#define WIN32_LEAN_AND_MEAN
#define NOMINMAX

#include "native_edit_ui.h"

#include <windows.h>
#include <windowsx.h>
#include <commctrl.h>
#include <shellapi.h>
#include <shlwapi.h>
#include <d2d1.h>
#include <dwrite.h>
#include <wincodec.h>
#include <stdlib.h>
#include <string.h>
#include <string>
#include <algorithm>

extern "C" {
void goEditAction(int action, int arg);
void goEditCropChanged(int active, int x, int y, int w, int h);
void goEditDropFile(char* path);
}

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

static std::string wide_to_utf8(const std::wstring& w) {
    if (w.empty()) return "";
    int n = WideCharToMultiByte(CP_UTF8, 0, w.c_str(), -1, NULL, 0, NULL, NULL);
    if (n <= 1) return "";
    std::string s(n - 1, 0);
    WideCharToMultiByte(CP_UTF8, 0, w.c_str(), -1, &s[0], n, NULL, NULL);
    return s;
}

static WICBitmapTransformOptions make_rot_flip(int rotDeg, int flipH, int flipV) {
    int r = ((rotDeg % 360) + 360) % 360;
    WICBitmapTransformOptions opt = WICBitmapTransformRotate0;
    if (r == 90) opt = WICBitmapTransformRotate90;
    else if (r == 180) opt = WICBitmapTransformRotate180;
    else if (r == 270) opt = WICBitmapTransformRotate270;
    if (flipH) opt = (WICBitmapTransformOptions)(opt | WICBitmapTransformFlipHorizontal);
    if (flipV) opt = (WICBitmapTransformOptions)(opt | WICBitmapTransformFlipVertical);
    return opt;
}

static WICBitmapTransformOptions read_exif_orientation(IWICBitmapFrameDecode* frame) {
    IWICMetadataQueryReader* qr = NULL;
    if (FAILED(frame->GetMetadataQueryReader(&qr)) || !qr) return WICBitmapTransformRotate0;
    PROPVARIANT pv;
    PropVariantInit(&pv);
    WICBitmapTransformOptions opt = WICBitmapTransformRotate0;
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
    return opt;
}

static GUID format_to_clsid(int fmt) {
    switch (fmt) {
    case 1: return GUID_ContainerFormatPng;
    case 2: return GUID_ContainerFormatBmp;
    case 3: return GUID_ContainerFormatTiff;
    case 4: return GUID_ContainerFormatWebp;
    default: return GUID_ContainerFormatJpeg;
    }
}

extern "C" void imgv_edit_free(void* ptr) {
    if (ptr) free(ptr);
}

extern "C" ImgvPreviewImage imgv_edit_decode_preview(const void* src_data, int src_size, int rotate_deg, int flip_h, int flip_v, int max_side) {
    ImgvPreviewImage res = {};
    if (!src_data || src_size <= 0) { res.error_code = 1; return res; }

    HRESULT hrInit = CoInitializeEx(NULL, COINIT_APARTMENTTHREADED);
    int needUninit = (hrInit == S_OK || hrInit == S_FALSE);

    IWICImagingFactory* wic = NULL;
    if (FAILED(CoCreateInstance(CLSID_WICImagingFactory, NULL, CLSCTX_INPROC_SERVER, IID_PPV_ARGS(&wic))) || !wic) {
        if (needUninit) CoUninitialize();
        res.error_code = 1; return res;
    }
    IStream* mem = SHCreateMemStream((const BYTE*)src_data, (UINT)src_size);
    IWICBitmapDecoder* dec = NULL;
    HRESULT hr = mem ? wic->CreateDecoderFromStream(mem, NULL, WICDecodeMetadataCacheOnDemand, &dec) : E_FAIL;
    if (FAILED(hr) || !dec) {
        if (mem) mem->Release();
        wic->Release();
        if (needUninit) CoUninitialize();
        res.error_code = (hr == WINCODEC_ERR_COMPONENTNOTFOUND) ? 2 : 1;
        return res;
    }

    IWICBitmapFrameDecode* frame = NULL;
    hr = dec->GetFrame(0, &frame);
    if (FAILED(hr) || !frame) {
        dec->Release(); mem->Release(); wic->Release();
        if (needUninit) CoUninitialize();
        res.error_code = 1; return res;
    }

    IWICBitmapSource* source = frame;
    source->AddRef();

    WICBitmapTransformOptions orient = read_exif_orientation(frame);
    if (orient != WICBitmapTransformRotate0) {
        IWICBitmapFlipRotator* rot = NULL;
        if (SUCCEEDED(wic->CreateBitmapFlipRotator(&rot)) && SUCCEEDED(rot->Initialize(source, orient))) {
            source->Release(); source = rot;
        } else if (rot) rot->Release();
    }

    WICBitmapTransformOptions userOpt = make_rot_flip(rotate_deg, flip_h, flip_v);
    if (userOpt != WICBitmapTransformRotate0) {
        IWICBitmapFlipRotator* rot = NULL;
        if (SUCCEEDED(wic->CreateBitmapFlipRotator(&rot)) && SUCCEEDED(rot->Initialize(source, userOpt))) {
            source->Release(); source = rot;
        } else if (rot) rot->Release();
    }

    UINT origW = 0, origH = 0;
    source->GetSize(&origW, &origH);
    res.orig_w = (int)origW;
    res.orig_h = (int)origH;

    UINT outW = origW, outH = origH;
    if (max_side > 0 && (origW > (UINT)max_side || origH > (UINT)max_side)) {
        if (origW >= origH) {
            outW = (UINT)max_side;
            outH = std::max(1u, (UINT)((double)origH * max_side / origW + 0.5));
        } else {
            outH = (UINT)max_side;
            outW = std::max(1u, (UINT)((double)origW * max_side / origH + 0.5));
        }
        IWICBitmapScaler* scaler = NULL;
        if (SUCCEEDED(wic->CreateBitmapScaler(&scaler)) && SUCCEEDED(scaler->Initialize(source, outW, outH, WICBitmapInterpolationModeFant))) {
            source->Release(); source = scaler;
        } else if (scaler) scaler->Release();
    }

    IWICFormatConverter* conv = NULL;
    hr = wic->CreateFormatConverter(&conv);
    if (SUCCEEDED(hr) && SUCCEEDED(conv->Initialize(source, GUID_WICPixelFormat32bppPBGRA, WICBitmapDitherTypeNone, NULL, 0.0, WICBitmapPaletteTypeCustom))) {
        int stride = (int)outW * 4;
        size_t sz = (size_t)stride * outH;
        void* buf = malloc(sz);
        if (buf && SUCCEEDED(conv->CopyPixels(NULL, stride, (UINT)sz, (BYTE*)buf))) {
            res.pixels = buf;
            res.width = (int)outW;
            res.height = (int)outH;
            res.stride = stride;
            res.error_code = 0;
        } else {
            if (buf) free(buf);
            res.error_code = 1;
        }
    } else {
        res.error_code = 1;
    }

    if (conv) conv->Release();
    source->Release();
    frame->Release();
    dec->Release();
    mem->Release();
    wic->Release();
    if (needUninit) CoUninitialize();
    return res;
}

extern "C" ImgvEncodedResult imgv_edit_transform_encode(const void* src_data, int src_size, const ImgvTransformSpec* spec) {
    ImgvEncodedResult res = {};
    if (!src_data || src_size <= 0 || !spec) { res.error_code = 1; return res; }

    HRESULT hrInit = CoInitializeEx(NULL, COINIT_APARTMENTTHREADED);
    int needUninit = (hrInit == S_OK || hrInit == S_FALSE);

    IWICImagingFactory* wic = NULL;
    if (FAILED(CoCreateInstance(CLSID_WICImagingFactory, NULL, CLSCTX_INPROC_SERVER, IID_PPV_ARGS(&wic))) || !wic) {
        if (needUninit) CoUninitialize();
        res.error_code = 1; return res;
    }

    IStream* memIn = SHCreateMemStream((const BYTE*)src_data, (UINT)src_size);
    IWICBitmapDecoder* dec = NULL;
    HRESULT hr = memIn ? wic->CreateDecoderFromStream(memIn, NULL, WICDecodeMetadataCacheOnDemand, &dec) : E_FAIL;
    if (FAILED(hr) || !dec) {
        if (memIn) memIn->Release();
        wic->Release();
        if (needUninit) CoUninitialize();
        res.error_code = 1; return res;
    }

    IWICBitmapFrameDecode* frame = NULL;
    hr = dec->GetFrame(0, &frame);
    if (FAILED(hr) || !frame) {
        dec->Release(); memIn->Release(); wic->Release();
        if (needUninit) CoUninitialize();
        res.error_code = 1; return res;
    }

    IWICBitmapSource* source = frame;
    source->AddRef();

    WICBitmapTransformOptions orient = read_exif_orientation(frame);
    if (orient != WICBitmapTransformRotate0) {
        IWICBitmapFlipRotator* rot = NULL;
        if (SUCCEEDED(wic->CreateBitmapFlipRotator(&rot)) && SUCCEEDED(rot->Initialize(source, orient))) {
            source->Release(); source = rot;
        } else if (rot) rot->Release();
    }

    WICBitmapTransformOptions userOpt = make_rot_flip(spec->rotate_deg, spec->flip_h, spec->flip_v);
    if (userOpt != WICBitmapTransformRotate0) {
        IWICBitmapFlipRotator* rot = NULL;
        if (SUCCEEDED(wic->CreateBitmapFlipRotator(&rot)) && SUCCEEDED(rot->Initialize(source, userOpt))) {
            source->Release(); source = rot;
        } else if (rot) rot->Release();
    }

    UINT cw = 0, ch = 0;
    source->GetSize(&cw, &ch);

    // Crop
    if (spec->crop_w > 0 && spec->crop_h > 0) {
        int x = std::max(0, spec->crop_x);
        int y = std::max(0, spec->crop_y);
        int w = std::min(spec->crop_w, (int)cw - x);
        int h = std::min(spec->crop_h, (int)ch - y);
        if (w > 0 && h > 0) {
            IWICBitmapClipper* clipper = NULL;
            WICRect rect = { x, y, w, h };
            if (SUCCEEDED(wic->CreateBitmapClipper(&clipper)) && SUCCEEDED(clipper->Initialize(source, &rect))) {
                source->Release(); source = clipper;
                cw = (UINT)w; ch = (UINT)h;
            } else if (clipper) clipper->Release();
        }
    }

    // Resize
    if (spec->target_w > 0 && spec->target_h > 0 && ((UINT)spec->target_w != cw || (UINT)spec->target_h != ch)) {
        WICBitmapInterpolationMode mode = WICBitmapInterpolationModeFant;
        if (spec->interp == 1) mode = WICBitmapInterpolationModeLinear;
        else if (spec->interp == 2) mode = WICBitmapInterpolationModeNearestNeighbor;
        IWICBitmapScaler* scaler = NULL;
        if (SUCCEEDED(wic->CreateBitmapScaler(&scaler)) &&
            SUCCEEDED(scaler->Initialize(source, (UINT)spec->target_w, (UINT)spec->target_h, mode))) {
            source->Release(); source = scaler;
            cw = (UINT)spec->target_w; ch = (UINT)spec->target_h;
        } else if (scaler) scaler->Release();
    }

    res.width = (int)cw;
    res.height = (int)ch;

    // Create output encoder
    GUID container = format_to_clsid(spec->format);
    IWICBitmapEncoder* enc = NULL;
    hr = wic->CreateEncoder(container, NULL, &enc);
    if (FAILED(hr) || !enc) {
        source->Release(); frame->Release(); dec->Release(); memIn->Release(); wic->Release();
        if (needUninit) CoUninitialize();
        res.error_code = (spec->format == 4) ? 2 : 1;
        return res;
    }

    IStream* memOut = SHCreateMemStream(NULL, 0);
    hr = memOut ? enc->Initialize(memOut, WICBitmapEncoderNoCache) : E_FAIL;

    IWICBitmapFrameEncode* encFrame = NULL;
    IPropertyBag2* props = NULL;
    if (SUCCEEDED(hr)) hr = enc->CreateNewFrame(&encFrame, &props);

    if (SUCCEEDED(hr) && props && (spec->format == 0 || spec->format == 4)) {
        PROPBAG2 option = {};
        option.pstrName = (LPOLESTR)L"ImageQuality";
        VARIANT val;
        VariantInit(&val);
        val.vt = VT_R4;
        float q = spec->quality / 100.0f;
        if (q < 0.01f) q = 0.01f;
        if (q > 1.0f) q = 1.0f;
        val.fltVal = q;
        props->Write(1, &option, &val);
    }

    if (SUCCEEDED(hr)) hr = encFrame->Initialize(props);
    if (SUCCEEDED(hr)) hr = encFrame->SetSize(cw, ch);

    if (SUCCEEDED(hr)) {
        WICPixelFormatGUID pf = (spec->format == 0 || spec->format == 2)
            ? GUID_WICPixelFormat24bppBGR
            : GUID_WICPixelFormat32bppBGRA;
        encFrame->SetPixelFormat(&pf);

        IWICFormatConverter* conv = NULL;
        hr = wic->CreateFormatConverter(&conv);
        if (SUCCEEDED(hr)) {
            hr = conv->Initialize(source, pf, WICBitmapDitherTypeNone, NULL, 0.0, WICBitmapPaletteTypeCustom);
        }
        if (SUCCEEDED(hr)) {
            hr = encFrame->WriteSource(conv, NULL);
        }
        if (conv) conv->Release();
    }

    if (SUCCEEDED(hr)) hr = encFrame->Commit();
    if (SUCCEEDED(hr)) hr = enc->Commit();

    if (SUCCEEDED(hr) && memOut) {
        STATSTG st = {};
        if (SUCCEEDED(memOut->Stat(&st, STATFLAG_NONAME))) {
            size_t sz = (size_t)st.cbSize.QuadPart;
            void* buf = malloc(sz);
            if (buf) {
                LARGE_INTEGER zero = {};
                memOut->Seek(zero, STREAM_SEEK_SET, NULL);
                ULONG readBytes = 0;
                if (SUCCEEDED(memOut->Read(buf, (ULONG)sz, &readBytes))) {
                    res.data = buf;
                    res.size = (size_t)readBytes;
                    res.error_code = 0;
                } else {
                    free(buf);
                    res.error_code = 1;
                }
            }
        }
    } else {
        res.error_code = (spec->format == 4 && hr == WINCODEC_ERR_COMPONENTNOTFOUND) ? 2 : 1;
    }

    if (props) props->Release();
    if (encFrame) encFrame->Release();
    if (memOut) memOut->Release();
    enc->Release();
    source->Release();
    frame->Release();
    dec->Release();
    memIn->Release();
    wic->Release();
    if (needUninit) CoUninitialize();
    return res;
}

// ============================================================
// Native Editor Window (Direct2D Canvas + Win32 Right Panel)
// ============================================================
static const int PANEL_W = 316;

enum {
    ID_BTN_MODE_SINGLE = 3001,
    ID_BTN_MODE_BATCH,
    ID_BTN_ROT_L,
    ID_BTN_ROT_R,
    ID_BTN_FLIP_H,
    ID_BTN_FLIP_V,
    ID_CMB_ASPECT,
    ID_BTN_CROP_RESET,
    ID_CMB_RESIZE_MODE,
    ID_EDT_WIDTH,
    ID_EDT_HEIGHT,
    ID_EDT_PERCENT,
    ID_EDT_LONGEDGE,
    ID_CHK_KEEP_ASPECT,
    ID_CMB_INTERP,
    ID_CMB_FORMAT,
    ID_EDT_QUALITY,
    ID_CHK_KEEP_EXIF,
    ID_CMB_SAVE_MODE,
    ID_EDT_SUFFIX,
    ID_EDT_OUTFOLDER,
    ID_BTN_PICK_FOLDER,
    ID_BTN_OPEN_FILE,
    ID_BTN_SAVE,
    ID_BTN_SAVE_AS,
    ID_BTN_BATCH_ADD_FILES,
    ID_BTN_BATCH_ADD_FOLDER,
    ID_BTN_BATCH_CLEAR,
    ID_BTN_BATCH_RUN,
    ID_LBL_OUT_INFO,
    ID_LBL_BATCH_INFO,
    ID_LBL_STATUS,
};

static HWND g_hwnd = NULL;
static HWND g_canvas = NULL;
static HFONT g_font = NULL;

static ID2D1Factory*          g_d2d = NULL;
static ID2D1HwndRenderTarget* g_rt = NULL;
static ID2D1SolidColorBrush*  g_brush = NULL;
static IDWriteFactory*        g_dwrite = NULL;
static ID2D1Bitmap*           g_bmp = NULL;

static int g_origW = 0, g_origH = 0;
static int g_cropActive = 0;
static int g_cropX = 0, g_cropY = 0, g_cropW = 0, g_cropH = 0;
static int g_mode = 0;
static int g_updating = 0;

// Canvas image placement rect (in canvas client coords)
static float g_imgX = 0, g_imgY = 0, g_imgW = 0, g_imgH = 0;
// Crop drag state: 0=none, 1=new, 2=move, 3..10=handles (TL,T,TR,R,BR,B,BL,L)
static int g_dragMode = 0;
static int g_dragSX = 0, g_dragSY = 0;
static int g_origCX = 0, g_origCY = 0, g_origCW = 0, g_origCH = 0;
static int g_aspectPreset = 0; // 0=free,1=1:1,2=4:3,3=3:2,4=16:9,5=9:16

static HWND g_ctl[64] = {};
static HWND g_btnSingle, g_btnBatch, g_btnRotL, g_btnRotR, g_btnFlipH, g_btnFlipV;
static HWND g_cmbAspect, g_btnCropReset, g_cmbResize, g_edtW, g_edtH, g_edtPct, g_edtLong, g_chkAspect, g_cmbInterp;
static HWND g_cmbFormat, g_edtQuality, g_chkExif, g_cmbSaveMode, g_edtSuffix, g_edtOutFolder, g_btnPickFolder;
static HWND g_btnOpen, g_btnSave, g_btnSaveAs;
static HWND g_btnBatchFiles, g_btnBatchFolder, g_btnBatchClear, g_btnBatchRun;
static HWND g_lblOutInfo, g_lblBatchInfo, g_lblStatus;

static double preset_ratio(int idx) {
    switch (idx) {
    case 1: return 1.0;
    case 2: return 4.0 / 3.0;
    case 3: return 3.0 / 2.0;
    case 4: return 16.0 / 9.0;
    case 5: return 9.0 / 16.0;
    default: return 0.0;
    }
}

static int get_edit_int(HWND h, int defv) {
    wchar_t buf[64] = {};
    GetWindowTextW(h, buf, 63);
    if (!buf[0]) return defv;
    return _wtoi(buf);
}

static void set_edit_int(HWND h, int v) {
    wchar_t buf[64];
    wsprintfW(buf, L"%d", v);
    SetWindowTextW(h, buf);
}

static void release_rt(void) {
    if (g_bmp)   { g_bmp->Release();   g_bmp = NULL; }
    if (g_brush) { g_brush->Release(); g_brush = NULL; }
    if (g_rt)    { g_rt->Release();    g_rt = NULL; }
}

static HRESULT ensure_rt(void) {
    if (g_rt) return S_OK;
    if (!g_canvas || !g_d2d) return E_FAIL;
    RECT rc; GetClientRect(g_canvas, &rc);
    UINT32 w = rc.right > rc.left ? (UINT32)(rc.right - rc.left) : 1;
    UINT32 h = rc.bottom > rc.top ? (UINT32)(rc.bottom - rc.top) : 1;
    HRESULT hr = g_d2d->CreateHwndRenderTarget(
        D2D1::RenderTargetProperties(D2D1_RENDER_TARGET_TYPE_DEFAULT, D2D1::PixelFormat(DXGI_FORMAT_B8G8R8A8_UNORM, D2D1_ALPHA_MODE_PREMULTIPLIED), 96.0f, 96.0f),
        D2D1::HwndRenderTargetProperties(g_canvas, D2D1::SizeU(w, h)),
        &g_rt
    );
    if (SUCCEEDED(hr)) hr = g_rt->CreateSolidColorBrush(D2D1::ColorF(1, 1, 1, 1), &g_brush);
    return hr;
}

static void img_to_canvas(int ix, int iy, float* cx, float* cy) {
    if (g_origW <= 0 || g_origH <= 0) { *cx = 0; *cy = 0; return; }
    *cx = g_imgX + (float)ix * (g_imgW / (float)g_origW);
    *cy = g_imgY + (float)iy * (g_imgH / (float)g_origH);
}

static void canvas_to_img(int cx, int cy, int* ix, int* iy) {
    if (g_origW <= 0 || g_origH <= 0 || g_imgW <= 0 || g_imgH <= 0) { *ix = 0; *iy = 0; return; }
    float fx = ((float)cx - g_imgX) * ((float)g_origW / g_imgW);
    float fy = ((float)cy - g_imgY) * ((float)g_origH / g_imgH);
    *ix = std::max(0, std::min(g_origW, (int)(fx + 0.5f)));
    *iy = std::max(0, std::min(g_origH, (int)(fy + 0.5f)));
}

static int hit_test_crop(int mx, int my) {
    if (!g_cropActive || g_cropW <= 0 || g_cropH <= 0) return 1; // new
    float x0, y0, x1, y1;
    img_to_canvas(g_cropX, g_cropY, &x0, &y0);
    img_to_canvas(g_cropX + g_cropW, g_cropY + g_cropH, &x1, &y1);
    float xm = (x0 + x1) * 0.5f, ym = (y0 + y1) * 0.5f;
    const float r = 10.0f;
    auto nearPt = [&](float px, float py) { return abs((float)mx - px) <= r && abs((float)my - py) <= r; };
    if (nearPt(x0, y0)) return 3;
    if (nearPt(xm, y0)) return 4;
    if (nearPt(x1, y0)) return 5;
    if (nearPt(x1, ym)) return 6;
    if (nearPt(x1, y1)) return 7;
    if (nearPt(xm, y1)) return 8;
    if (nearPt(x0, y1)) return 9;
    if (nearPt(x0, ym)) return 10;
    if (mx >= x0 && mx <= x1 && my >= y0 && my <= y1) return 2; // move
    return 1; // new
}

static void render_canvas(void) {
    if (FAILED(ensure_rt())) return;
    RECT rc; GetClientRect(g_canvas, &rc);
    float cw = (float)(rc.right - rc.left);
    float ch = (float)(rc.bottom - rc.top);

    g_rt->BeginDraw();
    g_rt->Clear(D2D1::ColorF(0x12 / 255.0f, 0x12 / 255.0f, 0x14 / 255.0f, 1.0f));

    if (g_bmp && g_origW > 0 && g_origH > 0) {
        float pad = 20.0f;
        float aw = std::max(1.0f, cw - pad * 2);
        float ah = std::max(1.0f, ch - pad * 2);
        float sc = std::min(aw / (float)g_origW, ah / (float)g_origH);
        g_imgW = (float)g_origW * sc;
        g_imgH = (float)g_origH * sc;
        g_imgX = (cw - g_imgW) * 0.5f;
        g_imgY = (ch - g_imgH) * 0.5f;

        g_rt->DrawBitmap(g_bmp, D2D1::RectF(g_imgX, g_imgY, g_imgX + g_imgW, g_imgY + g_imgH), 1.0f, D2D1_BITMAP_INTERPOLATION_MODE_LINEAR);

        if (g_cropActive && g_cropW > 0 && g_cropH > 0) {
            float x0, y0, x1, y1;
            img_to_canvas(g_cropX, g_cropY, &x0, &y0);
            img_to_canvas(g_cropX + g_cropW, g_cropY + g_cropH, &x1, &y1);

            // Dim outside crop
            g_brush->SetColor(D2D1::ColorF(0, 0, 0, 0.58f));
            g_rt->FillRectangle(D2D1::RectF(g_imgX, g_imgY, g_imgX + g_imgW, y0), g_brush);
            g_rt->FillRectangle(D2D1::RectF(g_imgX, y1, g_imgX + g_imgW, g_imgY + g_imgH), g_brush);
            g_rt->FillRectangle(D2D1::RectF(g_imgX, y0, x0, y1), g_brush);
            g_rt->FillRectangle(D2D1::RectF(x1, y0, g_imgX + g_imgW, y1), g_brush);

            // Rule of thirds lines
            g_brush->SetColor(D2D1::ColorF(1, 1, 1, 0.35f));
            float tw = (x1 - x0) / 3.0f, th = (y1 - y0) / 3.0f;
            g_rt->DrawLine(D2D1::Point2F(x0 + tw, y0), D2D1::Point2F(x0 + tw, y1), g_brush, 1.0f);
            g_rt->DrawLine(D2D1::Point2F(x0 + tw * 2, y0), D2D1::Point2F(x0 + tw * 2, y1), g_brush, 1.0f);
            g_rt->DrawLine(D2D1::Point2F(x0, y0 + th), D2D1::Point2F(x1, y0 + th), g_brush, 1.0f);
            g_rt->DrawLine(D2D1::Point2F(x0, y0 + th * 2), D2D1::Point2F(x1, y0 + th * 2), g_brush, 1.0f);

            // Crop border
            g_brush->SetColor(D2D1::ColorF(0.28f, 0.58f, 1.0f, 1.0f));
            g_rt->DrawRectangle(D2D1::RectF(x0, y0, x1, y1), g_brush, 2.0f);

            // 8 handles
            float xm = (x0 + x1) * 0.5f, ym = (y0 + y1) * 0.5f;
            float pts[8][2] = {{x0,y0},{xm,y0},{x1,y0},{x1,ym},{x1,y1},{xm,y1},{x0,y1},{x0,ym}};
            g_brush->SetColor(D2D1::ColorF(1, 1, 1, 1));
            for (int i = 0; i < 8; i++) {
                g_rt->FillRectangle(D2D1::RectF(pts[i][0]-4, pts[i][1]-4, pts[i][0]+4, pts[i][1]+4), g_brush);
            }
        }
    } else if (g_dwrite) {
        IDWriteTextFormat* fmt = NULL;
        if (SUCCEEDED(g_dwrite->CreateTextFormat(L"Yu Gothic UI", NULL, DWRITE_FONT_WEIGHT_NORMAL, DWRITE_FONT_STYLE_NORMAL,
                                                 DWRITE_FONT_STRETCH_NORMAL, 14.0f, L"ja-jp", &fmt))) {
            fmt->SetTextAlignment(DWRITE_TEXT_ALIGNMENT_CENTER);
            fmt->SetParagraphAlignment(DWRITE_PARAGRAPH_ALIGNMENT_CENTER);
            g_brush->SetColor(D2D1::ColorF(0.6f, 0.6f, 0.65f, 1.0f));
            const wchar_t* msg = g_mode == 1
                ? L"一括変換モード\n\nファイル・フォルダをドロップするか、\n右パネルから追加してください。"
                : L"画像ファイルをドラッグ＆ドロップ\nまたは右パネルの「画像を開く...」";
            g_rt->DrawText(msg, (UINT32)wcslen(msg), fmt, D2D1::RectF(16, 16, cw - 16, ch - 16), g_brush);
            fmt->Release();
        }
    }

    if (g_rt->EndDraw() == D2DERR_RECREATE_TARGET) {
        release_rt();
    }
}

static LRESULT CALLBACK CanvasProc(HWND hwnd, UINT msg, WPARAM wp, LPARAM lp) {
    switch (msg) {
    case WM_ERASEBKGND: return 1;
    case WM_PAINT: {
        PAINTSTRUCT ps;
        BeginPaint(hwnd, &ps);
        render_canvas();
        EndPaint(hwnd, &ps);
        return 0;
    }
    case WM_SIZE:
        if (g_rt) g_rt->Resize(D2D1::SizeU(LOWORD(lp), HIWORD(lp)));
        InvalidateRect(hwnd, NULL, FALSE);
        return 0;
    case WM_LBUTTONDOWN: {
        if (g_mode != 0 || g_origW <= 0 || g_origH <= 0) return 0;
        int mx = GET_X_LPARAM(lp), my = GET_Y_LPARAM(lp);
        SetCapture(hwnd);
        g_dragMode = hit_test_crop(mx, my);
        canvas_to_img(mx, my, &g_dragSX, &g_dragSY);
        g_origCX = g_cropX; g_origCY = g_cropY; g_origCW = g_cropW; g_origCH = g_cropH;
        if (g_dragMode == 1) {
            g_cropActive = 1;
            g_cropX = g_dragSX; g_cropY = g_dragSY; g_cropW = 1; g_cropH = 1;
        }
        return 0;
    }
    case WM_MOUSEMOVE: {
        if (!g_dragMode || g_origW <= 0 || g_origH <= 0) return 0;
        int ix, iy;
        canvas_to_img(GET_X_LPARAM(lp), GET_Y_LPARAM(lp), &ix, &iy);
        int dx = ix - g_dragSX, dy = iy - g_dragSY;
        double ratio = preset_ratio(g_aspectPreset);

        if (g_dragMode == 1) {
            int x0 = std::min(g_dragSX, ix), y0 = std::min(g_dragSY, iy);
            int w = std::max(1, abs(ix - g_dragSX)), h = std::max(1, abs(iy - g_dragSY));
            if (ratio > 0) {
                if ((double)w / h > ratio) w = std::max(1, (int)(h * ratio + 0.5));
                else h = std::max(1, (int)(w / ratio + 0.5));
            }
            if (x0 + w > g_origW) w = g_origW - x0;
            if (y0 + h > g_origH) h = g_origH - y0;
            g_cropX = x0; g_cropY = y0; g_cropW = w; g_cropH = h;
        } else if (g_dragMode == 2) {
            g_cropX = std::max(0, std::min(g_origW - g_origCW, g_origCX + dx));
            g_cropY = std::max(0, std::min(g_origH - g_origCH, g_origCY + dy));
        } else {
            int l = g_origCX, t = g_origCY, r = g_origCX + g_origCW, b = g_origCY + g_origCH;
            if (g_dragMode == 3 || g_dragMode == 9 || g_dragMode == 10) l = std::max(0, std::min(r - 4, g_origCX + dx));
            if (g_dragMode == 5 || g_dragMode == 6 || g_dragMode == 7)  r = std::min(g_origW, std::max(l + 4, g_origCX + g_origCW + dx));
            if (g_dragMode == 3 || g_dragMode == 4 || g_dragMode == 5)  t = std::max(0, std::min(b - 4, g_origCY + dy));
            if (g_dragMode == 7 || g_dragMode == 8 || g_dragMode == 9)  b = std::min(g_origH, std::max(t + 4, g_origCY + g_origCH + dy));
            int nw = r - l, nh = b - t;
            if (ratio > 0) {
                nh = std::max(4, (int)(nw / ratio + 0.5));
                if (t + nh > g_origH) { nh = g_origH - t; nw = std::max(4, (int)(nh * ratio + 0.5)); }
            }
            g_cropX = l; g_cropY = t; g_cropW = nw; g_cropH = nh;
        }
        InvalidateRect(hwnd, NULL, FALSE);
        goEditCropChanged(g_cropActive, g_cropX, g_cropY, g_cropW, g_cropH);
        return 0;
    }
    case WM_LBUTTONUP:
        if (g_dragMode) {
            ReleaseCapture();
            g_dragMode = 0;
            if (g_cropW < 4 || g_cropH < 4) {
                g_cropActive = 0; g_cropW = 0; g_cropH = 0;
            }
            goEditCropChanged(g_cropActive, g_cropX, g_cropY, g_cropW, g_cropH);
            InvalidateRect(hwnd, NULL, FALSE);
        }
        return 0;
    }
    return DefWindowProcW(hwnd, msg, wp, lp);
}

static void update_mode_visibility(void) {
    int single = (g_mode == 0);
    ShowWindow(g_btnRotL, SW_SHOW);
    ShowWindow(g_btnOpen, single ? SW_SHOW : SW_HIDE);
    ShowWindow(g_btnSave, single ? SW_SHOW : SW_HIDE);
    ShowWindow(g_btnSaveAs, single ? SW_SHOW : SW_HIDE);
    ShowWindow(g_cmbAspect, single ? SW_SHOW : SW_HIDE);
    ShowWindow(g_btnCropReset, single ? SW_SHOW : SW_HIDE);

    ShowWindow(g_btnBatchFiles, single ? SW_HIDE : SW_SHOW);
    ShowWindow(g_btnBatchFolder, single ? SW_HIDE : SW_SHOW);
    ShowWindow(g_btnBatchClear, single ? SW_HIDE : SW_SHOW);
    ShowWindow(g_btnBatchRun, single ? SW_HIDE : SW_SHOW);
    ShowWindow(g_lblBatchInfo, single ? SW_HIDE : SW_SHOW);
    InvalidateRect(g_canvas, NULL, FALSE);
}

static void layout_controls(int winW, int winH) {
    int canvasW = std::max(100, winW - PANEL_W);
    MoveWindow(g_canvas, 0, 0, canvasW, winH, TRUE);
    (void)canvasW;
}

static LRESULT CALLBACK MainProc(HWND hwnd, UINT msg, WPARAM wp, LPARAM lp) {
    switch (msg) {
    case WM_SIZE:
        layout_controls(LOWORD(lp), HIWORD(lp));
        return 0;
    case WM_DROPFILES: {
        HDROP hd = (HDROP)wp;
        UINT cnt = DragQueryFileW(hd, 0xFFFFFFFF, NULL, 0);
        for (UINT i = 0; i < cnt; i++) {
            wchar_t p[MAX_PATH * 2];
            if (DragQueryFileW(hd, i, p, MAX_PATH * 2) > 0) {
                char* u8 = wide_to_utf8_alloc(p);
                if (u8) { goEditDropFile(u8); free(u8); }
            }
        }
        DragFinish(hd);
        return 0;
    }
    case WM_COMMAND: {
        if (g_updating) return 0;
        int id = LOWORD(wp);
        int code = HIWORD(wp);
        switch (id) {
        case ID_BTN_MODE_SINGLE: g_mode = 0; update_mode_visibility(); goEditAction(EACT_MODE_CHANGED, 0); return 0;
        case ID_BTN_MODE_BATCH:  g_mode = 1; update_mode_visibility(); goEditAction(EACT_MODE_CHANGED, 1); return 0;
        case ID_BTN_ROT_L:       goEditAction(EACT_ROTATE_CCW, 0); return 0;
        case ID_BTN_ROT_R:       goEditAction(EACT_ROTATE_CW, 0); return 0;
        case ID_BTN_FLIP_H:      goEditAction(EACT_FLIP_H, 0); return 0;
        case ID_BTN_FLIP_V:      goEditAction(EACT_FLIP_V, 0); return 0;
        case ID_BTN_CROP_RESET:  g_cropActive = 0; g_cropW = 0; g_cropH = 0; InvalidateRect(g_canvas, NULL, FALSE); goEditAction(EACT_CROP_RESET, 0); return 0;
        case ID_CMB_ASPECT:
            if (code == CBN_SELCHANGE) {
                g_aspectPreset = (int)SendMessageW(g_cmbAspect, CB_GETCURSEL, 0, 0);
                goEditAction(EACT_CROP_ASPECT, g_aspectPreset);
            }
            return 0;
        case ID_CMB_RESIZE_MODE:
        case ID_CMB_INTERP:
        case ID_CMB_FORMAT:
        case ID_CMB_SAVE_MODE:
            if (code == CBN_SELCHANGE) goEditAction(EACT_OPTIONS_CHANGED, 0);
            return 0;
        case ID_EDT_WIDTH:
        case ID_EDT_HEIGHT:
        case ID_EDT_PERCENT:
        case ID_EDT_LONGEDGE:
        case ID_EDT_QUALITY:
        case ID_EDT_SUFFIX:
        case ID_EDT_OUTFOLDER:
            if (code == EN_CHANGE) goEditAction(EACT_OPTIONS_CHANGED, 0);
            return 0;
        case ID_CHK_KEEP_ASPECT:
        case ID_CHK_KEEP_EXIF:
            goEditAction(EACT_OPTIONS_CHANGED, 0);
            return 0;
        case ID_BTN_PICK_FOLDER:    goEditAction(EACT_PICK_OUT_FOLDER, 0); return 0;
        case ID_BTN_OPEN_FILE:      goEditAction(EACT_OPEN_FILE, 0); return 0;
        case ID_BTN_SAVE:           goEditAction(EACT_SAVE, 0); return 0;
        case ID_BTN_SAVE_AS:        goEditAction(EACT_SAVE_AS, 0); return 0;
        case ID_BTN_BATCH_ADD_FILES:  goEditAction(EACT_BATCH_ADD_FILES, 0); return 0;
        case ID_BTN_BATCH_ADD_FOLDER: goEditAction(EACT_BATCH_ADD_FOLDER, 0); return 0;
        case ID_BTN_BATCH_CLEAR:      goEditAction(EACT_BATCH_CLEAR, 0); return 0;
        case ID_BTN_BATCH_RUN:        goEditAction(EACT_BATCH_RUN, 0); return 0;
        }
        break;
    }
    case WM_DESTROY:
        release_rt();
        PostQuitMessage(0);
        return 0;
    }
    return DefWindowProcW(hwnd, msg, wp, lp);
}

extern "C" int imgv_edit_ui_init(const char* title, int w, int h, const ImgvEditUIState* initial) {
    SetProcessDPIAware();
    if (FAILED(CoInitializeEx(NULL, COINIT_APARTMENTTHREADED))) return -1;
    if (FAILED(D2D1CreateFactory(D2D1_FACTORY_TYPE_SINGLE_THREADED, &g_d2d))) return -2;
    if (FAILED(DWriteCreateFactory(DWRITE_FACTORY_TYPE_SHARED, __uuidof(IDWriteFactory), reinterpret_cast<IUnknown**>(&g_dwrite)))) return -3;

    HINSTANCE hInst = GetModuleHandleW(NULL);
    WNDCLASSEXW wc = {};
    wc.cbSize = sizeof(wc);
    wc.lpfnWndProc = MainProc;
    wc.hInstance = hInst;
    wc.hCursor = LoadCursor(NULL, IDC_ARROW);
    wc.hIcon = LoadIconW(hInst, MAKEINTRESOURCEW(1));
    if (!wc.hIcon) wc.hIcon = LoadIcon(NULL, IDI_APPLICATION);
    wc.hIconSm = (HICON)LoadImageW(hInst, MAKEINTRESOURCEW(1), IMAGE_ICON, GetSystemMetrics(SM_CXSMICON), GetSystemMetrics(SM_CYSMICON), 0);
    if (!wc.hIconSm) wc.hIconSm = wc.hIcon;
    wc.hbrBackground = (HBRUSH)(COLOR_BTNFACE + 1);
    wc.lpszClassName = L"ImgvEditMain";
    RegisterClassExW(&wc);

    WNDCLASSEXW cc = {};
    cc.cbSize = sizeof(cc);
    cc.lpfnWndProc = CanvasProc;
    cc.hInstance = hInst;
    cc.hCursor = LoadCursor(NULL, IDC_CROSS);
    cc.lpszClassName = L"ImgvEditCanvas";
    RegisterClassExW(&cc);

    g_hwnd = CreateWindowExW(WS_EX_ACCEPTFILES, L"ImgvEditMain", utf8_to_wide(title).c_str(),
                             WS_OVERLAPPEDWINDOW, CW_USEDEFAULT, CW_USEDEFAULT, w, h, NULL, NULL, hInst, NULL);
    if (!g_hwnd) return -4;

    RECT rc; GetClientRect(g_hwnd, &rc);
    int px = (rc.right - rc.left) - PANEL_W;
    g_canvas = CreateWindowExW(0, L"ImgvEditCanvas", L"", WS_CHILD | WS_VISIBLE, 0, 0, px, rc.bottom - rc.top, g_hwnd, NULL, hInst, NULL);
    g_font = CreateFontW(-13, 0, 0, 0, FW_NORMAL, 0, 0, 0, DEFAULT_CHARSET, 0, 0, CLEARTYPE_QUALITY, 0, L"Yu Gothic UI");

    auto mk = [&](const wchar_t* cls, const wchar_t* txt, DWORD style, int ex, int x, int y, int cw, int ch, int id) -> HWND {
        HWND c = CreateWindowExW(ex, cls, txt, WS_CHILD | WS_VISIBLE | style, px + x, y, cw, ch, g_hwnd, (HMENU)(UINT_PTR)id, hInst, NULL);
        SendMessageW(c, WM_SETFONT, (WPARAM)g_font, TRUE);
        return c;
    };

    // Anchor right panel controls using fixed x offset inside a child panel? Simpler: create panel container anchored right.
    // We keep px computed at initial size and reposition via WM_SIZE below by creating a child host container.
    (void)g_ctl;

    int y = 10;
    g_btnSingle = mk(L"BUTTON", L"単一編集", BS_AUTORADIOBUTTON | BS_PUSHLIKE | WS_GROUP, 0, 12, y, 140, 28, ID_BTN_MODE_SINGLE);
    g_btnBatch  = mk(L"BUTTON", L"一括変換", BS_AUTORADIOBUTTON | BS_PUSHLIKE, 0, 160, y, 140, 28, ID_BTN_MODE_BATCH);
    SendMessageW(g_btnSingle, BM_SETCHECK, BST_CHECKED, 0);
    y += 38;

    mk(L"STATIC", L"回転・反転", 0, 0, 12, y, 120, 18, 0); y += 20;
    g_btnRotL  = mk(L"BUTTON", L"左90°", 0, 0, 12, y, 68, 26, ID_BTN_ROT_L);
    g_btnRotR  = mk(L"BUTTON", L"右90°", 0, 0, 86, y, 68, 26, ID_BTN_ROT_R);
    g_btnFlipH = mk(L"BUTTON", L"水平反転", 0, 0, 160, y, 68, 26, ID_BTN_FLIP_H);
    g_btnFlipV = mk(L"BUTTON", L"垂直反転", 0, 0, 234, y, 66, 26, ID_BTN_FLIP_V);
    y += 34;

    mk(L"STATIC", L"トリミング比率（画像上ドラッグ）", 0, 0, 12, y, 240, 18, 0); y += 20;
    g_cmbAspect = mk(L"COMBOBOX", L"", CBS_DROPDOWNLIST | WS_VSCROLL, 0, 12, y, 180, 180, ID_CMB_ASPECT);
    for (const wchar_t* s : { L"フリー", L"1:1 (正方形)", L"4:3", L"3:2", L"16:9", L"9:16" })
        SendMessageW(g_cmbAspect, CB_ADDSTRING, 0, (LPARAM)s);
    SendMessageW(g_cmbAspect, CB_SETCURSEL, 0, 0);
    g_btnCropReset = mk(L"BUTTON", L"枠解除", 0, 0, 200, y, 100, 24, ID_BTN_CROP_RESET);
    y += 34;

    mk(L"STATIC", L"リサイズ", 0, 0, 12, y, 120, 18, 0); y += 20;
    g_cmbResize = mk(L"COMBOBOX", L"", CBS_DROPDOWNLIST | WS_VSCROLL, 0, 12, y, 288, 160, ID_CMB_RESIZE_MODE);
    for (const wchar_t* s : { L"リサイズしない", L"ピクセル指定 (px)", L"パーセント指定 (%)", L"長辺フィット (px)" })
        SendMessageW(g_cmbResize, CB_ADDSTRING, 0, (LPARAM)s);
    y += 30;

    mk(L"STATIC", L"幅:", 0, 0, 12, y+3, 28, 18, 0);
    g_edtW = mk(L"EDIT", L"0", ES_NUMBER | WS_BORDER, WS_EX_CLIENTEDGE, 40, y, 68, 22, ID_EDT_WIDTH);
    mk(L"STATIC", L"高さ:", 0, 0, 114, y+3, 36, 18, 0);
    g_edtH = mk(L"EDIT", L"0", ES_NUMBER | WS_BORDER, WS_EX_CLIENTEDGE, 150, y, 68, 22, ID_EDT_HEIGHT);
    g_chkAspect = mk(L"BUTTON", L"比率維持", BS_AUTOCHECKBOX, 0, 224, y+2, 80, 20, ID_CHK_KEEP_ASPECT);
    y += 28;

    mk(L"STATIC", L"%:", 0, 0, 12, y+3, 28, 18, 0);
    g_edtPct = mk(L"EDIT", L"50", ES_NUMBER | WS_BORDER, WS_EX_CLIENTEDGE, 40, y, 68, 22, ID_EDT_PERCENT);
    mk(L"STATIC", L"長辺:", 0, 0, 114, y+3, 36, 18, 0);
    g_edtLong = mk(L"EDIT", L"1280", ES_NUMBER | WS_BORDER, WS_EX_CLIENTEDGE, 150, y, 68, 22, ID_EDT_LONGEDGE);
    y += 28;

    mk(L"STATIC", L"補間:", 0, 0, 12, y+3, 40, 18, 0);
    g_cmbInterp = mk(L"COMBOBOX", L"", CBS_DROPDOWNLIST, 0, 54, y, 246, 120, ID_CMB_INTERP);
    for (const wchar_t* s : { L"高品質 (Fant)", L"バイリニア", L"ニアレストネイバー" })
        SendMessageW(g_cmbInterp, CB_ADDSTRING, 0, (LPARAM)s);
    y += 30;

    g_lblOutInfo = mk(L"STATIC", L"出力サイズ: -", 0, 0, 12, y, 288, 18, ID_LBL_OUT_INFO);
    y += 24;

    mk(L"STATIC", L"出力形式 / 品質 / EXIF", 0, 0, 12, y, 200, 18, 0); y += 20;
    g_cmbFormat = mk(L"COMBOBOX", L"", CBS_DROPDOWNLIST, 0, 12, y, 110, 160, ID_CMB_FORMAT);
    for (const wchar_t* s : { L"JPEG", L"PNG", L"BMP", L"TIFF", L"WebP" })
        SendMessageW(g_cmbFormat, CB_ADDSTRING, 0, (LPARAM)s);
    mk(L"STATIC", L"品質:", 0, 0, 130, y+3, 36, 18, 0);
    g_edtQuality = mk(L"EDIT", L"90", ES_NUMBER | WS_BORDER, WS_EX_CLIENTEDGE, 168, y, 48, 22, ID_EDT_QUALITY);
    g_chkExif = mk(L"BUTTON", L"EXIF保持", BS_AUTOCHECKBOX, 0, 222, y+2, 84, 20, ID_CHK_KEEP_EXIF);
    y += 32;

    mk(L"STATIC", L"保存先ルール", 0, 0, 12, y, 200, 18, 0); y += 20;
    g_cmbSaveMode = mk(L"COMBOBOX", L"", CBS_DROPDOWNLIST, 0, 12, y, 160, 120, ID_CMB_SAVE_MODE);
    for (const wchar_t* s : { L"上書き保存", L"接尾辞を付けて保存", L"指定フォルダへ保存" })
        SendMessageW(g_cmbSaveMode, CB_ADDSTRING, 0, (LPARAM)s);
    g_edtSuffix = mk(L"EDIT", L"_edited", WS_BORDER, WS_EX_CLIENTEDGE, 178, y, 122, 22, ID_EDT_SUFFIX);
    y += 28;

    g_edtOutFolder = mk(L"EDIT", L"", ES_AUTOHSCROLL | WS_BORDER, WS_EX_CLIENTEDGE, 12, y, 232, 22, ID_EDT_OUTFOLDER);
    g_btnPickFolder = mk(L"BUTTON", L"参照...", 0, 0, 250, y, 50, 22, ID_BTN_PICK_FOLDER);
    y += 34;

    // Single action buttons
    g_btnOpen   = mk(L"BUTTON", L"画像を開く...", 0, 0, 12, y, 92, 32, ID_BTN_OPEN_FILE);
    g_btnSaveAs = mk(L"BUTTON", L"別名保存...", 0, 0, 110, y, 92, 32, ID_BTN_SAVE_AS);
    g_btnSave   = mk(L"BUTTON", L"保存", BS_DEFPUSHBUTTON, 0, 208, y, 92, 32, ID_BTN_SAVE);

    // Batch action buttons (same y slot)
    g_btnBatchFiles  = mk(L"BUTTON", L"ファイル追加", 0, 0, 12, y, 92, 28, ID_BTN_BATCH_ADD_FILES);
    g_btnBatchFolder = mk(L"BUTTON", L"フォルダ追加", 0, 0, 110, y, 92, 28, ID_BTN_BATCH_ADD_FOLDER);
    g_btnBatchClear  = mk(L"BUTTON", L"クリア", 0, 0, 208, y, 92, 28, ID_BTN_BATCH_CLEAR);
    g_lblBatchInfo   = mk(L"STATIC", L"対象: 0 ファイル", 0, 0, 12, y + 34, 288, 20, ID_LBL_BATCH_INFO);
    g_btnBatchRun    = mk(L"BUTTON", L"一括変換を実行", 0, 0, 12, y + 58, 288, 34, ID_BTN_BATCH_RUN);
    y += 98;

    g_lblStatus = mk(L"STATIC", L"", 0, 0, 12, y, 288, 44, ID_LBL_STATUS);

    if (initial) imgv_edit_ui_set_state(initial);
    update_mode_visibility();

    ShowWindow(g_hwnd, SW_SHOW);
    UpdateWindow(g_hwnd);
    return 0;
}

extern "C" void imgv_edit_ui_run(void) {
    MSG msg;
    while (GetMessageW(&msg, NULL, 0, 0) > 0) {
        TranslateMessage(&msg);
        DispatchMessageW(&msg);
    }
}

extern "C" void imgv_edit_ui_set_preview(const ImgvPreviewImage* img) {
    if (g_bmp) { g_bmp->Release(); g_bmp = NULL; }
    if (!img || !img->pixels || img->width <= 0 || img->height <= 0) {
        g_origW = 0; g_origH = 0;
        if (g_canvas) InvalidateRect(g_canvas, NULL, FALSE);
        return;
    }
    g_origW = img->orig_w;
    g_origH = img->orig_h;
    if (SUCCEEDED(ensure_rt())) {
        D2D1_BITMAP_PROPERTIES props = D2D1::BitmapProperties(
            D2D1::PixelFormat(DXGI_FORMAT_B8G8R8A8_UNORM, D2D1_ALPHA_MODE_PREMULTIPLIED)
        );
        g_rt->CreateBitmap(D2D1::SizeU((UINT32)img->width, (UINT32)img->height), img->pixels, (UINT32)img->stride, props, &g_bmp);
    }
    if (g_canvas) InvalidateRect(g_canvas, NULL, FALSE);
}

extern "C" void imgv_edit_ui_set_crop(int active, int x, int y, int w, int h) {
    g_cropActive = active; g_cropX = x; g_cropY = y; g_cropW = w; g_cropH = h;
    if (g_canvas) InvalidateRect(g_canvas, NULL, FALSE);
}

extern "C" void imgv_edit_ui_set_status(const char* utf8) {
    if (g_lblStatus) SetWindowTextW(g_lblStatus, utf8_to_wide(utf8).c_str());
}
extern "C" void imgv_edit_ui_set_out_info(const char* utf8) {
    if (g_lblOutInfo) SetWindowTextW(g_lblOutInfo, utf8_to_wide(utf8).c_str());
}
extern "C" void imgv_edit_ui_set_batch_info(const char* utf8) {
    if (g_lblBatchInfo) SetWindowTextW(g_lblBatchInfo, utf8_to_wide(utf8).c_str());
}

extern "C" void imgv_edit_ui_get_state(ImgvEditUIState* out) {
    if (!out) return;
    memset(out, 0, sizeof(*out));
    out->mode = g_mode;
    out->crop_active = g_cropActive;
    out->crop_x = g_cropX; out->crop_y = g_cropY; out->crop_w = g_cropW; out->crop_h = g_cropH;
    out->resize_mode = (int)SendMessageW(g_cmbResize, CB_GETCURSEL, 0, 0);
    out->width = get_edit_int(g_edtW, 0);
    out->height = get_edit_int(g_edtH, 0);
    out->percent = get_edit_int(g_edtPct, 50);
    out->long_edge = get_edit_int(g_edtLong, 1280);
    out->keep_aspect = SendMessageW(g_chkAspect, BM_GETCHECK, 0, 0) == BST_CHECKED ? 1 : 0;
    out->interp = (int)SendMessageW(g_cmbInterp, CB_GETCURSEL, 0, 0);
    out->format = (int)SendMessageW(g_cmbFormat, CB_GETCURSEL, 0, 0);
    out->quality = std::max(1, std::min(100, get_edit_int(g_edtQuality, 90)));
    out->keep_exif = SendMessageW(g_chkExif, BM_GETCHECK, 0, 0) == BST_CHECKED ? 1 : 0;
    out->save_mode = (int)SendMessageW(g_cmbSaveMode, CB_GETCURSEL, 0, 0);

    wchar_t buf[512] = {};
    GetWindowTextW(g_edtSuffix, buf, 127);
    strncpy(out->suffix, wide_to_utf8(buf).c_str(), 127);
    GetWindowTextW(g_edtOutFolder, buf, 511);
    strncpy(out->out_folder, wide_to_utf8(buf).c_str(), 511);
}

extern "C" void imgv_edit_ui_set_state(const ImgvEditUIState* st) {
    if (!st) return;
    g_updating = 1;
    g_mode = st->mode;
    SendMessageW(g_btnSingle, BM_SETCHECK, g_mode == 0 ? BST_CHECKED : BST_UNCHECKED, 0);
    SendMessageW(g_btnBatch,  BM_SETCHECK, g_mode == 1 ? BST_CHECKED : BST_UNCHECKED, 0);
    SendMessageW(g_cmbResize, CB_SETCURSEL, st->resize_mode, 0);
    set_edit_int(g_edtW, st->width);
    set_edit_int(g_edtH, st->height);
    set_edit_int(g_edtPct, st->percent > 0 ? st->percent : 50);
    set_edit_int(g_edtLong, st->long_edge > 0 ? st->long_edge : 1280);
    SendMessageW(g_chkAspect, BM_SETCHECK, st->keep_aspect ? BST_CHECKED : BST_UNCHECKED, 0);
    SendMessageW(g_cmbInterp, CB_SETCURSEL, st->interp, 0);
    SendMessageW(g_cmbFormat, CB_SETCURSEL, st->format, 0);
    set_edit_int(g_edtQuality, st->quality > 0 ? st->quality : 90);
    SendMessageW(g_chkExif, BM_SETCHECK, st->keep_exif ? BST_CHECKED : BST_UNCHECKED, 0);
    SendMessageW(g_cmbSaveMode, CB_SETCURSEL, st->save_mode, 0);
    SetWindowTextW(g_edtSuffix, utf8_to_wide(st->suffix).c_str());
    SetWindowTextW(g_edtOutFolder, utf8_to_wide(st->out_folder).c_str());
    g_updating = 0;
    update_mode_visibility();
}

extern "C" void* imgv_edit_ui_hwnd(void) { return (void*)g_hwnd; }

extern "C" void imgv_edit_ui_shutdown(void) {
    release_rt();
    if (g_font)   { DeleteObject(g_font); g_font = NULL; }
    if (g_dwrite) { g_dwrite->Release();  g_dwrite = NULL; }
    if (g_d2d)    { g_d2d->Release();     g_d2d = NULL; }
    CoUninitialize();
}
