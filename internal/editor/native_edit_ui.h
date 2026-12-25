// Generated with AI assistance (Gemini Helium (Medium)).
#ifndef IMGV_EDIT_NATIVE_H
#define IMGV_EDIT_NATIVE_H

#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

typedef struct {
    void*  data;       // malloc'd encoded bytes (free with imgv_edit_free)
    size_t size;
    int    width;      // output width
    int    height;     // output height
    int    error_code; // 0=OK, 1=error, 2=encoder component not found (e.g. WebP)
} ImgvEncodedResult;

typedef struct {
    int rotate_deg;    // 0, 90, 180, 270
    int flip_h;
    int flip_v;
    int crop_x;
    int crop_y;
    int crop_w;        // <=0 disables crop
    int crop_h;
    int target_w;      // <=0 disables resize
    int target_h;
    int interp;        // 0=high(Fant), 1=linear, 2=nearest
    int format;        // 0=jpg, 1=png, 2=bmp, 3=tif, 4=webp
    int quality;       // 1..100
} ImgvTransformSpec;

// Encodes image bytes with WIC applying orientation, rotate/flip, crop, and resize.
ImgvEncodedResult imgv_edit_transform_encode(const void* src_data, int src_size, const ImgvTransformSpec* spec);
void imgv_edit_free(void* ptr);

// Decodes a preview image (PBGRA32) applying orientation and rotate/flip (max_side limits size for speed).
typedef struct {
    void* pixels;
    int   width;
    int   height;
    int   stride;
    int   orig_w;      // full post-rotate/flip width
    int   orig_h;      // full post-rotate/flip height
    int   error_code;
} ImgvPreviewImage;

ImgvPreviewImage imgv_edit_decode_preview(const void* src_data, int src_size, int rotate_deg, int flip_h, int flip_v, int max_side);

// Native editor window & Direct2D canvas
typedef struct {
    int   mode;        // 0=single, 1=batch
    int   crop_active;
    int   crop_x;
    int   crop_y;
    int   crop_w;
    int   crop_h;
    int   rotate_deg;
    int   flip_h;
    int   flip_v;
    int   resize_mode; // 0=none, 1=px, 2=percent, 3=longedge
    int   width;
    int   height;
    int   percent;
    int   long_edge;
    int   keep_aspect;
    int   interp;      // 0=high, 1=linear, 2=nearest
    int   format;      // 0=jpg, 1=png, 2=bmp, 3=tif, 4=webp
    int   quality;     // 1..100
    int   keep_exif;
    int   save_mode;   // 0=overwrite, 1=suffix, 2=folder
    char  suffix[128];
    char  out_folder[512];
} ImgvEditUIState;

int  imgv_edit_ui_init(const char* title, int w, int h, const ImgvEditUIState* initial);
void imgv_edit_ui_run(void);
void imgv_edit_ui_set_preview(const ImgvPreviewImage* img);
void imgv_edit_ui_set_crop(int active, int x, int y, int w, int h);
void imgv_edit_ui_set_status(const char* utf8);
void imgv_edit_ui_set_out_info(const char* utf8);
void imgv_edit_ui_set_batch_info(const char* utf8);
void imgv_edit_ui_get_state(ImgvEditUIState* out);
void imgv_edit_ui_set_state(const ImgvEditUIState* st);
void* imgv_edit_ui_hwnd(void);
void imgv_edit_ui_shutdown(void);

// UI action IDs sent to Go callback goEditAction(int action, int arg)
enum {
    EACT_MODE_CHANGED = 1,
    EACT_ROTATE_CCW = 2,
    EACT_ROTATE_CW = 3,
    EACT_FLIP_H = 4,
    EACT_FLIP_V = 5,
    EACT_CROP_RESET = 6,
    EACT_CROP_ASPECT = 7,   // arg: 0=free,1=1:1,2=4:3,3=3:2,4=16:9,5=9:16
    EACT_OPTIONS_CHANGED = 8,
    EACT_PICK_OUT_FOLDER = 9,
    EACT_OPEN_FILE = 10,
    EACT_SAVE = 11,
    EACT_SAVE_AS = 12,
    EACT_BATCH_ADD_FILES = 20,
    EACT_BATCH_ADD_FOLDER = 21,
    EACT_BATCH_CLEAR = 22,
    EACT_BATCH_RUN = 23,
};

#ifdef __cplusplus
}
#endif

#endif // IMGV_EDIT_NATIVE_H
