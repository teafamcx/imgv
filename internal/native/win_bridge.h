// Generated with AI assistance (Gemini Helium (Medium)).
#ifndef IMGV_WIN_BRIDGE_H
#define IMGV_WIN_BRIDGE_H

#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

typedef struct {
    void* pixels;       // malloc'd PBGRA32 buffer (free with imgv_free_pixels)
    int   width;
    int   height;
    int   stride;
    int   frame_count;
    int   delay_ms;     // for animated images (default 100 if unknown)
    int   error_code;   // 0 = OK, 1 = decode failed, 2 = codec missing (e.g. AVIF)
} ImgvDecodedImage;

// Lifecycle & window
int  imgv_init(void);
void imgv_shutdown(void);
int  imgv_create_window(const char* title, int width, int height);
void imgv_run_loop(void);
void imgv_request_repaint(void);
void imgv_set_title(const char* title);
void imgv_set_fullscreen(int fullscreen);
int  imgv_is_fullscreen(void);
void imgv_get_client_size(int* out_w, int* out_h);
void imgv_set_timer(int id, int ms);
void imgv_kill_timer(int id);
void* imgv_get_hwnd(void);
void imgv_quit(void);

// Context menu
void imgv_show_context_menu(int x, int y,
                            int is_archive,
                            int show_filmstrip,
                            int show_info,
                            int show_checker,
                            int smooth_scaling,
                            int sort_by,     // 0=name, 1=mtime, 2=size
                            int sort_desc,
                            int fit_kind);   // 0=manual,1=contain,2=width,3=height,4=cover,5=no_upscale

// WIC decode (from memory bytes; thread-safe when called with per-thread COM init)
ImgvDecodedImage imgv_decode_memory(const void* data, int size, int max_side, int frame_index);
void imgv_free_pixels(void* ptr);

// Direct2D bitmap management (must be called on UI thread)
void* imgv_d2d_create_bitmap(const void* pixels, int width, int height, int stride);
void  imgv_d2d_release_bitmap(void* bmp);

// Direct2D drawing (must be called inside onPaint callback)
int  imgv_d2d_begin_draw(void);
void imgv_d2d_end_draw(void);
void imgv_d2d_clear(uint32_t argb);
void imgv_d2d_fill_rect(float x, float y, float w, float h, uint32_t argb);
void imgv_d2d_draw_rect(float x, float y, float w, float h, uint32_t argb, float stroke);
void imgv_d2d_fill_rounded_rect(float x, float y, float w, float h, float r, uint32_t argb);
void imgv_d2d_draw_checkerboard(float x, float y, float w, float h, float tile, uint32_t c1, uint32_t c2);
void imgv_d2d_push_clip(float x, float y, float w, float h);
void imgv_d2d_pop_clip(void);
void imgv_d2d_draw_bitmap_transformed(void* bmp,
                                      float cx, float cy,
                                      float draw_w, float draw_h,
                                      float rotate_deg,
                                      int flip_h,
                                      int flip_v,
                                      int smooth,
                                      float opacity);
void imgv_d2d_draw_bitmap_fit(void* bmp, float x, float y, float w, float h, int crop_fill, int smooth, float opacity);
void imgv_d2d_draw_text(const char* utf8,
                        float x, float y, float w, float h,
                        float font_size,
                        uint32_t argb,
                        int align,    // 0=left, 1=center, 2=right
                        int valign,   // 0=top, 1=center, 2=bottom
                        int wrap,     // 0=nowrap, 1=wrap
                        int bold);

// Context menu command IDs
enum {
    CMD_OPEN_FILE = 1001,
    CMD_OPEN_FOLDER = 1002,
    CMD_RENAME = 1010,
    CMD_TRASH = 1011,
    CMD_COPY_TO = 1012,
    CMD_MOVE_TO = 1013,
    CMD_COPY_IMAGE = 1014,
    CMD_COPY_PATH = 1015,
    CMD_OPEN_EXPLORER = 1016,
    CMD_OPEN_EDITOR = 1017,
    CMD_TOGGLE_FILMSTRIP = 1020,
    CMD_TOGGLE_GRID = 1021,
    CMD_TOGGLE_INFO = 1022,
    CMD_TOGGLE_CHECKER = 1023,
    CMD_TOGGLE_SMOOTH = 1024,
    CMD_TOGGLE_FULLSCREEN = 1025,
    CMD_SORT_NAME = 1030,
    CMD_SORT_MTIME = 1031,
    CMD_SORT_SIZE = 1032,
    CMD_SORT_DESC = 1033,
    CMD_FIT_CONTAIN = 1050,
    CMD_FIT_WIDTH = 1051,
    CMD_FIT_HEIGHT = 1052,
    CMD_FIT_COVER = 1053,
    CMD_FIT_NO_UPSCALE = 1054,
    CMD_ACTUAL_SIZE = 1055,
    CMD_ZOOM_IN = 1056,
    CMD_ZOOM_OUT = 1057,
    CMD_SETTINGS = 1040,
};

#ifdef __cplusplus
}
#endif

#endif // IMGV_WIN_BRIDGE_H
