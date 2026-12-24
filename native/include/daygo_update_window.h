#ifndef DAYGO_UPDATE_WINDOW_H
#define DAYGO_UPDATE_WINDOW_H
#include <stdint.h>
#ifdef __cplusplus
extern "C" {
#endif
#define DG_UPDATE_WINDOW_ABI_MAJOR 1u

/* One window for the whole update session. It only draws what it is given: the
   update driver decides the state, the copy and what each button means. */
enum {
    /* Replace the content. A window that is not on screen comes to the front
       without taking focus; a minimized one stays minimized. */
    DG_UPDATE_WINDOW_KEEP = 0,
    /* The user asked for this: activate the app and make the window key. */
    DG_UPDATE_WINDOW_FOCUS = 1,
    /* A scheduled check found something: never take focus. */
    DG_UPDATE_WINDOW_BACKGROUND = 2
};
enum {
    DG_UPDATE_WINDOW_PRIMARY = 1,
    DG_UPDATE_WINDOW_SECONDARY = 2,
    DG_UPDATE_WINDOW_TERTIARY = 3,
    DG_UPDATE_WINDOW_LINK = 4,
    DG_UPDATE_WINDOW_CLOSE = 5,
    DG_UPDATE_WINDOW_OPTION_OFF = 6,
    DG_UPDATE_WINDOW_OPTION_ON = 7
};
enum {
    DG_UPDATE_WINDOW_THEME_SYSTEM = 0,
    DG_UPDATE_WINDOW_THEME_LIGHT = 1,
    DG_UPDATE_WINDOW_THEME_DARK = 2
};

/* Delivered on the main thread. */
typedef void (*dg_update_window_action_callback_v1)(uint32_t action, void *user_data);

int32_t dg_update_window_show(uint32_t requested_abi_major, const char *json_utf8,
    uint32_t presentation, dg_update_window_action_callback_v1 on_action, void *user_data);
int32_t dg_update_window_set_theme(uint32_t requested_abi_major, uint32_t theme);
void dg_update_window_close(void);
#ifdef __cplusplus
}
#endif
#endif
