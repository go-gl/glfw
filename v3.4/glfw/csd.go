package glfw

// Resize edges for RequestWindowResize. They match the xdg_toplevel resize
// edge values and are only meaningful with the Wayland backend.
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

// Tiled edges returned by TiledEdges. They match the xdg_toplevel tiled state
// values and are only meaningful with the Wayland backend.
const (
	TiledEdgeTop    = 1
	TiledEdgeBottom = 2
	TiledEdgeLeft   = 4
	TiledEdgeRight  = 8
)
