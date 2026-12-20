package uikit

import "sync"

const (
	maxRasterPoolBuffers     = 16
	maxRasterPoolBytes       = 64 << 20
	maxRasterPoolBufferBytes = 16 << 20
)

// RasterWorker queues pixel work for the theme worker and returns finished buffers without blocking the render thread.
type RasterWorker interface {
	QueueEffect(EffectRequest) bool
	TakeEffect() (EffectResult, bool)
	QueueText(TextRequest) bool
	TakeText() (TextResult, bool)
}

// RasterStats reports cumulative received results and the current worker queues.
type RasterStats struct {
	TextResults   uint64
	EffectResults uint64
	TextQueue     int
	EffectQueue   int
}

// RasterStats returns the render thread's raster counters without blocking workers.
func (c *Ctx) RasterStats() RasterStats {
	if c == nil {
		return RasterStats{}
	}
	var stats RasterStats
	if c.Text != nil {
		stats.TextResults = c.Text.results
		stats.TextQueue = len(c.Text.pending)
	}
	if c.Draw != nil && c.Draw.effects != nil {
		stats.EffectResults = c.Draw.effects.results
		stats.EffectQueue = len(c.Draw.effects.pending)
	}
	return stats
}

// SetRasterWorker connects the theme worker after Ctx construction; this is the renderer/worker cycle break.
func (c *Ctx) SetRasterWorker(worker RasterWorker) {
	if c == nil {
		return
	}
	c.Draw.effects.setWorker(worker)
	c.Text.setWorker(worker)
}

type rasterPixelPool struct {
	mu      sync.Mutex
	buffers [][]byte
	bytes   int
}

func (p *rasterPixelPool) get(size int) []byte {
	if size <= 0 {
		return nil
	}
	if p == nil {
		return make([]byte, size)
	}
	p.mu.Lock()
	best := -1
	for index, buffer := range p.buffers {
		if cap(buffer) >= size && (best < 0 || cap(buffer) < cap(p.buffers[best])) {
			best = index
		}
	}
	var buffer []byte
	if best >= 0 {
		buffer = p.buffers[best]
		p.buffers = append(p.buffers[:best], p.buffers[best+1:]...)
		p.bytes -= cap(buffer)
	}
	p.mu.Unlock()
	if buffer == nil {
		buffer = make([]byte, size)
	}
	return buffer[:size]
}

func (p *rasterPixelPool) put(buffer []byte) {
	if p == nil || cap(buffer) == 0 || cap(buffer) > maxRasterPoolBufferBytes {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.buffers) >= maxRasterPoolBuffers || p.bytes+cap(buffer) > maxRasterPoolBytes {
		return
	}
	p.buffers = append(p.buffers, buffer[:cap(buffer)])
	p.bytes += cap(buffer)
}
