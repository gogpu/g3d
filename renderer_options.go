package g3d

// RendererOption configures Renderer behavior.
type RendererOption = func(renderer *Renderer)

// WithResourceTTL sets time to leave (in frames) for unused resources.
func WithResourceTTL(ttl uint64) RendererOption {
	return func(renderer *Renderer) {
		renderer.resourceTTL = ttl
	}
}

// WithClearInterval sets clear interval (in frames).
func WithClearInterval(interval uint64) RendererOption {
	return func(renderer *Renderer) {
		renderer.clearInterval = interval
	}
}

// WithGcEnabled sets enabled for Renderer's garbage collection.
func WithGcEnabled(enabled bool) RendererOption {
	return func(renderer *Renderer) {
		renderer.gcEnabled = enabled
	}
}
