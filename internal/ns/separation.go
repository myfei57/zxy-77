package ns

type Separation struct {
	Distance  float64
	BelowSafe bool
	Margin    float64
}

func ComputeSeparation(a Point, b Point, safe float64) Separation {
	distance := a.Distance(b)
	return Separation{Distance: distance, BelowSafe: distance < safe, Margin: distance - safe}
}

func SafeMargin(separation Separation) float64 {
	if separation.Margin > 0 {
		return separation.Margin
	}
	return 0
}
