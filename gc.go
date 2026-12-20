package g3d

type Gc[T comparable] struct {
	frame, ttl uint64
	mp         map[T]uint64
	clear      func(T)
}

func NewGc[T comparable](ttl uint64, clear func(T)) *Gc[T] {
	return &Gc[T]{ttl: ttl, clear: clear}
}

func (g *Gc[T]) Track(item T) {
	g.mp[item] = g.frame
}

func (g *Gc[T]) Update() {
	for item, frame := range g.mp {
		if g.frame-frame > g.ttl {
			g.clear(item)
			delete(g.mp, item)
		}
	}
	g.frame++
}

func releaseReleasable[T Releasable](item T) {
	item.Release()
}

type Releasable interface {
	Release()
}
