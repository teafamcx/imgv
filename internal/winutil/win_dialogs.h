// Generated with AI assistance (Gemini Helium (Medium)).
#ifndef IMGV_WIN_DIALOGS_H
#define IMGV_WIN_DIALOGS_H

#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

// File/folder dialogs (return malloc'd UTF-8 string or NULL if cancelled)
char* imgv_dlg_open_file(void* owner_hwnd);
char* imgv_dlg_open_folder(void* owner_hwnd, const char* title);
char* imgv_dlg_input_text(void* owner_hwnd, const char* title, const char* label, const char* initial);
int   imgv_dlg_confirm(void* owner_hwnd, const char* title, const char* message);
void  imgv_dlg_info(void* owner_hwnd, const char* title, const char* message);
void  imgv_dlg_free(char* ptr);

// Shell & clipboard
int imgv_move_to_trash(void* owner_hwnd, const char* utf8_path);
int imgv_reveal_in_explorer(const char* utf8_path);
int imgv_copy_text_clipboard(void* owner_hwnd, const char* utf8_text);
int imgv_copy_image_clipboard(void* owner_hwnd, const void* pbgra_pixels, int width, int height, int stride);

// Capture modal dialog for key/wheel/mouse button (returns malloc'd normalized trigger string, or NULL if cancelled)
char* imgv_dlg_capture_trigger(void* owner_hwnd, const char* action_label);

// Keymap editor dialog (shows action list; invokes Go callback via function pointers or simple C struct array)
typedef struct {
    const char* id;
    const char* category;
    const char* label;
    char        triggers[512]; // semicolon-separated normalized triggers
} ImgvKeymapRow;

// Shows the modal keymap editor. Returns 1 if user clicked Save, 0 if cancelled.
// rows[] is modified in place with updated semicolon-separated triggers.
int imgv_dlg_keymap_editor(void* owner_hwnd, ImgvKeymapRow* rows, int count, int (*reset_cb)(ImgvKeymapRow* rows, int count));

#ifdef __cplusplus
}
#endif

#endif // IMGV_WIN_DIALOGS_H
