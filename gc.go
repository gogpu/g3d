package g3d

// frameGc clears unused resources left
type frameGc[T comparable] struct {
	items   map[T]uint64
	onClear func(T)
}

// newGc creates new frameGc instance.
// onClear function is called whenever cg wants to clear the passed resource.
func newGc[T comparable](onClear func(T)) *frameGc[T] {
	return &frameGc[T]{items: make(map[T]uint64), onClear: onClear}
}

// trackItem updates item in the frameGc's items list.
func (g *frameGc[T]) trackItem(item T, frame uint64) {
	g.items[item] = frame
}

// clearResources clears resources that hasn't been used for "ttl" amount of frames.
func (g *frameGc[T]) clearResources(ttl, frame uint64) {
	for item, updatedAt := range g.items {
		if frame-updatedAt > ttl {
			g.onClear(item)
			delete(g.items, item)
		}
	}
}
