package main

import "github.com/SyntaxNyah/AsyncAO/internal/sdl"

// isStationaryMotion reports a mouse motion event that left the pointer where it was: nothing it changes needs a frame.
func isStationaryMotion(ev sdl.Event, isPointerUnmoved bool) bool {
	_, isMotion := ev.(*sdl.MouseMotionEvent)
	return isMotion && isPointerUnmoved
}
