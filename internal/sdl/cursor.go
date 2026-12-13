package sdl

/*
#include <SDL3/SDL.h>
*/
import "C"

// SystemCursor is one of the cursor shapes the OS provides.
type SystemCursor int

const (
	CursorArrow SystemCursor = iota
	CursorText
	CursorResizeWidth
	CursorResizeCorner // top left to bottom right
	CursorCount
)

var systemCursors = [CursorCount]C.SDL_SystemCursor{
	CursorArrow:        C.SDL_SYSTEM_CURSOR_DEFAULT,
	CursorText:         C.SDL_SYSTEM_CURSOR_TEXT,
	CursorResizeWidth:  C.SDL_SYSTEM_CURSOR_EW_RESIZE,
	CursorResizeCorner: C.SDL_SYSTEM_CURSOR_NWSE_RESIZE,
}

// Cursor is a mouse cursor image.
type Cursor C.SDL_Cursor

func (c *Cursor) c() *C.SDL_Cursor { return (*C.SDL_Cursor)(c) }

// CreateSystemCursor returns nil when the platform has no such cursor. Main thread only.
func CreateSystemCursor(id SystemCursor) *Cursor {
	return (*Cursor)(C.SDL_CreateSystemCursor(systemCursors[id]))
}

// SetCursor shows cur. Main thread only.
func SetCursor(cur *Cursor) error { return errorOr(C.SDL_SetCursor(cur.c())) }

// Destroy frees the cursor; a nil one is ignored. Main thread only.
func (c *Cursor) Destroy() {
	if c != nil {
		C.SDL_DestroyCursor(c.c())
	}
}
