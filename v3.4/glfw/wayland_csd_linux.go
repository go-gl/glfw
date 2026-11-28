//go:build linux

package glfw

/*
#include <GLFW/glfw3.h>
*/
import "C"

// RequestWindowMove asks the compositor to start an interactive window move.
// It uses the serial of the last pointer press, so it must be called from a
// pointer handler. It does nothing with the X11 and Wayland backends of a
// non-Wayland session.
func (w *Window) RequestWindowMove() {
	C.glfwWaylandMoveWindow(w.data)
}

// RequestWindowResize asks the compositor to start an interactive window
// resize from the given edges (a bitwise OR of the ResizeEdge constants).
func (w *Window) RequestWindowResize(edges int) {
	C.glfwWaylandResizeWindow(w.data, C.int(edges))
}

// SetInputRegion restricts pointer input to the given rectangle of the surface,
// so clicks on a transparent margin go through to the window below. An empty
// rectangle resets the region to the whole surface.
func (w *Window) SetInputRegion(x, y, width, height int) {
	C.glfwWaylandSetInputRegion(w.data, C.int(x), C.int(y), C.int(width), C.int(height))
}
