package metric

// Ratio returns ok/all as a float in [0,1]. A zero or negative
// denominator yields zero, so an empty store reports a clean 0% success
// rate rather than NaN.
func Ratio(ok, all int64) float64 {
	if all <= 0 {
		return 0
	}
	return float64(ok) / float64(all)
}

// Percent returns the success rate as an integer percentage in [0,100].
func Percent(ok, all int64) int {
	return int(Ratio(ok, all) * 100)
}

// AddSafe increments a value clamped at int64 max so a runaway counter
// never wraps to negative. It returns the new value.
func AddSafe(cur, n int64) int64 {
	if n <= 0 {
		return cur
	}
	if cur > (1<<63 - 1) - n {
		return (1 << 63) - 1
	}
	return cur + n
}
