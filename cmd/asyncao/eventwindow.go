package main

import "github.com/SyntaxNyah/AsyncAO/internal/sdl"

// eventWindowID returns the WindowID of ev, if any; it must be kept in sync with internal/sdl's event set.
func eventWindowID(ev sdl.Event) (id uint32, ok bool) {
	switch e := ev.(type) {
	case *sdl.WindowEvent:
		return e.WindowID, true
	case *sdl.KeyboardEvent:
		return e.WindowID, true
	case *sdl.TextEditingEvent:
		return e.WindowID, true
	case *sdl.TextInputEvent:
		return e.WindowID, true
	case *sdl.MouseMotionEvent:
		return e.WindowID, true
	case *sdl.MouseButtonEvent:
		return e.WindowID, true
	case *sdl.MouseWheelEvent:
		return e.WindowID, true
	case *sdl.DropEvent:
		return e.WindowID, true
	case *sdl.UserEvent:
		return e.WindowID, true
	}
	return 0, false
}
