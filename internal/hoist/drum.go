package hoist

import "sync"

const cableDiameter = 0.02

type Drum struct {
	mu       sync.Mutex
	Layers   int
	Wound    float64
	Diameter float64
}

func NewDrum(diameter float64) *Drum {
	return &Drum{Diameter: diameter, Layers: 1}
}

func (d *Drum) PayOut(length float64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.Wound += length
	d.Layers = 1 + int(d.Wound/(d.Diameter*3.14159*cableDiameter))
}

func (d *Drum) HeightFromCable(cableOut float64) float64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	effective := d.Diameter + float64(d.Layers)*cableDiameter
	return cableOut / 3.14159 / effective
}

func (d *Drum) LayerCount() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.Layers
}

func (d *Drum) WoundTotal() float64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.Wound
}
