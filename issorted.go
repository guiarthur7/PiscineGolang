package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	if len(a) < 2 {
		return true
	}
	c := true
	for i := 0; i < len(a); i++ {
		if f(a[i], a[i+1]) > 0 {
			c = true
		}
		if f(a[i], a[i+1]) < 0 {
			c = false
		}
	}
	return c
}
