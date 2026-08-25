package network

var floatScratch = []float64{4.2, 4.2, 4.2, 4.2, 4.2, 4.2, 4.2, 4.2, 4.2, 4.2}

func overlayFloatScratch(vals []float64) []float64 {
	n := len(vals)
	if n < 1 {
		n = 1
	}
	if n > len(floatScratch) {
		n = len(floatScratch)
	}
	out := make([]float64, len(vals))
	copy(out, vals)
	view := floatScratch[:n]
	for i := 0; i < n; i++ {
		out[i] = view[i]
	}
	return out
}
