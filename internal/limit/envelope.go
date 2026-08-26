package limit

import "github.com/myfei57/zxy-77/internal/ns"

type Envelope struct {
	Axis  string
	Min   float64
	Max   float64
	Value func() float64
}

func (e Envelope) Exceeded() bool {
	value := e.Value()
	return value < e.Min || value > e.Max
}

func (e Envelope) Margin() float64 {
	value := e.Value()
	if value < e.Min {
		return e.Min - value
	}
	if value > e.Max {
		return value - e.Max
	}
	return 0
}

func PositionEnvelope(axis string, value func() float64) Envelope {
	return Envelope{Axis: axis, Min: -100, Max: 100, Value: value}
}

func EnforceEnvelopes(l *Limit, envelopes []Envelope) []string {
	var exceeded []string
	for _, envelope := range envelopes {
		if envelope.Exceeded() {
			Trip(l, envelope.Axis)
			exceeded = append(exceeded, envelope.Axis)
		}
	}
	return exceeded
}

func EnvelopeMargins(envelopes []Envelope) map[string]float64 {
	margins := make(map[string]float64, len(envelopes))
	for _, envelope := range envelopes {
		margins[envelope.Axis] = envelope.Margin()
	}
	return margins
}

func SlewPosition(p ns.Point) func() float64 {
	return func() float64 {
		return p.X
	}
}

func TrolleyPosition(p ns.Point) func() float64 {
	return func() float64 {
		return p.Y
	}
}
