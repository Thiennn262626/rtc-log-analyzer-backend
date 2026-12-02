package analyzer

// calcDeltaF64 tính phần tăng thêm của bộ đếm float64; nếu bộ đếm bị reset thì lấy giá trị hiện tại.
func calcDeltaF64(curr, prev float64) float64 {
	if curr < 0 {
		return 0
	}
	if curr >= prev {
		return curr - prev
	}
	return curr
}

// calcDeltaInt64 tính phần tăng thêm của bộ đếm int64; nếu bộ đếm bị reset thì lấy giá trị hiện tại.
func calcDeltaInt64(curr, prev int64) int64 {
	if curr < 0 {
		return 0
	}
	if curr >= prev {
		return curr - prev
	}
	return curr
}
