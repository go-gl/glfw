package glfw

// Resize edges for RequestWindowResize, matching the xdg_toplevel resize edge
// values used by the Wayland backend.
const (
	ResizeEdgeNone        = 0
	ResizeEdgeTop         = 1
	ResizeEdgeBottom      = 2
	ResizeEdgeLeft        = 4
	ResizeEdgeRight       = 8
	ResizeEdgeTopLeft     = 5
	ResizeEdgeBottomLeft  = 6
	ResizeEdgeTopRight    = 9
	ResizeEdgeBottomRight = 10
)

// Tiled edges, matching the xdg_toplevel values.
const (
	TiledEdgeTop    = 1
	TiledEdgeBottom = 2
	TiledEdgeLeft   = 4
	TiledEdgeRight  = 8
)
