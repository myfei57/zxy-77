package slew

import (
	"math"
	"sync"
)

const rampRate = 2.0

type Ramp struct {
	mu          sync.Mutex
	Target      float64
	Velocity    float64
	Accelerated bool
}

func NewRamp() *Ramp {
	return &Ramp{}
}

func (r *Ramp) SetTarget(target float64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Target = target
	r.Accelerated = true
}

func (r *Ramp) Step(dt float64) float64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	remaining := r.Target - r.Velocity
	step := rampRate * dt
	if math.Abs(remaining) < step {
		r.Velocity = r.Target
	} else if remaining > 0 {
		r.Velocity += step
	} else {
		r.Velocity -= step
	}
	return r.Velocity
}

func (r *Ramp) VelocityNow() float64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.Velocity
}

func (r *Ramp) TargetNow() float64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.Target
}
