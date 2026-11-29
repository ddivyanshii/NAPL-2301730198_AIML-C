package mathutil

func Power(base, exp int) int {
	if exp < 0 {
		return 0
	}
	res := 1
	for i := 0; i < exp; i++ {
		res *= base
	}
	return res
}
