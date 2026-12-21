package g3d

// frameGc clears unused resources left
type frameGc[T comparable] struct {
	frame, ttl uint64
	items      map[T]uint64
	onClear    func(T)
}

// newGc creates new frameGc instance.
// onClear function is called whenever cg wants to clear the passed resource.
func newGc[T comparable](ttl uint64, onClear func(T)) *frameGc[T] {
	return &frameGc[T]{ttl: ttl, items: make(map[T]uint64), onClear: onClear}
}

// trackItem updates item in the frameGc's items list.
func (g *frameGc[T]) trackItem(item T) {
	g.items[item] = g.frame
}

// runCycle runs cg cleaning cycle.
func (g *frameGc[T]) runCycle() {
	for item, frame := range g.items {
		if g.frame-frame > g.ttl {
			g.onClear(item)
			delete(g.items, item)
		}
	}
	g.frame++
}
