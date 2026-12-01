package analyzer

func calcDeltaF64(curr, prev float64) float64 {
	if curr < 0 {
		return 0
	}
	if curr >= prev {
		return curr - prev
	}
	return curr
}

func calcDeltaInt64(curr, prev int64) int64 {
	if curr < 0 {
		return 0
	}
	if curr >= prev {
		return curr - prev
	}
	return curr
}
