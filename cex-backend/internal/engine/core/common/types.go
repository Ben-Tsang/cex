package common

const AmountEps = 0.0000001

func MinFloat64(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
