//go:build (!linux && !freebsd && !netbsd && !openbsd) || (x11 && !wayland)

package glfw

// The client-side decoration helpers are Wayland-only. On the other platforms
// the window manager draws the decorations, so these requests have no effect:
// they exist so that a cross-platform driver can call them unconditionally.

// RequestWindowMove does nothing outside Wayland.
func (w *Window) RequestWindowMove() {}

// RequestWindowResize does nothing outside Wayland.
func (w *Window) RequestWindowResize(edges int) {}

// SetInputRegion does nothing outside Wayland.
func (w *Window) SetInputRegion(x, y, width, height int) {}

// TiledEdges always reports 0 outside Wayland.
func (w *Window) TiledEdges() int { return 0 }
