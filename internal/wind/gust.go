package wind

import "sync"

type Gust struct {
	mu      sync.Mutex
	Maximum float64
	Count   int
}

func NewGust() *Gust {
	return &Gust{}
}

func (g *Gust) Observe(level float64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.Count++
	if level > g.Maximum {
		g.Maximum = level
	}
}

func (g *Gust) Peak() float64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.Maximum
}

func (g *Gust) Samples() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.Count
}
