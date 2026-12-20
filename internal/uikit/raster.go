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
