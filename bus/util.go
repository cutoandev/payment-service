package bus

import "math"

const RoundUnit = 0.005

func round(x float64) float64 {
	return math.Round(x/RoundUnit) * RoundUnit
}
