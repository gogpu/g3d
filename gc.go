package g3d

// Gc clears unused resources.
type Gc[T comparable] struct {
	frame, ttl uint64
	mp         map[T]uint64
	clear      func(T)
}

// NewGc creates new Gc instance.
func NewGc[T comparable](ttl uint64, clear func(T)) *Gc[T] {
	return &Gc[T]{ttl: ttl, mp: make(map[T]uint64), clear: clear}
}

// Track adds item to the gc's tracking list.
func (g *Gc[T]) Track(item T) {
	g.mp[item] = g.frame
}

// Clear clears unused resources.
func (g *Gc[T]) Clear() {
	for item, frame := range g.mp {
		if g.frame-frame > g.ttl {
			g.clear(item)
			delete(g.mp, item)
		}
	}
	g.frame++
}
