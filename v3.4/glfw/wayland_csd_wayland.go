//go:build (linux || freebsd || netbsd || openbsd) && ((!x11 && !wayland) || wayland)

package glfw

/*
#define GLFW_EXPOSE_NATIVE_WAYLAND
#include <GLFW/glfw3.h>
#include <GLFW/glfw3native.h>
*/
import "C"

// RequestWindowMove asks the compositor to start an interactive window move.
// It uses the serial of the last pointer press, so it must be called from a
// pointer handler. It does nothing outside a Wayland session.
func (w *Window) RequestWindowMove() {
	C.glfwWaylandMoveWindow(w.data)
}

// RequestWindowResize asks the compositor to start an interactive window
// resize from the given edges (a bitwise OR of the ResizeEdge constants).
func (w *Window) RequestWindowResize(edges int) {
	C.glfwWaylandResizeWindow(w.data, C.int(edges))
}

// TiledEdges returns the edges the window is tiled against (a bitwise OR of
// the TiledEdge constants), or 0 when the window is floating. It is always 0
// on a compositor that only advertises xdg-shell version 1. Wayland only.
func (w *Window) TiledEdges() int {
	return int(C.glfwWaylandGetTiledEdges(w.data))
}

// SetInputRegion restricts pointer input to the given rectangle of the surface,
// so clicks on a transparent margin go through to the window below. An empty
// rectangle resets the region to the whole surface.
func (w *Window) SetInputRegion(x, y, width, height int) {
	C.glfwWaylandSetInputRegion(w.data, C.int(x), C.int(y), C.int(width), C.int(height))
}
